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
