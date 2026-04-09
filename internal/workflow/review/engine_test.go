package review

import (
	"context"
	"testing"
	"time"

	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/components/alert"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/components/parser"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/components/reporter"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/components/retriever"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/components/rules"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/domain"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/infrastructure/memory"
	rulebasedmodel "gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/infrastructure/model/rulebased"
	workflowmapping "gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/workflow/mapping"
)

type engineHarness struct {
	engine          *Engine
	taskStore       *memory.TaskStore
	checkpointStore *memory.CheckpointStore
}

type stubArbiter struct {
	result domain.ArbitrationResult
}

func (s *stubArbiter) Arbitrate(context.Context, *domain.ContractReviewTask, []domain.SpecialistFinding) (domain.ArbitrationResult, error) {
	return s.result, nil
}

func TestExecuteCompletesStandardContract(t *testing.T) {
	h := newEngineHarness(t)
	task := newTestTask("标准开发合同")
	checkpointID := task.CheckpointID
	if checkpointID == "" {
		checkpointID = "review:v1:" + task.TaskID + ":r1:human_review"
	}

	err := h.engine.Execute(context.Background(), task, task.ContractName+".txt", []byte(`
甲方：某科技公司
乙方：某软件公司

项目交付包括源码、文档和部署说明。
验收期为10个工作日。
付款安排为首付款、里程碑付款和尾款。
开具增值税专用发票。
`))
	if err != nil {
		t.Fatalf("Execute() returned error: %v", err)
	}

	saved, err := h.taskStore.Get(context.Background(), task.TaskID)
	if err != nil {
		t.Fatalf("taskStore.Get() returned error: %v", err)
	}
	if saved.Status != domain.TaskStatusCompleted {
		t.Fatalf("expected completed status, got %s", saved.Status)
	}
	if saved.Report == nil {
		t.Fatal("expected report to be generated")
	}
	if saved.CheckpointID != "" {
		t.Fatalf("expected checkpoint id to be cleared, got %s", saved.CheckpointID)
	}
	if _, ok, err := h.checkpointStore.GetGraph(context.Background(), checkpointID); err != nil {
		t.Fatalf("checkpointStore.GetGraph() returned error: %v", err)
	} else if ok {
		t.Fatal("expected no persisted graph checkpoint for completed task")
	}
}

func TestExecutePersistsNativeCheckpointForHumanReview(t *testing.T) {
	h := newEngineHarness(t)
	task := newTestTask("高风险合同")

	err := h.engine.Execute(context.Background(), task, task.ContractName+".txt", []byte(`
甲方：某科技公司
乙方：某软件公司

争议由乙方所在地法院管辖。
付款方式为一次性全款。
按行业惯例处理验收事项。
源码归乙方所有。
`))
	if err != nil {
		t.Fatalf("Execute() returned error: %v", err)
	}

	saved, err := h.taskStore.Get(context.Background(), task.TaskID)
	if err != nil {
		t.Fatalf("taskStore.Get() returned error: %v", err)
	}
	if saved.Status != domain.TaskStatusAwaitingHumanReview {
		t.Fatalf("expected awaiting_human_review status, got %s", saved.Status)
	}
	if saved.CurrentStage != domain.StageHumanReview {
		t.Fatalf("expected current stage %s, got %s", domain.StageHumanReview, saved.CurrentStage)
	}
	if saved.Report == nil {
		t.Fatal("expected interim report snapshot before human review")
	}

	checkpoint, err := h.checkpointStore.Get(context.Background(), saved.CheckpointID, saved.ScopeID)
	if err != nil {
		t.Fatalf("checkpointStore.Get() returned error: %v", err)
	}
	if checkpoint.ScopeID != saved.ScopeID {
		t.Fatalf("expected checkpoint scope %q, got %q", saved.ScopeID, checkpoint.ScopeID)
	}
	if len(checkpoint.InterruptIDs) == 0 {
		t.Fatal("expected interrupt ids to be persisted with checkpoint metadata")
	}
	if len(checkpoint.PendingQuestions) == 0 {
		t.Fatal("expected pending questions to be preserved in checkpoint metadata")
	}
	graphBytes, ok, err := h.checkpointStore.GetGraph(context.Background(), saved.CheckpointID)
	if err != nil {
		t.Fatalf("checkpointStore.GetGraph() returned error: %v", err)
	}
	if !ok || len(graphBytes) == 0 {
		t.Fatal("expected native graph checkpoint bytes to be persisted")
	}
}

