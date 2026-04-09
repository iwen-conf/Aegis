package memory

import (
	"context"
	"testing"
	"time"

	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/domain"
)

func TestTaskStoreRejectsStaleVersion(t *testing.T) {
	store := NewTaskStore()

	task := &domain.ContractReviewTask{
		TaskID:       "task_001",
		RootTaskID:   "task_001",
		Revision:     1,
		ContractName: "测试合同",
		ContractType: domain.ContractTypeSoftwareDevelopment,
		Status:       domain.TaskStatusPending,
		CurrentStage: domain.StageIngest,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	if err := store.Save(context.Background(), task); err != nil {
		t.Fatalf("first Save returned error: %v", err)
	}
	if task.Version != 1 {
		t.Fatalf("expected version 1 after first save, got %d", task.Version)
	}

	latest, err := store.Get(context.Background(), task.TaskID)
	if err != nil {
		t.Fatalf("Get returned error: %v", err)
	}
	stale := *latest
	latest.Status = domain.TaskStatusCompleted
	latest.UpdatedAt = time.Now()
	if err := store.Save(context.Background(), latest); err != nil {
		t.Fatalf("second Save returned error: %v", err)
	}
	if latest.Version != 2 {
		t.Fatalf("expected version 2 after second save, got %d", latest.Version)
	}

	stale.Status = domain.TaskStatusFailed
	stale.UpdatedAt = time.Now()
	if err := store.Save(context.Background(), &stale); err != domain.ErrTaskVersionConflict {
		t.Fatalf("expected version conflict, got %v", err)
	}
}

func TestTaskStoreListFiltersByScopeAndCheckpointLifecycle(t *testing.T) {
	taskStore := NewTaskStore()
	checkpointStore := NewCheckpointStore()

	northTask := &domain.ContractReviewTask{
		TaskID:       "task_north",
		RootTaskID:   "task_north",
		ScopeID:      "north",
		Revision:     1,
		ContractName: "北区合同",
		ContractType: domain.ContractTypeNDA,
		Status:       domain.TaskStatusCompleted,
		CurrentStage: domain.StageReport,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}
	southTask := &domain.ContractReviewTask{
		TaskID:       "task_south",
		RootTaskID:   "task_south",
		ScopeID:      "south",
		Revision:     1,
		ContractName: "南区合同",
		ContractType: domain.ContractTypeNDA,
		Status:       domain.TaskStatusAwaitingHumanReview,
		CurrentStage: domain.StageHumanReview,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now().Add(time.Second),
	}

	for _, task := range []*domain.ContractReviewTask{northTask, southTask} {
		if err := taskStore.Save(context.Background(), task); err != nil {
			t.Fatalf("Save returned error: %v", err)
		}
	}

	items, err := taskStore.List(context.Background(), domain.ReviewListFilter{
		ScopeIDs: []string{"south"},
		Limit:    10,
	})
	if err != nil {
		t.Fatalf("List returned error: %v", err)
	}
	if len(items) != 1 || items[0].TaskID != "task_south" {
		t.Fatalf("expected one south-scoped task, got %#v", items)
	}

	southTask.Report = &domain.ReviewReport{
		Summary:            "已完成仲裁复核。",
		ArbitrationApplied: true,
	}
	southTask.HumanDecision = &domain.HumanReviewDecision{
		ArbitrationFeedback: domain.ArbitrationFeedbackWrong,
	}
	if err := taskStore.Save(context.Background(), southTask); err != nil {
		t.Fatalf("Save returned error: %v", err)
	}

	arbitratedItems, err := taskStore.List(context.Background(), domain.ReviewListFilter{
		ArbitrationApplied: func() *bool { value := true; return &value }(),
		Limit:              10,
	})
	if err != nil {
		t.Fatalf("List returned error: %v", err)
	}
	if len(arbitratedItems) != 1 || arbitratedItems[0].TaskID != "task_south" {
		t.Fatalf("expected one arbitrated task, got %#v", arbitratedItems)
	}

	wrongArbitrationItems, err := taskStore.List(context.Background(), domain.ReviewListFilter{
		ArbitrationFeedback: domain.ArbitrationFeedbackWrong,
		Limit:               10,
	})
	if err != nil {
		t.Fatalf("List returned error: %v", err)
	}
	if len(wrongArbitrationItems) != 1 || wrongArbitrationItems[0].TaskID != "task_south" {
		t.Fatalf("expected one wrong-arbitration task, got %#v", wrongArbitrationItems)
	}

	checkpoint := &domain.ReviewCheckpoint{
		CheckpointID: "checkpoint_001",
		ScopeID:      "south",
		TaskID:       "task_south",
		CreatedAt:    time.Now(),
	}
	if err := checkpointStore.Save(context.Background(), checkpoint); err != nil {
		t.Fatalf("checkpoint Save returned error: %v", err)
	}
	if err := checkpointStore.SetGraph(context.Background(), checkpoint.CheckpointID, []byte("graph-state")); err != nil {
		t.Fatalf("SetGraph returned error: %v", err)
	}
	if _, err := checkpointStore.Get(context.Background(), checkpoint.CheckpointID, checkpoint.ScopeID); err != nil {
		t.Fatalf("checkpoint Get returned error: %v", err)
	}
	graph, ok, err := checkpointStore.GetGraph(context.Background(), checkpoint.CheckpointID)
	if err != nil || !ok || string(graph) != "graph-state" {
		t.Fatalf("expected graph state to round-trip, got ok=%t err=%v graph=%q", ok, err, string(graph))
	}
	if err := checkpointStore.Delete(context.Background(), checkpoint.CheckpointID); err != nil {
		t.Fatalf("Delete returned error: %v", err)
	}
	if _, err := checkpointStore.Get(context.Background(), checkpoint.CheckpointID, checkpoint.ScopeID); err != domain.ErrCheckpointNotFound {
		t.Fatalf("expected ErrCheckpointNotFound after delete, got %v", err)
	}
}
