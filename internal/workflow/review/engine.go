package review

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"github.com/cloudwego/eino/compose"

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
	graph           compose.Runnable[map[string]any, map[string]any]
}

const (
	payloadTaskKey     = "task"
	payloadSourceKey   = "source_name"
	payloadContentKey  = "document_bytes"
	payloadLegalKey    = "legal"
	payloadFinanceKey  = "finance"
	payloadBusinessKey = "business"
)

func NewEngine(
	parser ports.DocumentParser,
	rules ports.RuleEvaluator,
	reviewer ports.SpecialistReviewer,
	alerts ports.AlertDispatcher,
	reporter ports.Reporter,
	taskStore ports.TaskStore,
	checkpointStore ports.CheckpointStore,
) (*Engine, error) {
	engine := &Engine{
		parser:          parser,
		rules:           rules,
		reviewer:        reviewer,
		alerts:          alerts,
		reporter:        reporter,
		taskStore:       taskStore,
		checkpointStore: checkpointStore,
	}

	graph, err := engine.buildGraph(context.Background())
	if err != nil {
		return nil, err
	}
	engine.graph = graph

	return engine, nil
}

func (e *Engine) Execute(ctx context.Context, task *domain.ContractReviewTask, sourceName string, content []byte) error {
	task.Status = domain.TaskStatusPending
	task.CurrentStage = domain.StageIngest
	task.UpdatedAt = time.Now()

	output, err := e.graph.Invoke(ctx, map[string]any{
		payloadTaskKey:    task,
		payloadSourceKey:  sourceName,
		payloadContentKey: content,
	})
	if err != nil {
		task.Status = domain.TaskStatusFailed
		task.LastError = err.Error()
		task.UpdatedAt = time.Now()
		_ = e.taskStore.Save(ctx, task)
		return err
	}

	updatedTask, err := taskFromPayload(output)
	if err != nil {
		task.Status = domain.TaskStatusFailed
		task.LastError = err.Error()
		task.UpdatedAt = time.Now()
		_ = e.taskStore.Save(ctx, task)
		return err
	}

	return e.taskStore.Save(ctx, updatedTask)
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
	task.AddEvent(domain.TaskEventHumanReviewCompleted, domain.StageHumanReview, "人工复核已完成。", map[string]string{
		"action":   decision.Action,
		"reviewer": decision.Reviewer,
	})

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

func (e *Engine) buildGraph(ctx context.Context) (compose.Runnable[map[string]any, map[string]any], error) {
	graph := compose.NewGraph[map[string]any, map[string]any]()

	if err := graph.AddLambdaNode("parse", compose.InvokableLambda(e.parseNode)); err != nil {
		return nil, err
	}
	if err := graph.AddLambdaNode("rules", compose.InvokableLambda(e.rulesNode)); err != nil {
		return nil, err
	}
	if err := graph.AddLambdaNode("legal", compose.InvokableLambda(e.specialistNode(domain.SpecialistAgentLegal))); err != nil {
		return nil, err
	}
	if err := graph.AddLambdaNode("finance", compose.InvokableLambda(e.specialistNode(domain.SpecialistAgentFinance))); err != nil {
		return nil, err
	}
	if err := graph.AddLambdaNode("business", compose.InvokableLambda(e.specialistNode(domain.SpecialistAgentBiz))); err != nil {
		return nil, err
	}
	if err := graph.AddLambdaNode("aggregate", compose.InvokableLambda(e.aggregateNode)); err != nil {
		return nil, err
	}
	if err := graph.AddLambdaNode("notify", compose.InvokableLambda(e.notifyNode)); err != nil {
		return nil, err
	}
	if err := graph.AddLambdaNode("report", compose.InvokableLambda(e.reportNode)); err != nil {
		return nil, err
	}

	for _, edge := range [][2]string{
		{compose.START, "parse"},
		{"parse", "rules"},
		{"rules", "legal"},
		{"rules", "finance"},
		{"rules", "business"},
		{"rules", "aggregate"},
		{"legal", "aggregate"},
		{"finance", "aggregate"},
		{"business", "aggregate"},
		{"report", compose.END},
		{"notify", compose.END},
	} {
		if err := graph.AddEdge(edge[0], edge[1]); err != nil {
			return nil, err
		}
	}

	branch := compose.NewGraphBranch(func(_ context.Context, payload map[string]any) (string, error) {
		task, err := taskFromPayload(payload)
		if err != nil {
			return "", err
		}
		if task.NeedsHumanReview {
			return "notify", nil
		}
		return "report", nil
	}, map[string]bool{
		"notify": true,
		"report": true,
	})

	if err := graph.AddBranch("aggregate", branch); err != nil {
		return nil, err
	}

	return graph.Compile(ctx, compose.WithNodeTriggerMode(compose.AllPredecessor))
}

func (e *Engine) parseNode(ctx context.Context, payload map[string]any) (map[string]any, error) {
	task, err := taskFromPayload(payload)
	if err != nil {
		return nil, err
	}
	sourceName, err := sourceNameFromPayload(payload)
	if err != nil {
		return nil, err
	}
	content, err := contentFromPayload(payload)
	if err != nil {
		return nil, err
	}

	task.CurrentStage = domain.StageParse
	parseResult, err := e.parser.Parse(ctx, content, sourceName, task.ContractType)
	if err != nil {
		return nil, err
	}

	task.ContractType = parseResult.ContractType
	task.OriginalText = parseResult.OriginalText
	task.Blocks = parseResult.Blocks
	task.AddEvent(domain.TaskEventParseCompleted, domain.StageParse, "合同文本解析完成。", map[string]string{
		"contract_type": string(task.ContractType),
		"block_count":   fmt.Sprintf("%d", len(task.Blocks)),
	})
	task.UpdatedAt = time.Now()
	return map[string]any{
		payloadTaskKey: task,
	}, nil
}

func (e *Engine) rulesNode(ctx context.Context, payload map[string]any) (map[string]any, error) {
	task, err := taskFromPayload(payload)
	if err != nil {
		return nil, err
	}

	task.CurrentStage = domain.StageRules
	result, err := e.rules.Evaluate(ctx, task)
	if err != nil {
		return nil, err
	}

	task.ValidationErrors = append(task.ValidationErrors, result.ValidationErrors...)
	task.RuleHits = append(task.RuleHits, result.RuleHits...)
	task.RiskItems = append(task.RiskItems, result.RiskItems...)
	task.PendingQuestions = append(task.PendingQuestions, result.PendingQuestions...)
	task.NeedsHumanReview = result.NeedsHumanReview
	task.AddEvent(domain.TaskEventRulesEvaluated, domain.StageRules, "确定性规则校验完成。", map[string]string{
		"rule_hits":         fmt.Sprintf("%d", len(task.RuleHits)),
		"validation_errors": fmt.Sprintf("%d", len(task.ValidationErrors)),
	})
	task.UpdatedAt = time.Now()
	return map[string]any{
		payloadTaskKey: task,
	}, nil
}

func (e *Engine) specialistNode(agent domain.SpecialistAgent) compose.InvokeWOOpt[map[string]any, map[string]any] {
	return func(ctx context.Context, payload map[string]any) (map[string]any, error) {
		task, err := taskFromPayload(payload)
		if err != nil {
			return nil, err
		}

		finding, err := e.reviewer.Review(ctx, task, agent)
		if err != nil {
			return nil, err
		}
		task.AddEvent(domain.TaskEventSpecialistCompleted, domain.StageSpecialist, "专家审查已完成。", map[string]string{
			"agent":      string(agent),
			"risk_items": fmt.Sprintf("%d", len(finding.RiskItems)),
		})

		return map[string]any{
			specialistPayloadKey(agent): finding,
		}, nil
	}
}

func (e *Engine) aggregateNode(_ context.Context, payload map[string]any) (map[string]any, error) {
	task, err := taskFromPayload(payload)
	if err != nil {
		return nil, err
	}

	task.CurrentStage = domain.StageAggregate
	task.Findings = task.Findings[:0]
	task.RiskItems = keepSystemRiskItems(task.RiskItems)

	for _, key := range []string{payloadLegalKey, payloadFinanceKey, payloadBusinessKey} {
		finding, ok := payload[key].(domain.SpecialistFinding)
		if !ok {
			continue
		}
		task.Findings = append(task.Findings, finding)
		task.RiskItems = append(task.RiskItems, finding.RiskItems...)
	}

	task.NeedsHumanReview = task.NeedsHumanReview || requiresHumanReview(task.RiskItems)
	task.AddEvent(domain.TaskEventAggregateCompleted, domain.StageAggregate, "聚合与仲裁完成。", map[string]string{
		"needs_human_review": fmt.Sprintf("%t", task.NeedsHumanReview),
		"risk_items":         fmt.Sprintf("%d", len(task.RiskItems)),
	})
	task.UpdatedAt = time.Now()
	return map[string]any{
		payloadTaskKey: task,
	}, nil
}

func (e *Engine) notifyNode(ctx context.Context, payload map[string]any) (map[string]any, error) {
	task, err := taskFromPayload(payload)
	if err != nil {
		return nil, err
	}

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
		return nil, err
	}

	alertResult, err := e.alerts.SendHumanReviewAlert(ctx, task)
	if err != nil {
		task.LastError = err.Error()
	} else {
		task.Alert = alertResult
	}
	task.AddEvent(domain.TaskEventHumanReviewQueued, domain.StageHumanReview, "任务已进入人工复核队列。", map[string]string{
		"checkpoint_id": task.CheckpointID,
	})

	if _, err := e.finalizeReport(ctx, task); err != nil {
		return nil, err
	}

	return map[string]any{
		payloadTaskKey: task,
	}, nil
}