func TestResumeContinuesFromCheckpoint(t *testing.T) {
	h := newEngineHarness(t)
	task := newTestTask("待复核合同")

	err := h.engine.Execute(context.Background(), task, task.ContractName+".txt", []byte(`
甲方：某科技公司
乙方：某软件公司

付款方式为一次性全款。
按行业惯例处理交付验收。
源码归乙方所有。
`))
	if err != nil {
		t.Fatalf("Execute() returned error: %v", err)
	}

	pending, err := h.taskStore.Get(context.Background(), task.TaskID)
	if err != nil {
		t.Fatalf("taskStore.Get() returned error: %v", err)
	}
	checkpointID := pending.CheckpointID

	err = h.engine.Resume(context.Background(), pending, domain.HumanReviewDecision{
		Action:    "needs_changes",
		Reviewer:  "法务负责人",
		Notes:     "请改成分期付款，并明确验收标准和成果归属。",
		DecidedAt: time.Now(),
	})
	if err != nil {
		t.Fatalf("Resume() returned error: %v", err)
	}

	completed, err := h.taskStore.Get(context.Background(), task.TaskID)
	if err != nil {
		t.Fatalf("taskStore.Get() returned error: %v", err)
	}
	if completed.Status != domain.TaskStatusCompleted {
		t.Fatalf("expected completed status, got %s", completed.Status)
	}
	if completed.HumanDecision == nil {
		t.Fatal("expected human decision to be stored")
	}
	if completed.Report == nil || !completed.Report.HumanReviewApplied {
		t.Fatal("expected final report to reflect human review")
	}
	if completed.CheckpointID != "" {
		t.Fatalf("expected checkpoint id to be cleared, got %s", completed.CheckpointID)
	}
	if _, _, err := h.checkpointStore.GetGraph(context.Background(), checkpointID); err != nil {
		t.Fatalf("checkpointStore.GetGraph() returned error: %v", err)
	}
	if _, err := h.checkpointStore.Get(context.Background(), checkpointID, completed.ScopeID); err != domain.ErrCheckpointNotFound {
		t.Fatalf("expected checkpoint metadata to be deleted, got %v", err)
	}
}

