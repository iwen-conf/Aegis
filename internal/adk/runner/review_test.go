package runner

import (
	"context"
	"errors"
	"testing"
	"time"

	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/domain"
)

type stubLifecycle struct {
	task *domain.ContractReviewTask
	err  error
}

func (s *stubLifecycle) CreateReview(context.Context, domain.CreateReviewRequest) (*domain.ContractReviewTask, error) {
	return s.task, s.err
}

func (s *stubLifecycle) ResumeReview(context.Context, string, domain.ResumeReviewRequest) (*domain.ContractReviewTask, error) {
	return s.task, s.err
}

func (s *stubLifecycle) GetReview(context.Context, string) (*domain.ContractReviewTask, error) {
	return s.task, s.err
}

func TestRuntimeFromTaskIncludesResumeAction(t *testing.T) {
	task := &domain.ContractReviewTask{
		TaskID:           "review_123",
		Status:           domain.TaskStatusAwaitingHumanReview,
		CurrentStage:     domain.StageHumanReview,
		NeedsHumanReview: true,
		CheckpointID:     "review:v1:review_123:r1:human_review",
		LastError:        "requires human input",
		UpdatedAt:        time.Unix(1700000000, 0),
	}

	runtime := RuntimeFromTask(task)
	if runtime.TaskID != task.TaskID {
		t.Fatalf("expected task id %s, got %s", task.TaskID, runtime.TaskID)
	}
	if runtime.ResumeAction != ResumeActionSubmitHumanReview {
		t.Fatalf("expected resume action %s, got %s", ResumeActionSubmitHumanReview, runtime.ResumeAction)
	}
	if runtime.UpdatedAt != task.UpdatedAt.Unix() {
		t.Fatalf("expected updated_at_unix %d, got %d", task.UpdatedAt.Unix(), runtime.UpdatedAt)
	}
}

func TestReviewRunnerRuntimeDelegatesToLifecycle(t *testing.T) {
	expected := &domain.ContractReviewTask{
		TaskID:       "review_456",
		Status:       domain.TaskStatusCompleted,
		CurrentStage: domain.StageReport,
		UpdatedAt:    time.Unix(1700000100, 0),
	}

	runner := NewReviewRunner(&stubLifecycle{task: expected})
	runtime, err := runner.Runtime(context.Background(), expected.TaskID)
	if err != nil {
		t.Fatalf("Runtime() returned error: %v", err)
	}
	if runtime.TaskID != expected.TaskID {
		t.Fatalf("expected task id %s, got %s", expected.TaskID, runtime.TaskID)
	}
	if runtime.ResumeAction != "" {
		t.Fatalf("expected empty resume action for completed task, got %s", runtime.ResumeAction)
	}
}

func TestReviewRunnerStartPropagatesErrors(t *testing.T) {
	expectedErr := errors.New("create failed")
	runner := NewReviewRunner(&stubLifecycle{err: expectedErr})

	_, _, err := runner.Start(context.Background(), domain.CreateReviewRequest{})
	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected error %v, got %v", expectedErr, err)
	}
}

func TestReviewRunnerResumeDelegatesToLifecycle(t *testing.T) {
	expected := &domain.ContractReviewTask{
		TaskID:       "review_789",
		Status:       domain.TaskStatusCompleted,
		CurrentStage: domain.StageReport,
		UpdatedAt:    time.Unix(1700000200, 0),
	}

	runner := NewReviewRunner(&stubLifecycle{task: expected})
	task, runtime, err := runner.Resume(context.Background(), expected.TaskID, domain.ResumeReviewRequest{
		Reviewer: "法务负责人",
		Action:   "approved",
	})
	if err != nil {
		t.Fatalf("Resume() returned error: %v", err)
	}
	if task.TaskID != expected.TaskID || runtime.TaskID != expected.TaskID {
		t.Fatalf("expected resume to return task %s, got task=%s runtime=%s", expected.TaskID, task.TaskID, runtime.TaskID)
	}
}
