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

	"github.com/google/uuid"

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

	if existing, ok, err := s.lookupIdempotentTask(ctx, "create_review", request.IdempotencyKey); err != nil {
		return nil, err
	} else if ok {
		if err := s.attachProjectContext(ctx, existing); err != nil {
			return nil, err
		}
		return existing, nil
	}

	projectID, projectName, err := s.resolveProjectIdentity(ctx, request.ProjectID, request.ProjectName)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	task := &domain.ContractReviewTask{
		TaskID:       newTaskID(),
		RootTaskID:   "",
		ContractID:   newContractID(),
		ProjectID:    projectID,
		ProjectName:  projectName,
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
	if err := s.attachProjectContext(ctx, task); err != nil {
		return nil, err
	}
	task.AddEvent(domain.TaskEventCreated, domain.StageIngest, "审查任务已创建，等待开始处理。", map[string]string{
		"contract_name": task.ContractName,
		"contract_type": string(task.ContractType),
		"contract_id":   task.ContractID,
		"project_id":    task.ProjectID,
	})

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
	if err := s.attachProjectContext(ctx, result); err != nil {
		return nil, err
	}
	_ = s.persistIdempotentTask(ctx, "create_review", request.IdempotencyKey, result.TaskID)
	return result, nil
}

func (s *ReviewService) RerunReview(ctx context.Context, taskID, idempotencyKey string) (*domain.ContractReviewTask, error) {
	if existing, ok, err := s.lookupIdempotentTask(ctx, "rerun_review:"+taskID, idempotencyKey); err != nil {
		return nil, err
	} else if ok {
		if err := s.attachProjectContext(ctx, existing); err != nil {
			return nil, err
		}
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
		ContractID:   contractIDOrFallback(original),
		ProjectID:    strings.TrimSpace(original.ProjectID),
		ProjectName:  strings.TrimSpace(original.ProjectName),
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
	if err := s.attachProjectContext(ctx, task); err != nil {
		return nil, err
	}
	task.AddEvent(domain.TaskEventRerunCreated, domain.StageIngest, "已基于历史任务创建新的审查版本。", map[string]string{
		"source_task_id": original.TaskID,
		"root_task_id":   rootTaskID,
		"revision":       strconv.Itoa(task.Revision),
		"contract_id":    task.ContractID,
		"project_id":     task.ProjectID,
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
	if err := s.attachProjectContext(ctx, result); err != nil {
		return nil, err
	}
	_ = s.persistIdempotentTask(ctx, "rerun_review:"+taskID, idempotencyKey, result.TaskID)
	return result, nil
}

func (s *ReviewService) GetReview(ctx context.Context, taskID string) (*domain.ContractReviewTask, error) {
	task, err := s.tasks.Get(ctx, taskID)
	if err != nil {
		return nil, err
	}
	if err := s.attachProjectContext(ctx, task); err != nil {
		return nil, err
	}
	return task, nil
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

func (s *ReviewService) GetProjectContext(ctx context.Context, projectID string, scopeIDs []string) (*domain.ProjectContext, error) {
	trimmedProjectID := strings.TrimSpace(projectID)
	if trimmedProjectID == "" {
		return nil, domain.ErrProjectContextNotFound
	}

	items, err := s.tasks.List(ctx, domain.ReviewListFilter{
		ProjectID: trimmedProjectID,
		ScopeIDs:  append([]string(nil), scopeIDs...),
		Limit:     500,
	})
	if err != nil {
		return nil, err
	}

	return buildProjectContext(trimmedProjectID, items)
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
		if item.ArbitrationApplied {
			overview.AutomationCounts.ArbitrationApplied++
			if item.Status == domain.TaskStatusAwaitingHumanReview || item.HumanReviewApplied {
				overview.AutomationCounts.ArbitratedEscalated++
			}
			switch item.ArbitrationFeedback {
			case domain.ArbitrationFeedbackCorrect:
				overview.AutomationCounts.ArbitrationCorrect++
			case domain.ArbitrationFeedbackInsufficient:
				overview.AutomationCounts.ArbitrationInsufficient++
			case domain.ArbitrationFeedbackWrong:
				overview.AutomationCounts.ArbitrationWrong++
			}
		}
	}

	overview.AutomationCounts.MeasuredTotal = overview.AutomationCounts.AutoCompleted + overview.AutomationCounts.EscalatedToHumanReview
	if overview.AutomationCounts.MeasuredTotal > 0 {
		overview.AutomationCounts.AutoCompletionRate = float64(overview.AutomationCounts.AutoCompleted) / float64(overview.AutomationCounts.MeasuredTotal)
		overview.AutomationCounts.ArbitrationRate = float64(overview.AutomationCounts.ArbitrationApplied) / float64(overview.AutomationCounts.MeasuredTotal)
	}
	if overview.AutomationCounts.ArbitrationApplied > 0 {
		overview.AutomationCounts.ArbitratedEscalationRate = float64(overview.AutomationCounts.ArbitratedEscalated) / float64(overview.AutomationCounts.ArbitrationApplied)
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
	if err := s.attachProjectContext(ctx, task); err != nil {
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
		if err := s.attachProjectContext(ctx, existing); err != nil {
			return nil, err
		}
		return existing, nil
	}

	task, err := s.tasks.Get(ctx, taskID)
	if err != nil {
		return nil, err
	}
	if task.Status == domain.TaskStatusCompleted || task.Status == domain.TaskStatusFailed {
		return nil, domain.ErrTaskAlreadyFinalized
	}

	arbitrationFeedbackInput := strings.TrimSpace(request.ArbitrationFeedback)
	arbitrationFeedback := domain.NormalizeArbitrationFeedback(arbitrationFeedbackInput)
	if arbitrationFeedbackInput != "" && arbitrationFeedback == "" {
		return nil, domain.ErrArbitrationFeedbackInvalid
	}
	if !task.Summary().ArbitrationApplied {
		arbitrationFeedback = ""
	}
	if task.Summary().ArbitrationApplied && arbitrationFeedback == "" {
		return nil, domain.ErrArbitrationFeedbackRequired
	}

	decision := domain.HumanReviewDecision{
		Action:              strings.TrimSpace(request.Action),
		Reviewer:            strings.TrimSpace(request.Reviewer),
		Notes:               strings.TrimSpace(request.Notes),
		ArbitrationFeedback: arbitrationFeedback,
		DecidedAt:           time.Now(),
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
	if err := s.attachProjectContext(ctx, result); err != nil {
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

func newContractID() string {
	return uuid.NewString()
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
	filter.ContractID = strings.TrimSpace(filter.ContractID)
	filter.ProjectID = strings.TrimSpace(filter.ProjectID)
	filter.ArbitrationFeedback = domain.NormalizeArbitrationFeedback(string(filter.ArbitrationFeedback))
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

func (s *ReviewService) resolveProjectIdentity(ctx context.Context, projectID, projectName string) (string, string, error) {
	trimmedProjectID := strings.TrimSpace(projectID)
	trimmedProjectName := strings.TrimSpace(projectName)

	if trimmedProjectID == "" {
		if trimmedProjectName == "" {
			return "", "", nil
		}
		return uuid.NewString(), trimmedProjectName, nil
	}

	if trimmedProjectName != "" {
		return trimmedProjectID, trimmedProjectName, nil
	}

	projectContext, err := s.GetProjectContext(ctx, trimmedProjectID, nil)
	if err != nil {
		if errors.Is(err, domain.ErrProjectContextNotFound) {
			return trimmedProjectID, "", nil
		}
		return "", "", err
	}

	return trimmedProjectID, strings.TrimSpace(projectContext.ProjectName), nil
}

func (s *ReviewService) attachProjectContext(ctx context.Context, task *domain.ContractReviewTask) error {
	if task == nil {
		return nil
	}

	if strings.TrimSpace(task.ProjectID) == "" {
		task.ProjectContext = nil
		return nil
	}

	projectContext, err := s.GetProjectContext(ctx, task.ProjectID, nil)
	if err != nil {
		if !errors.Is(err, domain.ErrProjectContextNotFound) {
			return err
		}
		task.ProjectContext = &domain.ProjectContext{
			ProjectID:   task.ProjectID,
			ProjectName: task.ProjectName,
			GeneratedAt: time.Now(),
		}
		return nil
	}

	if strings.TrimSpace(projectContext.ProjectName) == "" {
		projectContext.ProjectName = strings.TrimSpace(task.ProjectName)
	}
	if strings.TrimSpace(task.ProjectName) == "" {
		task.ProjectName = strings.TrimSpace(projectContext.ProjectName)
	}

	task.ProjectContext = projectContext
	return nil
}

func buildProjectContext(projectID string, items []domain.ReviewTaskSummary) (*domain.ProjectContext, error) {
	if len(items) == 0 {
		return nil, domain.ErrProjectContextNotFound
	}

	latestByContract := make(map[string]domain.ReviewTaskSummary, len(items))
	projectName := ""
	for _, item := range items {
		if strings.TrimSpace(projectName) == "" && strings.TrimSpace(item.ProjectName) != "" {
			projectName = strings.TrimSpace(item.ProjectName)
		}

		contractKey := strings.TrimSpace(item.ContractID)
		if contractKey == "" {
			contractKey = strings.TrimSpace(item.TaskID)
		}

		existing, ok := latestByContract[contractKey]
		if !ok || newerProjectItem(item, existing) {
			latestByContract[contractKey] = item
		}
	}

	links := make([]domain.ProjectContractLink, 0, len(latestByContract))
	for _, item := range latestByContract {
		links = append(links, domain.ProjectContractLink{
			ContractID:      contractIDFromSummary(item),
			TaskID:          item.TaskID,
			ContractName:    item.ContractName,
			ContractType:    item.ContractType,
			Status:          item.Status,
			CurrentStage:    item.CurrentStage,
			HighRiskCount:   item.HighRiskCount,
			MediumRiskCount: item.MediumRiskCount,
			LowRiskCount:    item.LowRiskCount,
			ReportSummary:   item.ReportSummary,
			ContentExcerpt:  item.ContentExcerpt,
			UpdatedAt:       item.UpdatedAt,
		})
	}

	sort.SliceStable(links, func(i, j int) bool {
		if links[i].UpdatedAt.Equal(links[j].UpdatedAt) {
			return links[i].ContractName < links[j].ContractName
		}
		return links[i].UpdatedAt.After(links[j].UpdatedAt)
	})

	return &domain.ProjectContext{
		ProjectID:   strings.TrimSpace(projectID),
		ProjectName: projectName,
		Contracts:   links,
		GeneratedAt: time.Now(),
	}, nil
}

func newerProjectItem(candidate, current domain.ReviewTaskSummary) bool {
	if candidate.Revision != current.Revision {
		return candidate.Revision > current.Revision
	}
	if candidate.Version != current.Version {
		return candidate.Version > current.Version
	}
	if !candidate.UpdatedAt.Equal(current.UpdatedAt) {
		return candidate.UpdatedAt.After(current.UpdatedAt)
	}
	return candidate.TaskID > current.TaskID
}

func contractIDFromSummary(item domain.ReviewTaskSummary) string {
	if trimmed := strings.TrimSpace(item.ContractID); trimmed != "" {
		return trimmed
	}
	return strings.TrimSpace(item.TaskID)
}

func contractIDOrFallback(task *domain.ContractReviewTask) string {
	if task == nil {
		return newContractID()
	}
	if trimmed := strings.TrimSpace(task.ContractID); trimmed != "" {
		return trimmed
	}
	return newContractID()
}