func TestAggregateNodeAddsCrossReviewQuestionsForCoupledRisks(t *testing.T) {
	h := newEngineHarness(t)
	task := newTestTask("跨域耦合合同")
	payload := map[string]any{
		workflowmapping.TaskKey: task,
		"legal": domain.SpecialistFinding{
			Agent:   domain.SpecialistAgentLegal,
			Summary: "法务认为源码归属需要重点复核。",
			RiskItems: []domain.RiskItem{
				{
					Title:          "源代码归属存在重大风险",
					Description:    "源码归乙方所有。",
					Recommendation: "请明确源码和知识产权归属。",
					SourceAgent:    domain.SpecialistAgentLegal,
				},
			},
		},
		"finance": domain.SpecialistFinding{
			Agent:   domain.SpecialistAgentFinance,
			Summary: "财务认为付款安排明显前置。",
			RiskItems: []domain.RiskItem{
				{
					Title:          "付款安排过于前置",
					Description:    "合同要求一次性全额付款。",
					Recommendation: "请按里程碑拆分付款节点。",
					SourceAgent:    domain.SpecialistAgentFinance,
				},
			},
		},
		"business": domain.SpecialistFinding{
			Agent:   domain.SpecialistAgentBiz,
			Summary: "商务认为交付与验收条件都不够完整。",
			RiskItems: []domain.RiskItem{
				{
					Title:          "交付范围不够完整",
					Description:    "合同未清晰列出源码和文档交付物。",
					Recommendation: "请补充交付清单。",
					SourceAgent:    domain.SpecialistAgentBiz,
				},
				{
					Title:          "验收规则偏向单方",
					Description:    "交付即视为验收。",
					Recommendation: "请增加验收周期。",
					SourceAgent:    domain.SpecialistAgentBiz,
				},
			},
		},
	}

	nextPayload, err := h.engine.aggregateNode(context.Background(), payload)
	if err != nil {
		t.Fatalf("aggregateNode() returned error: %v", err)
	}

	aggregatedTask, err := workflowmapping.Task(nextPayload)
	if err != nil {
		t.Fatalf("mapping.Task() returned error: %v", err)
	}
	if !aggregatedTask.NeedsHumanReview {
		t.Fatal("expected cross-review aggregation to require human review")
	}
	if len(aggregatedTask.PendingQuestions) < 2 {
		t.Fatalf("expected cross-review pending questions, got %#v", aggregatedTask.PendingQuestions)
	}

	var hasPaymentDelivery bool
	var hasOwnershipDelivery bool
	for _, item := range aggregatedTask.RiskItems {
		if item.SourceAgent != domain.SpecialistAgentSystem {
			continue
		}
		switch item.Title {
		case "付款与交付条件需要交叉复核":
			hasPaymentDelivery = true
		case "交付成果与权属约定需要交叉复核":
			hasOwnershipDelivery = true
		}
	}

	if !hasPaymentDelivery {
		t.Fatal("expected payment/delivery cross-review risk item")
	}
	if !hasOwnershipDelivery {
		t.Fatal("expected ownership/delivery cross-review risk item")
	}
}

func TestAggregateNodeAppendsArbitrationFinding(t *testing.T) {
	taskStore := memory.NewTaskStore()
	checkpointStore := memory.NewCheckpointStore()
	knowledgeLibrary := retriever.NewLibrary()
	specialistReviewer := rulebasedmodel.NewReviewer(knowledgeLibrary, knowledgeLibrary)

	engine, err := NewEngine(
		parser.NewTextParser(),
		rules.NewEvaluator(),
		specialistReviewer,
		&stubArbiter{
			result: domain.ArbitrationResult{
				Summary:          "系统复核认为法务与商务结论存在联动风险。",
				NeedsHumanReview: true,
				PendingQuestions: []string{"请确认交付成果与知识产权归属是否一致。"},
				RiskItems: []domain.RiskItem{
					{
						Title:          "仲裁复核发现跨域联动风险",
						RiskLevel:      domain.RiskLevelHigh,
						Description:    "系统复核认为交付成果与归属条款存在联动风险。",
						Recommendation: "请人工确认归属和交付范围是否一致。",
						SourceAgent:    domain.SpecialistAgentSystem,
					},
				},
			},
		},
		alert.NewDispatcher(),
		reporter.NewBuilder(),
		taskStore,
		checkpointStore,
	)
	if err != nil {
		t.Fatalf("NewEngine() returned error: %v", err)
	}

	task := newTestTask("仲裁复核合同")
	payload := map[string]any{
		workflowmapping.TaskKey: task,
		"legal":                 domain.SpecialistFinding{Agent: domain.SpecialistAgentLegal, Summary: "法务结论"},
		"finance":               domain.SpecialistFinding{Agent: domain.SpecialistAgentFinance, Summary: "财务结论"},
		"business":              domain.SpecialistFinding{Agent: domain.SpecialistAgentBiz, Summary: "商务结论"},
	}

	nextPayload, err := engine.aggregateNode(context.Background(), payload)
	if err != nil {
		t.Fatalf("aggregateNode() returned error: %v", err)
	}

	aggregatedTask, err := workflowmapping.Task(nextPayload)
	if err != nil {
		t.Fatalf("mapping.Task() returned error: %v", err)
	}
	if !aggregatedTask.NeedsHumanReview {
		t.Fatal("expected arbitration to force human review")
	}
	if len(aggregatedTask.Findings) != 4 {
		t.Fatalf("expected arbitration finding to be appended, got %d findings", len(aggregatedTask.Findings))
	}
	lastFinding := aggregatedTask.Findings[len(aggregatedTask.Findings)-1]
	if lastFinding.Agent != domain.SpecialistAgentSystem {
		t.Fatalf("expected last finding to come from system arbitration, got %s", lastFinding.Agent)
	}
	if lastFinding.Kind != "arbitration" {
		t.Fatalf("expected arbitration finding kind, got %q", lastFinding.Kind)
	}
	if lastFinding.Summary != "系统复核认为法务与商务结论存在联动风险。" {
		t.Fatalf("unexpected arbitration summary %q", lastFinding.Summary)
	}
	if len(aggregatedTask.PendingQuestions) == 0 {
		t.Fatal("expected arbitration pending question to be appended")
	}
}

