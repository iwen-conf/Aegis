package runner

import (
	"context"

	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/domain"
)

const ResumeActionSubmitHumanReview = domain.ResumeActionSubmitHumanReview

type ReviewLifecycle interface {
	CreateReview(ctx context.Context, request domain.CreateReviewRequest) (*domain.ContractReviewTask, error)
	ResumeReview(ctx context.Context, taskID string, request domain.ResumeReviewRequest) (*domain.ContractReviewTask, error)
	GetReview(ctx context.Context, taskID string) (*domain.ContractReviewTask, error)
}

type ReviewRuntime = domain.ReviewRuntimeState

type ReviewRunner struct {
	lifecycle ReviewLifecycle
}

func NewReviewRunner(lifecycle ReviewLifecycle) *ReviewRunner {
	return &ReviewRunner{lifecycle: lifecycle}
}

func (r *ReviewRunner) Start(ctx context.Context, request domain.CreateReviewRequest) (*domain.ContractReviewTask, ReviewRuntime, error) {
	task, err := r.lifecycle.CreateReview(ctx, request)
	if err != nil {
		return nil, ReviewRuntime{}, err
	}
	return task, RuntimeFromTask(task), nil
}

func (r *ReviewRunner) Resume(ctx context.Context, taskID string, request domain.ResumeReviewRequest) (*domain.ContractReviewTask, ReviewRuntime, error) {
	task, err := r.lifecycle.ResumeReview(ctx, taskID, request)
	if err != nil {
		return nil, ReviewRuntime{}, err
	}
	return task, RuntimeFromTask(task), nil
}

func (r *ReviewRunner) Runtime(ctx context.Context, taskID string) (ReviewRuntime, error) {
	task, err := r.lifecycle.GetReview(ctx, taskID)
	if err != nil {
		return ReviewRuntime{}, err
	}
	return RuntimeFromTask(task), nil
}

func RuntimeFromTask(task *domain.ContractReviewTask) ReviewRuntime {
	return domain.ReviewRuntimeStateFromTask(task)
}
