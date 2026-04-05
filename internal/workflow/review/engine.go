package review

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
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

const defaultReviewExecutionTimeout = time.Minute

type humanReviewState struct {
	CheckpointID string
	Task         *domain.ContractReviewTask
}

type humanReviewInterruptInfo struct {
	TaskID           string
	PendingQuestions []string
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
	task.CheckpointID = adkcheckpoint.ReviewID(task, domain.StageHumanReview)
	task.UpdatedAt = time.Now()

	executionCtx, cancel := context.WithTimeout(ctx, defaultReviewExecutionTimeout)
	defer cancel()

	output, err := e.graph.Invoke(executionCtx, workflowmapping.StartPayload(task, sourceName, content), compose.WithCheckPointID(task.CheckpointID))
	if err != nil {
		if interruptInfo, ok := compose.ExtractInterruptInfo(err); ok {
			return e.persistInterruptedTask(executionCtx, task, interruptInfo)
		}
		e.failTask(executionCtx, task, err)
		return err
	}

	updatedTask, err := workflowmapping.Task(output)
	if err != nil {
		e.failTask(executionCtx, task, err)
		return err
	}

	updatedTask.Version = task.Version
	updatedTask.CheckpointID = ""
	if err := e.checkpointStore.Delete(contextWithoutCancel(executionCtx), task.CheckpointID); err != nil {
		return err
	}

	return e.taskStore.Save(executionCtx, updatedTask)
}

func (e *Engine) Resume(ctx context.Context, task *domain.ContractReviewTask, decision domain.HumanReviewDecision) error {
	if task.Status != domain.TaskStatusAwaitingHumanReview {
		return domain.ErrHumanReviewNotReady
	}

	if task.CheckpointID == "" {
		return domain.ErrCheckpointNotFound
	}

	executionCtx, cancel := context.WithTimeout(ctx, defaultReviewExecutionTimeout)
	defer cancel()

	checkpoint, err := e.checkpointStore.Get(executionCtx, task.CheckpointID, task.ScopeID)
	if err != nil {
		return err
	}

	resumeInput, err := adkresume.PrepareReviewResume(task, checkpoint, decision)
	if err != nil {
		return err
	}

	resumeCtx := compose.BatchResumeWithData(executionCtx, resumeInput.ResumeTargets())
	output, err := e.graph.Invoke(resumeCtx, nil, compose.WithCheckPointID(task.CheckpointID))
	if err != nil {
		if interruptInfo, ok := compose.ExtractInterruptInfo(err); ok {
			if persistErr := e.persistInterruptedTask(executionCtx, task, interruptInfo); persistErr != nil {
				return persistErr
			}
			return err
		}
		e.failTask(executionCtx, task, err)
		return err
	}

	updatedTask, err := workflowmapping.Task(output)
	if err != nil {
		e.failTask(executionCtx, task, err)
		return err
	}

	updatedTask.Version = task.Version
	updatedTask.CheckpointID = ""
	if err := e.checkpointStore.Delete(contextWithoutCancel(executionCtx), task.CheckpointID); err != nil {
		return err
	}
	return e.taskStore.Save(executionCtx, updatedTask)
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
		{"notify", "report"},
		{"report", compose.END},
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

	return graph.Compile(
		ctx,
		compose.WithNodeTriggerMode(compose.AllPredecessor),
		compose.WithCheckPointStore(&composeCheckpointStore{store: e.checkpointStore}),
		compose.WithGraphName("aegis_review"),
	)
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
			"degraded":   fmt.Sprintf("%t", finding.Degraded),
		})
		if finding.Degraded {
			task.PendingQuestions = append(task.PendingQuestions, finding.DegradationReason)
		}
	}

	task.NeedsHumanReview = task.NeedsHumanReview || requiresHumanReview(task.RiskItems) || hasDegradedFinding(findings)
	task.AddEvent(domain.TaskEventAggregateCompleted, domain.StageAggregate, "聚合与仲裁完成。", map[string]string{
		"needs_human_review": fmt.Sprintf("%t", task.NeedsHumanReview),
		"risk_items":         fmt.Sprintf("%d", len(task.RiskItems)),
	})
	task.UpdatedAt = time.Now()
	return workflowmapping.TaskPayload(task), nil
}

