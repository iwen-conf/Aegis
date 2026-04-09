package postgres

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/pashagolub/pgxmock/v4"

	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/domain"
)

func TestTaskStoreSaveGetAndListWithMockPool(t *testing.T) {
	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("NewPool returned error: %v", err)
	}
	defer mock.Close()

	store := &TaskStore{pool: mock}
	task := &domain.ContractReviewTask{
		TaskID:       "task_001",
		RootTaskID:   "task_001",
		ScopeID:      "north",
		Revision:     1,
		ContractName: "北区合同",
		ContractType: domain.ContractTypeNDA,
		Status:       domain.TaskStatusCompleted,
		CurrentStage: domain.StageReport,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	mock.ExpectExec("INSERT INTO review_tasks").
		WithArgs(task.TaskID, int64(1), task.Status, task.CurrentStage, task.ContractType, task.NeedsHumanReview, task.CreatedAt, task.UpdatedAt, pgxmock.AnyArg()).
		WillReturnResult(pgxmock.NewResult("INSERT", 1))

	if err := store.Save(context.Background(), task); err != nil {
		t.Fatalf("Save returned error: %v", err)
	}

	payload, err := marshalTask(task)
	if err != nil {
		t.Fatalf("marshalTask returned error: %v", err)
	}

	mock.ExpectQuery("SELECT payload FROM review_tasks WHERE task_id = \\$1").
		WithArgs(task.TaskID).
		WillReturnRows(pgxmock.NewRows([]string{"payload"}).AddRow(payload))

	saved, err := store.Get(context.Background(), task.TaskID)
	if err != nil {
		t.Fatalf("Get returned error: %v", err)
	}
	if saved.ScopeID != "north" {
		t.Fatalf("expected scope north, got %q", saved.ScopeID)
	}

	mock.ExpectQuery("SELECT payload").
		WithArgs([]string{"north"}, 10).
		WillReturnRows(pgxmock.NewRows([]string{"payload"}).AddRow(payload))

	items, err := store.List(context.Background(), domain.ReviewListFilter{
		ScopeIDs: []string{"north"},
		Limit:    10,
	})
	if err != nil {
		t.Fatalf("List returned error: %v", err)
	}
	if len(items) != 1 || items[0].TaskID != task.TaskID {
		t.Fatalf("expected one listed task, got %#v", items)
	}

	arbitrationApplied := true
	mock.ExpectQuery("SELECT payload").
		WithArgs(arbitrationApplied, 5).
		WillReturnRows(pgxmock.NewRows([]string{"payload"}).AddRow(payload))

	items, err = store.List(context.Background(), domain.ReviewListFilter{
		ArbitrationApplied: &arbitrationApplied,
		Limit:              5,
	})
	if err != nil {
		t.Fatalf("List returned error: %v", err)
	}
	if len(items) != 1 || items[0].TaskID != task.TaskID {
		t.Fatalf("expected one arbitrated listed task, got %#v", items)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet mock expectations: %v", err)
	}
}

func TestTaskStoreSaveReturnsVersionConflictWhenUpdateMissesRow(t *testing.T) {
	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("NewPool returned error: %v", err)
	}
	defer mock.Close()

	store := &TaskStore{pool: mock}
	task := &domain.ContractReviewTask{
		TaskID:       "task_001",
		Version:      2,
		ContractName: "测试合同",
		ContractType: domain.ContractTypeNDA,
		Status:       domain.TaskStatusCompleted,
		CurrentStage: domain.StageReport,
		UpdatedAt:    time.Now(),
	}

	mock.ExpectExec("UPDATE review_tasks").
		WithArgs(task.TaskID, int64(3), task.Status, task.CurrentStage, task.ContractType, task.NeedsHumanReview, task.UpdatedAt, pgxmock.AnyArg(), int64(2)).
		WillReturnResult(pgxmock.NewResult("UPDATE", 0))
	mock.ExpectQuery("SELECT EXISTS\\(SELECT 1 FROM review_tasks WHERE task_id = \\$1\\)").
		WithArgs(task.TaskID).
		WillReturnRows(pgxmock.NewRows([]string{"exists"}).AddRow(true))

	err = store.Save(context.Background(), task)
	if !errors.Is(err, domain.ErrTaskVersionConflict) {
		t.Fatalf("expected ErrTaskVersionConflict, got %v", err)
	}
	if task.Version != 2 {
		t.Fatalf("expected version rollback to 2, got %d", task.Version)
	}
}

func TestTaskStoreGetReturnsNotFound(t *testing.T) {
	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("NewPool returned error: %v", err)
	}
	defer mock.Close()

	store := &TaskStore{pool: mock}
	mock.ExpectQuery("SELECT payload FROM review_tasks WHERE task_id = \\$1").
		WithArgs("missing").
		WillReturnError(pgx.ErrNoRows)

	_, err = store.Get(context.Background(), "missing")
	if !errors.Is(err, domain.ErrReviewTaskNotFound) {
		t.Fatalf("expected ErrReviewTaskNotFound, got %v", err)
	}
}