func (e *Engine) reportNode(ctx context.Context, payload map[string]any) (map[string]any, error) {
	task, err := taskFromPayload(payload)
	if err != nil {
		return nil, err
	}

	if _, err := e.finalizeReport(ctx, task); err != nil {
		return nil, err
	}

	return map[string]any{
		payloadTaskKey: task,
	}, nil
}

func (e *Engine) finalizeReport(ctx context.Context, task *domain.ContractReviewTask) (*domain.ContractReviewTask, error) {
	task.CurrentStage = domain.StageReport
	report, err := e.reporter.Build(ctx, task)
	if err != nil {
		return nil, err
	}

	task.Report = report
	if !task.NeedsHumanReview {
		task.Status = domain.TaskStatusCompleted
	}
	task.AddEvent(domain.TaskEventReportGenerated, domain.StageReport, "审查报告已生成。", map[string]string{
		"status":       string(task.Status),
		"high_count":   fmt.Sprintf("%d", report.Counts.High),
		"medium_count": fmt.Sprintf("%d", report.Counts.Medium),
		"low_count":    fmt.Sprintf("%d", report.Counts.Low),
	})
	task.UpdatedAt = time.Now()
	return task, nil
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

func taskFromPayload(payload map[string]any) (*domain.ContractReviewTask, error) {
	value, ok := payload[payloadTaskKey]
	if !ok {
		return nil, fmt.Errorf("missing payload key %q", payloadTaskKey)
	}

	task, ok := value.(*domain.ContractReviewTask)
	if !ok || task == nil {
		return nil, fmt.Errorf("invalid payload key %q", payloadTaskKey)
	}

	return task, nil
}

func sourceNameFromPayload(payload map[string]any) (string, error) {
	value, ok := payload[payloadSourceKey]
	if !ok {
		return "", fmt.Errorf("missing payload key %q", payloadSourceKey)
	}
	name, ok := value.(string)
	if !ok {
		return "", fmt.Errorf("invalid payload key %q", payloadSourceKey)
	}
	return name, nil
}

func contentFromPayload(payload map[string]any) ([]byte, error) {
	value, ok := payload[payloadContentKey]
	if !ok {
		return nil, fmt.Errorf("missing payload key %q", payloadContentKey)
	}
	content, ok := value.([]byte)
	if !ok {
		return nil, fmt.Errorf("invalid payload key %q", payloadContentKey)
	}
	return content, nil
}

func specialistPayloadKey(agent domain.SpecialistAgent) string {
	switch agent {
	case domain.SpecialistAgentLegal:
		return payloadLegalKey
	case domain.SpecialistAgentFinance:
		return payloadFinanceKey
	case domain.SpecialistAgentBiz:
		return payloadBusinessKey
	default:
		return string(agent)
	}
}

func keepSystemRiskItems(items []domain.RiskItem) []domain.RiskItem {
	result := make([]domain.RiskItem, 0, len(items))
	for _, item := range items {
		if item.SourceAgent == domain.SpecialistAgentLegal ||
			item.SourceAgent == domain.SpecialistAgentFinance ||
			item.SourceAgent == domain.SpecialistAgentBiz {
			continue
		}
		result = append(result, item)
	}
	return result
}