func (e *Engine) notifyNode(ctx context.Context, payload map[string]any) (map[string]any, error) {
	if wasInterrupted, hasState, state := compose.GetInterruptState[*humanReviewState](ctx); wasInterrupted {
		if !hasState || state == nil {
			state = &humanReviewState{}
		}
		task := state.Task
		if task == nil {
			return nil, domain.ErrCheckpointInvalid
		}

		task.CurrentStage = domain.StageHumanReview
		isResumeFlow, hasData, decision := compose.GetResumeContext[domain.HumanReviewDecision](ctx)
		if !isResumeFlow {
			return nil, compose.StatefulInterrupt(ctx, buildHumanReviewInterruptInfo(task), state)
		}
		if !hasData {
			decision = domain.HumanReviewDecision{}
		}

		applyHumanDecision(task, normalizeHumanDecision(decision))
		task.UpdatedAt = time.Now()
		return workflowmapping.TaskPayload(task), nil
	}

	task, err := workflowmapping.Task(payload)
	if err != nil {
		return nil, err
	}

	task.CurrentStage = domain.StageHumanReview
	task.Status = domain.TaskStatusAwaitingHumanReview
	if task.CheckpointID == "" {
		task.CheckpointID = adkcheckpoint.ReviewID(task, domain.StageHumanReview)
	}

	if err := e.buildReportSnapshot(ctx, task); err != nil {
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
	task.UpdatedAt = time.Now()

	return nil, compose.StatefulInterrupt(
		ctx,
		buildHumanReviewInterruptInfo(task),
		&humanReviewState{
			CheckpointID: task.CheckpointID,
			Task:         cloneTaskForSpecialist(task),
		},
	)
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

func (e *Engine) buildReportSnapshot(ctx context.Context, task *domain.ContractReviewTask) error {
	report, err := e.reporter.Build(ctx, task)
	if err != nil {
		return err
	}

	task.Report = report
	return nil
}

func (e *Engine) finalizeReport(ctx context.Context, task *domain.ContractReviewTask) (*domain.ContractReviewTask, error) {
	task.CurrentStage = domain.StageReport
	if err := e.buildReportSnapshot(ctx, task); err != nil {
		return nil, err
	}

	if !task.NeedsHumanReview {
		task.Status = domain.TaskStatusCompleted
	}
	task.AddEvent(domain.TaskEventReportGenerated, domain.StageReport, "审查报告已生成。", map[string]string{
		"status":       string(task.Status),
		"high_count":   fmt.Sprintf("%d", task.Report.Counts.High),
		"medium_count": fmt.Sprintf("%d", task.Report.Counts.Medium),
		"low_count":    fmt.Sprintf("%d", task.Report.Counts.Low),
	})
	task.UpdatedAt = time.Now()
	return task, nil
}

func (e *Engine) persistInterruptedTask(ctx context.Context, task *domain.ContractReviewTask, interruptInfo *compose.InterruptInfo) error {
	checkpoint := &domain.ReviewCheckpoint{
		CheckpointID:     task.CheckpointID,
		ScopeID:          task.ScopeID,
		TaskID:           task.TaskID,
		CurrentStage:     task.CurrentStage,
		PendingQuestions: append([]string(nil), task.PendingQuestions...),
		InterruptIDs:     interruptIDsFromInfo(interruptInfo),
		CreatedAt:        time.Now(),
	}
	if err := e.checkpointStore.Save(ctx, checkpoint); err != nil {
		return err
	}

	task.UpdatedAt = time.Now()
	return e.taskStore.Save(ctx, task)
}

func buildHumanReviewInterruptInfo(task *domain.ContractReviewTask) *humanReviewInterruptInfo {
	return &humanReviewInterruptInfo{
		TaskID:           task.TaskID,
		PendingQuestions: append([]string(nil), task.PendingQuestions...),
	}
}

func interruptIDsFromInfo(info *compose.InterruptInfo) []string {
	if info == nil || len(info.InterruptContexts) == 0 {
		return nil
	}

	ids := make([]string, 0, len(info.InterruptContexts))
	for _, interruptContext := range info.InterruptContexts {
		if interruptContext == nil || interruptContext.ID == "" {
			continue
		}
		ids = append(ids, interruptContext.ID)
	}
	return ids
}

func applyHumanDecision(task *domain.ContractReviewTask, decision domain.HumanReviewDecision) {
	task.HumanDecision = &decision
	task.Status = domain.TaskStatusPending
	task.NeedsHumanReview = false
	task.LastError = ""
	task.AddEvent(domain.TaskEventHumanReviewCompleted, domain.StageHumanReview, "人工复核已完成。", map[string]string{
		"action":   decision.Action,
		"reviewer": decision.Reviewer,
	})

	if decision.Action == "rejected" || decision.Action == "needs_changes" {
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
}

func normalizeHumanDecision(decision domain.HumanReviewDecision) domain.HumanReviewDecision {
	normalized := decision
	normalized.Action = adkresume.NormalizeAction(decision.Action)
	if normalized.Reviewer == "" {
		normalized.Reviewer = "人工复核"
	}
	if normalized.DecidedAt.IsZero() {
		normalized.DecidedAt = time.Now()
	}
	return normalized
}

type composeCheckpointStore struct {
	store ports.CheckpointStore
}

func (s *composeCheckpointStore) Get(ctx context.Context, checkpointID string) ([]byte, bool, error) {
	if s == nil || s.store == nil {
		return nil, false, nil
	}
	return s.store.GetGraph(ctx, checkpointID)
}

func (s *composeCheckpointStore) Set(ctx context.Context, checkpointID string, checkpoint []byte) error {
	if s == nil || s.store == nil {
		return errors.New("checkpoint store is not configured")
	}
	return s.store.SetGraph(ctx, checkpointID, checkpoint)
}

func (e *Engine) failTask(ctx context.Context, task *domain.ContractReviewTask, cause error) {
	if task == nil {
		return
	}

	task.Status = domain.TaskStatusFailed
	task.LastError = failureMessage(cause)
	task.AddEvent(domain.TaskEventFailed, task.CurrentStage, task.LastError, map[string]string{
		"reason": failureReason(cause),
	})

	checkpointID := task.CheckpointID
	task.CheckpointID = ""
	task.UpdatedAt = time.Now()
	cleanupCtx := contextWithoutCancel(ctx)
	if strings.TrimSpace(checkpointID) != "" && e.checkpointStore != nil {
		_ = e.checkpointStore.Delete(cleanupCtx, checkpointID)
	}
	_ = e.taskStore.Save(cleanupCtx, task)
}

func failureMessage(err error) string {
	if errors.Is(err, context.DeadlineExceeded) {
		return "本次自动审查在 60 秒内未完成，系统已结束当前处理。"
	}
	return err.Error()
}

func failureReason(err error) string {
	if errors.Is(err, context.DeadlineExceeded) {
		return "timeout"
	}
	return "execution_error"
}

func contextWithoutCancel(ctx context.Context) context.Context {
	if detached := context.WithoutCancel(ctx); detached != nil {
		return detached
	}
	return context.Background()
}

func requiresHumanReview(items []domain.RiskItem) bool {
	for _, item := range items {
		if item.RiskLevel == domain.RiskLevelHigh {
			return true
		}
	}
	return false
}

func hasDegradedFinding(findings []domain.SpecialistFinding) bool {
	for _, finding := range findings {
		if finding.Degraded {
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
