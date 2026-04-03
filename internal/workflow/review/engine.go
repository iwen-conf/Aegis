package review

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/cloudwego/eino/compose"

	adkcheckpoint "gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/adk/checkpoint"
	adkresume "gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/adk/resume"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/domain"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/ports"
	workflowbranch "gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/workflow/branch"
	workflowmapping "gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/workflow/mapping"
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

	output, err := e.graph.Invoke(ctx, workflowmapping.StartPayload(task, sourceName, content))
	if err != nil {
		task.Status = domain.TaskStatusFailed
		task.LastError = err.Error()
		task.UpdatedAt = time.Now()
		_ = e.taskStore.Save(ctx, task)
		return err
	}

	updatedTask, err := workflowmapping.Task(output)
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

	checkpoint, err := e.checkpointStore.Get(ctx, task.CheckpointID)
	if err != nil {
		return err
	}

	resumeInput, err := adkresume.PrepareReviewResume(task, checkpoint, decision)
	if err != nil {
		return err
	}

	task.HumanDecision = &resumeInput.Decision
	task.Status = domain.TaskStatusCompleted
	task.CurrentStage = domain.StageReport
	task.NeedsHumanReview = false
	task.AddEvent(domain.TaskEventHumanReviewCompleted, domain.StageHumanReview, "人工复核已完成。", map[string]string{
		"action":   resumeInput.Decision.Action,
		"reviewer": resumeInput.Decision.Reviewer,
	})

	if resumeInput.Decision.Action == "rejected" || resumeInput.Decision.Action == "needs_changes" {
		task.RiskItems = append(task.RiskItems, domain.RiskItem{
			ID:             newToken("human"),
			RiskLevel:      domain.RiskLevelHigh,
			Title:          "人工复核要求调整",
			Description:    fmt.Sprintf("人工复核意见为：%s。", resumeInput.Decision.Notes),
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

	branch := compose.NewGraphBranch(
		workflowbranch.SelectReviewRouteFromPayload,
		workflowbranch.ReviewTargets(),
	)

	if err := graph.AddBranch("aggregate", branch); err != nil {
		return nil, err
	}

	return graph.Compile(ctx, compose.WithNodeTriggerMode(compose.AllPredecessor))
}

func (e *Engine) parseNode(ctx context.Context, payload map[string]any) (map[string]any, error) {
	task, err := workflowmapping.Task(payload)
	if err != nil {
		return nil, err
	}
	sourceName, err := workflowmapping.SourceName(payload)
	if err != nil {
		return nil, err
	}
	content, err := workflowmapping.Content(payload)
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
	return workflowmapping.TaskPayload(task), nil
}

func (e *Engine) rulesNode(ctx context.Context, payload map[string]any) (map[string]any, error) {
	task, err := workflowmapping.Task(payload)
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
	return workflowmapping.TaskPayload(task), nil
}

func (e *Engine) specialistNode(agent domain.SpecialistAgent) compose.InvokeWOOpt[map[string]any, map[string]any] {
	return func(ctx context.Context, payload map[string]any) (map[string]any, error) {
		task, err := workflowmapping.Task(payload)
		if err != nil {
			return nil, err
		}

		finding, err := e.reviewer.Review(ctx, cloneTaskForSpecialist(task), agent)
		if err != nil {
			return nil, err
		}

		return workflowmapping.SpecialistPayload(agent, finding), nil
	}
}

func (e *Engine) aggregateNode(_ context.Context, payload map[string]any) (map[string]any, error) {
	task, err := workflowmapping.Task(payload)
	if err != nil {
		return nil, err
	}

	task.CurrentStage = domain.StageAggregate
	task.Findings = task.Findings[:0]
	task.RiskItems = keepSystemRiskItems(task.RiskItems)

	findings, err := workflowmapping.SpecialistFindings(payload)
	if err != nil {
		return nil, err
	}
	for _, finding := range findings {
		task.Findings = append(task.Findings, finding)
		task.RiskItems = append(task.RiskItems, finding.RiskItems...)
		task.AddEvent(domain.TaskEventSpecialistCompleted, domain.StageSpecialist, "专家审查已完成。", map[string]string{
			"agent":      string(finding.Agent),
			"risk_items": fmt.Sprintf("%d", len(finding.RiskItems)),
		})
	}

	task.NeedsHumanReview = task.NeedsHumanReview || requiresHumanReview(task.RiskItems)
	task.AddEvent(domain.TaskEventAggregateCompleted, domain.StageAggregate, "聚合与仲裁完成。", map[string]string{
		"needs_human_review": fmt.Sprintf("%t", task.NeedsHumanReview),
		"risk_items":         fmt.Sprintf("%d", len(task.RiskItems)),
	})
	task.UpdatedAt = time.Now()
	return workflowmapping.TaskPayload(task), nil
}

func (e *Engine) notifyNode(ctx context.Context, payload map[string]any) (map[string]any, error) {
	task, err := workflowmapping.Task(payload)
	if err != nil {
		return nil, err
	}

	task.CurrentStage = domain.StageHumanReview
	task.Status = domain.TaskStatusAwaitingHumanReview
	task.CheckpointID = adkcheckpoint.ReviewID(task, domain.StageHumanReview)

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
	task.CurrentStage = domain.StageHumanReview
	task.UpdatedAt = time.Now()

	return workflowmapping.TaskPayload(task), nil
}

func (e *Engine) reportNode(ctx context.Context, payload map[string]any) (map[string]any, error) {
	task, err := workflowmapping.Task(payload)
	if err != nil {
		return nil, err
	}

	if _, err := e.finalizeReport(ctx, task); err != nil {
		return nil, err
	}

	return workflowmapping.TaskPayload(task), nil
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

func newToken(prefix string) string {
	buffer := make([]byte, 6)
	if _, err := rand.Read(buffer); err != nil {
		return fmt.Sprintf("%s_%d", prefix, time.Now().UnixNano())
	}
	return fmt.Sprintf("%s_%s", prefix, hex.EncodeToString(buffer))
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

func cloneTaskForSpecialist(task *domain.ContractReviewTask) *domain.ContractReviewTask {
	if task == nil {
		return nil
	}

	cloned := *task
	cloned.Blocks = cloneStringMap(task.Blocks)
	cloned.ValidationErrors = cloneStringSlice(task.ValidationErrors)
	cloned.RuleHits = cloneStringSlice(task.RuleHits)
	cloned.PendingQuestions = cloneStringSlice(task.PendingQuestions)
	cloned.RiskItems = cloneRiskItems(task.RiskItems)
	cloned.Findings = cloneFindings(task.Findings)
	cloned.Timeline = cloneTimeline(task.Timeline)
	if task.Alert != nil {
		alert := *task.Alert
		cloned.Alert = &alert
	}
	if task.HumanDecision != nil {
		decision := *task.HumanDecision
		cloned.HumanDecision = &decision
	}
	if task.Report != nil {
		report := *task.Report
		report.RiskItems = cloneRiskItems(task.Report.RiskItems)
		cloned.Report = &report
	}

	return &cloned
}

func cloneFindings(findings []domain.SpecialistFinding) []domain.SpecialistFinding {
	if len(findings) == 0 {
		return nil
	}

	cloned := make([]domain.SpecialistFinding, len(findings))
	for index, finding := range findings {
		cloned[index] = finding
		cloned[index].RiskItems = cloneRiskItems(finding.RiskItems)
	}
	return cloned
}

func cloneRiskItems(items []domain.RiskItem) []domain.RiskItem {
	if len(items) == 0 {
		return nil
	}

	cloned := make([]domain.RiskItem, len(items))
	for index, item := range items {
		cloned[index] = item
		cloned[index].EvidenceRefs = cloneStringSlice(item.EvidenceRefs)
	}
	return cloned
}

func cloneTimeline(events []domain.TaskEvent) []domain.TaskEvent {
	if len(events) == 0 {
		return nil
	}

	cloned := make([]domain.TaskEvent, len(events))
	for index, event := range events {
		cloned[index] = event
		cloned[index].Metadata = cloneStringMap(event.Metadata)
	}
	return cloned
}

func cloneStringSlice(values []string) []string {
	if len(values) == 0 {
		return nil
	}
	return append([]string(nil), values...)
}

func cloneStringMap(source map[string]string) map[string]string {
	if len(source) == 0 {
		return nil
	}

	target := make(map[string]string, len(source))
	for key, value := range source {
		target[key] = value
	}
	return target
}
