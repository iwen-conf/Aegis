package review

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/domain"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/ports"
)

type Engine struct {
	parser          ports.DocumentParser
	rules           ports.RuleEvaluator
	reviewer        ports.SpecialistReviewer
	alerts          ports.AlertDispatcher
	reporter        ports.Reporter
	taskStore       ports.TaskStore
	checkpointStore ports.CheckpointStore
}

func NewEngine(
	parser ports.DocumentParser,
	rules ports.RuleEvaluator,
	reviewer ports.SpecialistReviewer,
	alerts ports.AlertDispatcher,
	reporter ports.Reporter,
	taskStore ports.TaskStore,
	checkpointStore ports.CheckpointStore,
) *Engine {
	return &Engine{
		parser:          parser,
		rules:           rules,
		reviewer:        reviewer,
		alerts:          alerts,
		reporter:        reporter,
		taskStore:       taskStore,
		checkpointStore: checkpointStore,
	}
}

func (e *Engine) Execute(ctx context.Context, task *domain.ContractReviewTask, content string) error {
	task.Status = domain.TaskStatusPending
	task.CurrentStage = domain.StageParse
	task.UpdatedAt = time.Now()

	parseResult, err := e.parser.Parse(ctx, []byte(content), task.ContractName, task.ContractType)
	if err != nil {
		task.Status = domain.TaskStatusFailed
		task.LastError = err.Error()
		task.UpdatedAt = time.Now()
		_ = e.taskStore.Save(ctx, task)
		return err
	}

	task.ContractType = parseResult.ContractType
	task.OriginalText = parseResult.OriginalText
	task.Blocks = parseResult.Blocks

	task.CurrentStage = domain.StageRules
	ruleResult, err := e.rules.Evaluate(ctx, task)
	if err != nil {
		task.Status = domain.TaskStatusFailed
		task.LastError = err.Error()
		task.UpdatedAt = time.Now()
		_ = e.taskStore.Save(ctx, task)
		return err
	}

	task.ValidationErrors = append(task.ValidationErrors, ruleResult.ValidationErrors...)
	task.RuleHits = append(task.RuleHits, ruleResult.RuleHits...)
	task.RiskItems = append(task.RiskItems, ruleResult.RiskItems...)
	task.PendingQuestions = append(task.PendingQuestions, ruleResult.PendingQuestions...)
	task.NeedsHumanReview = ruleResult.NeedsHumanReview

	task.CurrentStage = domain.StageSpecialist
	for _, agent := range []domain.SpecialistAgent{
		domain.SpecialistAgentLegal,
		domain.SpecialistAgentFinance,
		domain.SpecialistAgentBiz,
	} {
		finding, reviewErr := e.reviewer.Review(ctx, task, agent)
		if reviewErr != nil {
			task.Status = domain.TaskStatusFailed
			task.LastError = reviewErr.Error()
			task.UpdatedAt = time.Now()
			_ = e.taskStore.Save(ctx, task)
			return reviewErr
		}
		task.Findings = append(task.Findings, finding)
		task.RiskItems = append(task.RiskItems, finding.RiskItems...)
	}

	task.CurrentStage = domain.StageAggregate
	task.NeedsHumanReview = task.NeedsHumanReview || requiresHumanReview(task.RiskItems)

	if task.NeedsHumanReview {
		task.CurrentStage = domain.StageHumanReview
		task.Status = domain.TaskStatusAwaitingHumanReview
		task.CheckpointID = newToken("checkpoint")

		checkpoint := &domain.ReviewCheckpoint{
			CheckpointID:     task.CheckpointID,
			TaskID:           task.TaskID,
			CurrentStage:     task.CurrentStage,
			PendingQuestions: append([]string(nil), task.PendingQuestions...),
			CreatedAt:        time.Now(),
		}
		if err := e.checkpointStore.Save(ctx, checkpoint); err != nil {
			return err
		}

		alertResult, alertErr := e.alerts.SendHumanReviewAlert(ctx, task)
		if alertErr != nil {
			task.LastError = alertErr.Error()
		} else {
			task.Alert = alertResult
		}
	}

	task.CurrentStage = domain.StageReport
	report, err := e.reporter.Build(ctx, task)
	if err != nil {
		task.Status = domain.TaskStatusFailed
		task.LastError = err.Error()
		task.UpdatedAt = time.Now()
		_ = e.taskStore.Save(ctx, task)
		return err
	}
	task.Report = report

	if !task.NeedsHumanReview {
		task.Status = domain.TaskStatusCompleted
	}
	task.UpdatedAt = time.Now()

	return e.taskStore.Save(ctx, task)
}

func (e *Engine) Resume(ctx context.Context, task *domain.ContractReviewTask, decision domain.HumanReviewDecision) error {
	if task.Status != domain.TaskStatusAwaitingHumanReview {
		return domain.ErrHumanReviewNotReady
	}

	if task.CheckpointID == "" {
		return domain.ErrCheckpointNotFound
	}

	if _, err := e.checkpointStore.Get(ctx, task.CheckpointID); err != nil {
		return err
	}

	action := normalizeAction(decision.Action)
	decision.Action = action
	task.HumanDecision = &decision
	task.Status = domain.TaskStatusCompleted
	task.CurrentStage = domain.StageReport
	task.NeedsHumanReview = false

	if action == "rejected" || action == "needs_changes" {
		task.RiskItems = append(task.RiskItems, domain.RiskItem{
			ID:             newToken("human"),
			RiskLevel:      domain.RiskLevelHigh,
			Title:          "人工复核要求调整",
			Description:    fmt.Sprintf("人工复核意见为：%s。", decision.Notes),
			Recommendation: "请根据人工复核意见调整条款后，再重新发起审查。",
			SourceAgent:    domain.SpecialistAgentHuman,
			CreatedAt:      time.Now(),
		})
	}

	report, err := e.reporter.Build(ctx, task)
	if err != nil {
		return err
	}
	task.Report = report
	task.UpdatedAt = time.Now()

	if err := e.checkpointStore.Delete(ctx, task.CheckpointID); err != nil {
		return err
	}
	task.CheckpointID = ""

	return e.taskStore.Save(ctx, task)
}

func requiresHumanReview(items []domain.RiskItem) bool {
	for _, item := range items {
		if item.RiskLevel == domain.RiskLevelHigh {
			return true
		}
	}
	return false
}

func normalizeAction(action string) string {
	value := strings.TrimSpace(strings.ToLower(action))
	switch value {
	case "approved", "rejected", "needs_changes":
		return value
	default:
		return "reviewed"
	}
}

func newToken(prefix string) string {
	buffer := make([]byte, 6)
	if _, err := rand.Read(buffer); err != nil {
		return fmt.Sprintf("%s_%d", prefix, time.Now().UnixNano())
	}
	return fmt.Sprintf("%s_%s", prefix, hex.EncodeToString(buffer))
}
