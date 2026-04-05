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
)

type engineHarness struct {
	engine          *Engine
	taskStore       *memory.TaskStore
	checkpointStore *memory.CheckpointStore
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
