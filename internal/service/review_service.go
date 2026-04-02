package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"sort"
	"strings"
	"time"

	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/domain"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/ports"
)

type ReviewWorkflow interface {
	Execute(ctx context.Context, task *domain.ContractReviewTask, sourceName string, content []byte) error
	Resume(ctx context.Context, task *domain.ContractReviewTask, decision domain.HumanReviewDecision) error
}

type ReviewService struct {
	workflow       ReviewWorkflow
	tasks          ports.TaskStore
	reportRenderer ports.ReportRenderer
}

func NewReviewService(workflow ReviewWorkflow, tasks ports.TaskStore, reportRenderer ports.ReportRenderer) *ReviewService {
	return &ReviewService{
		workflow:       workflow,
		tasks:          tasks,
		reportRenderer: reportRenderer,
	}
}

func (s *ReviewService) CreateReview(ctx context.Context, request domain.CreateReviewRequest) (*domain.ContractReviewTask, error) {
	if strings.TrimSpace(request.ContractName) == "" {
		return nil, errors.New("请提供合同名称")
	}

	content := request.FileData
	if len(content) == 0 {
		content = []byte(strings.TrimSpace(request.Content))
	}
	if len(content) == 0 {
		return nil, errors.New("请提供合同正文或上传合同文件")
	}

	sourceName := strings.TrimSpace(request.FileName)
	if sourceName == "" {
		sourceName = strings.TrimSpace(request.ContractName) + ".txt"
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

	if err := s.workflow.Execute(ctx, task, sourceName, content); err != nil {
		return nil, err
	}

	return s.tasks.Get(ctx, task.TaskID)
}

func (s *ReviewService) GetReview(ctx context.Context, taskID string) (*domain.ContractReviewTask, error) {
	return s.tasks.Get(ctx, taskID)
}

func (s *ReviewService) GetReport(ctx context.Context, taskID string) (*domain.ReviewReport, error) {
	task, err := s.tasks.Get(ctx, taskID)
	if err != nil {
		return nil, err
	}
	if task.Report == nil {
		return nil, domain.ErrReportNotFound
	}
	return task.Report, nil
}

func (s *ReviewService) GetAdminOverview(ctx context.Context, limit int) (*domain.ReviewAdminOverview, error) {
	recentLimit := limit
	if recentLimit <= 0 {
		recentLimit = 10
	}
	if recentLimit > 50 {
		recentLimit = 50
	}

	allItems, err := s.tasks.List(ctx, domain.ReviewListFilter{})
	if err != nil {
		return nil, err
	}

	recentItems, err := s.tasks.List(ctx, domain.ReviewListFilter{Limit: recentLimit})
	if err != nil {
		return nil, err
	}

	humanQueue, err := s.tasks.List(ctx, domain.ReviewListFilter{
		Status: domain.TaskStatusAwaitingHumanReview,
		Limit:  recentLimit,
	})
	if err != nil {
		return nil, err
	}

	overview := &domain.ReviewAdminOverview{
		RecentItems:      recentItems,
		HumanReviewQueue: humanQueue,
		GeneratedAt:      time.Now(),
	}

	for _, item := range allItems {
		overview.StatusCounts.Total++
		switch item.Status {
		case domain.TaskStatusPending:
			overview.StatusCounts.Pending++
		case domain.TaskStatusAwaitingHumanReview:
			overview.StatusCounts.AwaitingHumanReview++
		case domain.TaskStatusCompleted:
			overview.StatusCounts.Completed++
		case domain.TaskStatusFailed:
			overview.StatusCounts.Failed++
		}

		switch item.ContractType {
		case domain.ContractTypeSoftwareDevelopment:
			overview.ContractTypeCounts.SoftwareDevelopment++
		case domain.ContractTypeNDA:
			overview.ContractTypeCounts.NDA++
		default:
			overview.ContractTypeCounts.Unknown++
		}
	}

	return overview, nil
}

func (s *ReviewService) ListReviews(ctx context.Context, filter domain.ReviewListFilter) ([]domain.ReviewTaskSummary, error) {
	summaries, err := s.tasks.List(ctx, normalizeReviewListFilter(filter))
	if err != nil {
		return nil, err
	}

	sort.SliceStable(summaries, func(i, j int) bool {
		return summaries[i].UpdatedAt.After(summaries[j].UpdatedAt)
	})

	return summaries, nil
}

func (s *ReviewService) ListHumanReviewQueue(ctx context.Context, limit int) ([]domain.ReviewTaskSummary, error) {
	return s.ListReviews(ctx, domain.ReviewListFilter{
		Status: domain.TaskStatusAwaitingHumanReview,
		Limit:  limit,
	})
}

func (s *ReviewService) ExportReport(ctx context.Context, taskID string, format domain.ReportFormat) (*domain.ReviewReportExport, error) {
	task, err := s.tasks.Get(ctx, taskID)
	if err != nil {
		return nil, err
	}
	if task.Report == nil {
		return nil, domain.ErrReportNotFound
	}

	switch format {
	case domain.ReportFormatJSON:
		content, err := json.MarshalIndent(task.Report, "", "  ")
		if err != nil {
			return nil, err
		}
		return &domain.ReviewReportExport{
			TaskID:      taskID,
			Format:      format,
			FileName:    taskID + ".report.json",
			ContentType: "application/json; charset=utf-8",
			Content:     string(content),
			GeneratedAt: time.Now(),
		}, nil
	case domain.ReportFormatMarkdown:
		content, err := s.reportRenderer.RenderMarkdown(ctx, task)
		if err != nil {
			return nil, err
		}
		return &domain.ReviewReportExport{
			TaskID:      taskID,
			Format:      format,
			FileName:    taskID + ".report.md",
			ContentType: "text/markdown; charset=utf-8",
			Content:     content,
			GeneratedAt: time.Now(),
		}, nil
	default:
		return nil, errors.New("当前报告导出格式暂不支持")
	}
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

func normalizeReviewListFilter(filter domain.ReviewListFilter) domain.ReviewListFilter {
	if filter.Limit <= 0 {
		filter.Limit = 20
	}
	if filter.Limit > 100 {
		filter.Limit = 100
	}
	filter.Query = strings.TrimSpace(filter.Query)
	return filter
}
