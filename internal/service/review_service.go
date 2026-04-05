package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"sort"
	"strconv"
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
	idempotency    ports.IdempotencyStore
	reportRenderer ports.ReportRenderer
}

func NewReviewService(workflow ReviewWorkflow, tasks ports.TaskStore, idempotency ports.IdempotencyStore, reportRenderer ports.ReportRenderer) *ReviewService {
	return &ReviewService{
		workflow:       workflow,
		tasks:          tasks,
		idempotency:    idempotency,
		reportRenderer: reportRenderer,
	}
}

func (s *ReviewService) CreateReview(ctx context.Context, request domain.CreateReviewRequest) (*domain.ContractReviewTask, error) {
	if strings.TrimSpace(request.ContractName) == "" {
		return nil, errors.New("请提供合同名称")
	}
	if len(request.FileData) > domain.MaxReviewUploadFileBytes {
		return nil, domain.ErrReviewUploadTooLarge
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
		RootTaskID:   "",
		ScopeID:      strings.TrimSpace(request.ScopeID),
		CreatedBy:    strings.TrimSpace(request.CreatedBy),
		Revision:     1,
		ContractName: strings.TrimSpace(request.ContractName),
		ContractType: request.ContractType,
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

	if existing, ok, err := s.lookupIdempotentTask(ctx, "create_review", request.IdempotencyKey); err != nil {
		return nil, err
	} else if ok {
		return existing, nil
	}

	if err := s.workflow.Execute(ctx, task, sourceName, content); err != nil {
		task.AddEvent(domain.TaskEventFailed, task.CurrentStage, "任务执行失败。", map[string]string{
			"error": err.Error(),
		})
		_ = s.tasks.Save(ctx, task)
		return nil, err
	}

	result, err := s.tasks.Get(ctx, task.TaskID)
	if err != nil {
		return nil, err
	}
	_ = s.persistIdempotentTask(ctx, "create_review", request.IdempotencyKey, result.TaskID)
	return result, nil
}

func (s *ReviewService) RerunReview(ctx context.Context, taskID, idempotencyKey string) (*domain.ContractReviewTask, error) {
	if existing, ok, err := s.lookupIdempotentTask(ctx, "rerun_review:"+taskID, idempotencyKey); err != nil {
		return nil, err
	} else if ok {
		return existing, nil
	}

	original, err := s.tasks.Get(ctx, taskID)
	if err != nil {
		return nil, err
	}
	if original.Status == domain.TaskStatusAwaitingHumanReview || original.Status == domain.TaskStatusPending {
		return nil, domain.ErrRerunBlocked
	}
	if strings.TrimSpace(original.OriginalText) == "" {
		return nil, domain.ErrReviewSourceMissing
	}

	now := time.Now()
	rootTaskID := original.RootTaskID
	if strings.TrimSpace(rootTaskID) == "" {
		rootTaskID = original.TaskID
	}

	task := &domain.ContractReviewTask{
		TaskID:       newTaskID(),
		RootTaskID:   rootTaskID,
		ParentTaskID: original.TaskID,
		ScopeID:      original.ScopeID,
		CreatedBy:    original.CreatedBy,
		Revision:     max(original.Revision+1, 2),
		ContractName: original.ContractName,
		ContractType: original.ContractType,
		Status:       domain.TaskStatusPending,
		CurrentStage: domain.StageIngest,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	task.AddEvent(domain.TaskEventRerunCreated, domain.StageIngest, "已基于历史任务创建新的审查版本。", map[string]string{
		"source_task_id": original.TaskID,
		"root_task_id":   rootTaskID,
		"revision":       strconv.Itoa(task.Revision),
	})

	if err := s.workflow.Execute(ctx, task, original.ContractName+".txt", []byte(original.OriginalText)); err != nil {
		task.AddEvent(domain.TaskEventFailed, task.CurrentStage, "重跑任务执行失败。", map[string]string{
			"error": err.Error(),
		})
		_ = s.tasks.Save(ctx, task)
		return nil, err
	}

	result, err := s.tasks.Get(ctx, task.TaskID)
	if err != nil {
		return nil, err
	}
	_ = s.persistIdempotentTask(ctx, "rerun_review:"+taskID, idempotencyKey, result.TaskID)
	return result, nil
}

func (s *ReviewService) GetReview(ctx context.Context, taskID string) (*domain.ContractReviewTask, error) {
	return s.tasks.Get(ctx, taskID)
}

func (s *ReviewService) GetTimeline(ctx context.Context, taskID string) ([]domain.TaskEvent, error) {
	task, err := s.tasks.Get(ctx, taskID)
	if err != nil {
		return nil, err
	}
	return append([]domain.TaskEvent(nil), task.Timeline...), nil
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

func (s *ReviewService) GetAdminOverview(ctx context.Context, limit int, scopeIDs []string) (*domain.ReviewAdminOverview, error) {
	recentLimit := limit
	if recentLimit <= 0 {
		recentLimit = 10
	}
	if recentLimit > 50 {
		recentLimit = 50
	}

	allItems, err := s.tasks.List(ctx, domain.ReviewListFilter{
		ScopeIDs: append([]string(nil), scopeIDs...),
	})
	if err != nil {
		return nil, err
	}

	recentItems, err := s.tasks.List(ctx, domain.ReviewListFilter{
		Limit:    recentLimit,
		ScopeIDs: append([]string(nil), scopeIDs...),
	})
	if err != nil {
		return nil, err
	}

	humanQueue, err := s.tasks.List(ctx, domain.ReviewListFilter{
		Status:   domain.TaskStatusAwaitingHumanReview,
		Limit:    recentLimit,
		ScopeIDs: append([]string(nil), scopeIDs...),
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

		switch {
		case item.Status == domain.TaskStatusCompleted && !item.HumanReviewApplied:
			overview.AutomationCounts.AutoCompleted++
		case item.Status == domain.TaskStatusAwaitingHumanReview || item.HumanReviewApplied:
			overview.AutomationCounts.EscalatedToHumanReview++
		}
	}

	overview.AutomationCounts.MeasuredTotal = overview.AutomationCounts.AutoCompleted + overview.AutomationCounts.EscalatedToHumanReview
	if overview.AutomationCounts.MeasuredTotal > 0 {
		overview.AutomationCounts.AutoCompletionRate = float64(overview.AutomationCounts.AutoCompleted) / float64(overview.AutomationCounts.MeasuredTotal)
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

func (s *ReviewService) ListHumanReviewQueue(ctx context.Context, limit int, scopeIDs []string) ([]domain.ReviewTaskSummary, error) {
	return s.ListReviews(ctx, domain.ReviewListFilter{
		Status:   domain.TaskStatusAwaitingHumanReview,
		Limit:    limit,
		ScopeIDs: append([]string(nil), scopeIDs...),
	})
}

func (s *ReviewService) ListReviewVersions(ctx context.Context, taskID string) ([]domain.ReviewTaskSummary, error) {
	task, err := s.tasks.Get(ctx, taskID)
	if err != nil {
		return nil, err
	}
	rootTaskID := task.RootTaskID
	if strings.TrimSpace(rootTaskID) == "" {
		rootTaskID = task.TaskID
	}

	items, err := s.tasks.List(ctx, domain.ReviewListFilter{
		RootTaskID: rootTaskID,
		Limit:      500,
	})
	if err != nil {
		return nil, err
	}

	sort.SliceStable(items, func(i, j int) bool {
		if items[i].Revision == items[j].Revision {
			return items[i].CreatedAt.Before(items[j].CreatedAt)
		}
		return items[i].Revision < items[j].Revision
	})

	return items, nil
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
	if existing, ok, err := s.lookupIdempotentTask(ctx, "resume_review:"+taskID, request.IdempotencyKey); err != nil {
		return nil, err
	} else if ok {
		return existing, nil
	}

	task, err := s.tasks.Get(ctx, taskID)
	if err != nil {
		return nil, err
	}
	if task.Status == domain.TaskStatusCompleted || task.Status == domain.TaskStatusFailed {
		return nil, domain.ErrTaskAlreadyFinalized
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

	result, err := s.tasks.Get(ctx, taskID)
	if err != nil {
		return nil, err
	}
	_ = s.persistIdempotentTask(ctx, "resume_review:"+taskID, request.IdempotencyKey, result.TaskID)
	return result, nil
}

func newTaskID() string {
	buffer := make([]byte, 6)
	if _, err := rand.Read(buffer); err != nil {
		return "review_task"
	}
	return "review_" + hex.EncodeToString(buffer)
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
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

func (s *ReviewService) lookupIdempotentTask(ctx context.Context, scope, key string) (*domain.ContractReviewTask, bool, error) {
	if strings.TrimSpace(key) == "" || s.idempotency == nil {
		return nil, false, nil
	}
	taskID, ok, err := s.idempotency.Get(ctx, scope, key)
	if err != nil {
		return nil, false, err
	}
	if !ok {
		return nil, false, nil
	}
	task, err := s.tasks.Get(ctx, taskID)
	if err != nil {
		return nil, false, nil
	}
	return task, true, nil
}

func (s *ReviewService) persistIdempotentTask(ctx context.Context, scope, key, taskID string) error {
	if strings.TrimSpace(key) == "" || s.idempotency == nil {
		return nil
	}
	return s.idempotency.Save(ctx, scope, key, taskID)
}
