package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/domain"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/ports"
)

type ReviewWorkflow interface {
	Execute(ctx context.Context, task *domain.ContractReviewTask, content string) error
	Resume(ctx context.Context, task *domain.ContractReviewTask, decision domain.HumanReviewDecision) error
}

type ReviewService struct {
	workflow ReviewWorkflow
	tasks    ports.TaskStore
}

func NewReviewService(workflow ReviewWorkflow, tasks ports.TaskStore) *ReviewService {
	return &ReviewService{
		workflow: workflow,
		tasks:    tasks,
	}
}

func (s *ReviewService) CreateReview(ctx context.Context, request domain.CreateReviewRequest) (*domain.ContractReviewTask, error) {
	if strings.TrimSpace(request.ContractName) == "" {
		return nil, errors.New("请提供合同名称")
	}
	if strings.TrimSpace(request.Content) == "" {
		return nil, errors.New("请提供合同正文")
	}

	now := time.Now()
	task := &domain.ContractReviewTask{
		TaskID:       newTaskID(),
		ContractName: strings.TrimSpace(request.ContractName),
		ContractType: request.ContractType,
		Status:       domain.TaskStatusPending,
		CurrentStage: domain.StageIngest,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if err := s.workflow.Execute(ctx, task, request.Content); err != nil {
		return nil, err
	}

	return s.tasks.Get(ctx, task.TaskID)
}

func (s *ReviewService) GetReview(ctx context.Context, taskID string) (*domain.ContractReviewTask, error) {
	return s.tasks.Get(ctx, taskID)
}

func (s *ReviewService) ResumeReview(ctx context.Context, taskID string, request domain.ResumeReviewRequest) (*domain.ContractReviewTask, error) {
	task, err := s.tasks.Get(ctx, taskID)
	if err != nil {
		return nil, err
	}

	decision := domain.HumanReviewDecision{
		Action:    strings.TrimSpace(request.Action),
		Reviewer:  strings.TrimSpace(request.Reviewer),
		Notes:     strings.TrimSpace(request.Notes),
		DecidedAt: time.Now(),
	}
	if decision.Reviewer == "" {
		decision.Reviewer = "人工复核"
	}

	if err := s.workflow.Resume(ctx, task, decision); err != nil {
		return nil, err
	}

	return s.tasks.Get(ctx, taskID)
}

func newTaskID() string {
	buffer := make([]byte, 6)
	if _, err := rand.Read(buffer); err != nil {
		return "review_task"
	}
	return "review_" + hex.EncodeToString(buffer)
}