func TestExecuteMarksTimedOutTaskAsFailed(t *testing.T) {
	h := newEngineHarness(t)
	task := newTestTask("超时合同")

	ctx, cancel := context.WithDeadline(context.Background(), time.Now())
	defer cancel()

	err := h.engine.Execute(ctx, task, task.ContractName+".txt", []byte("甲方：某科技公司\n乙方：某软件公司\n\n项目交付包括源码。"))
	if err == nil {
		t.Fatal("expected Execute() to fail on expired context")
	}

	saved, saveErr := h.taskStore.Get(context.Background(), task.TaskID)
	if saveErr != nil {
		t.Fatalf("taskStore.Get() returned error: %v", saveErr)
	}
	if saved.Status != domain.TaskStatusFailed {
		t.Fatalf("expected failed status, got %s", saved.Status)
	}
	if saved.LastError != "本次自动审查在 60 秒内未完成，系统已结束当前处理。" {
		t.Fatalf("unexpected timeout message %q", saved.LastError)
	}
}

func newEngineHarness(t *testing.T) *engineHarness {
	t.Helper()

	taskStore := memory.NewTaskStore()
	checkpointStore := memory.NewCheckpointStore()
	knowledgeLibrary := retriever.NewLibrary()
	specialistReviewer := rulebasedmodel.NewReviewer(knowledgeLibrary, knowledgeLibrary)

	engine, err := NewEngine(
		parser.NewTextParser(),
		rules.NewEvaluator(),
		specialistReviewer,
		nil,
		alert.NewDispatcher(),
		reporter.NewBuilder(),
		taskStore,
		checkpointStore,
	)
	if err != nil {
		t.Fatalf("NewEngine() returned error: %v", err)
	}

	return &engineHarness{
		engine:          engine,
		taskStore:       taskStore,
		checkpointStore: checkpointStore,
	}
}

func newTestTask(contractName string) *domain.ContractReviewTask {
	now := time.Now()
	task := &domain.ContractReviewTask{
		TaskID:       "review_test_" + newToken("task"),
		RootTaskID:   "",
		ScopeID:      "north",
		Revision:     1,
		ContractName: contractName,
		ContractType: domain.ContractTypeSoftwareDevelopment,
		Status:       domain.TaskStatusPending,
		CurrentStage: domain.StageIngest,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	task.RootTaskID = task.TaskID
	task.AddEvent(domain.TaskEventCreated, domain.StageIngest, "审查任务已创建，等待开始处理。", map[string]string{
		"contract_name": task.ContractName,
		"contract_type": string(task.ContractType),
	})
	return task
}
