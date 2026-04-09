package memory

import (
	"context"
	"sort"
	"strings"
	"sync"

	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/domain"
)

type TaskStore struct {
	mu    sync.RWMutex
	tasks map[string]*domain.ContractReviewTask
}

func NewTaskStore() *TaskStore {
	return &TaskStore{
		tasks: make(map[string]*domain.ContractReviewTask),
	}
}

func (s *TaskStore) Save(_ context.Context, task *domain.ContractReviewTask) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	existing, ok := s.tasks[task.TaskID]
	if !ok {
		task.Version = 1
		s.tasks[task.TaskID] = cloneTask(task)
		return nil
	}

	if task.Version != existing.Version {
		return domain.ErrTaskVersionConflict
	}

	cloned := cloneTask(task)
	cloned.Version++
	task.Version = cloned.Version
	s.tasks[task.TaskID] = cloned
	return nil
}

func (s *TaskStore) Get(_ context.Context, taskID string) (*domain.ContractReviewTask, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	task, ok := s.tasks[taskID]
	if !ok {
		return nil, domain.ErrReviewTaskNotFound
	}
	return cloneTask(task), nil
}

func (s *TaskStore) List(_ context.Context, filter domain.ReviewListFilter) ([]domain.ReviewTaskSummary, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	summaries := make([]domain.ReviewTaskSummary, 0, len(s.tasks))
	for _, task := range s.tasks {
		if !matchesTaskFilter(task, filter) {
			continue
		}
		summaries = append(summaries, cloneTask(task).Summary())
	}

	sort.SliceStable(summaries, func(i, j int) bool {
		return summaries[i].UpdatedAt.After(summaries[j].UpdatedAt)
	})

	if filter.Limit > 0 && len(summaries) > filter.Limit {
		summaries = summaries[:filter.Limit]
	}

	return summaries, nil
}

type CheckpointStore struct {
	mu          sync.RWMutex
	checkpoints map[string]*domain.ReviewCheckpoint
	graphs      map[string][]byte
}

func NewCheckpointStore() *CheckpointStore {
	return &CheckpointStore{
		checkpoints: make(map[string]*domain.ReviewCheckpoint),
		graphs:      make(map[string][]byte),
	}
}

func (s *CheckpointStore) Save(_ context.Context, checkpoint *domain.ReviewCheckpoint) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.checkpoints[checkpoint.CheckpointID] = cloneCheckpoint(checkpoint)
	return nil
}

func (s *CheckpointStore) Get(_ context.Context, checkpointID, scopeID string) (*domain.ReviewCheckpoint, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	checkpoint, ok := s.checkpoints[checkpointID]
	if !ok {
		return nil, domain.ErrCheckpointNotFound
	}
	if strings.TrimSpace(checkpoint.ScopeID) != strings.TrimSpace(scopeID) {
		return nil, domain.ErrCheckpointMismatch
	}
	return cloneCheckpoint(checkpoint), nil
}

func (s *CheckpointStore) GetGraph(_ context.Context, checkpointID string) ([]byte, bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	graph, ok := s.graphs[checkpointID]
	if !ok {
		return nil, false, nil
	}
	return append([]byte(nil), graph...), true, nil
}

func (s *CheckpointStore) SetGraph(_ context.Context, checkpointID string, checkpoint []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.graphs[checkpointID] = append([]byte(nil), checkpoint...)
	return nil
}

func (s *CheckpointStore) Delete(_ context.Context, checkpointID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.checkpoints, checkpointID)
	delete(s.graphs, checkpointID)
	return nil
}

func cloneTask(task *domain.ContractReviewTask) *domain.ContractReviewTask {
	if task == nil {
		return nil
	}

	cloned := *task
	cloned.Blocks = cloneStringMap(task.Blocks)
	cloned.ValidationErrors = append([]string(nil), task.ValidationErrors...)
	cloned.RuleHits = append([]string(nil), task.RuleHits...)
	cloned.PendingQuestions = append([]string(nil), task.PendingQuestions...)
	cloned.RiskItems = append([]domain.RiskItem(nil), task.RiskItems...)
	cloned.Findings = append([]domain.SpecialistFinding(nil), task.Findings...)
	cloned.Timeline = append([]domain.TaskEvent(nil), task.Timeline...)
	if task.Alert != nil {
		alert := *task.Alert
		cloned.Alert = &alert
	}
	if task.HumanDecision != nil {
		decision := *task.HumanDecision
		cloned.HumanDecision = &decision
	}
	if task.Report != nil {
		report := *task.Report
		report.RiskItems = append([]domain.RiskItem(nil), task.Report.RiskItems...)
		cloned.Report = &report
	}
	if task.ProjectContext != nil {
		projectContext := *task.ProjectContext
		projectContext.Contracts = append([]domain.ProjectContractLink(nil), task.ProjectContext.Contracts...)
		cloned.ProjectContext = &projectContext
	}

	return &cloned
}

func cloneCheckpoint(checkpoint *domain.ReviewCheckpoint) *domain.ReviewCheckpoint {
	if checkpoint == nil {
		return nil
	}

	cloned := *checkpoint
	cloned.PendingQuestions = append([]string(nil), checkpoint.PendingQuestions...)
	cloned.InterruptIDs = append([]string(nil), checkpoint.InterruptIDs...)
	return &cloned
}

func cloneStringMap(source map[string]string) map[string]string {
	if source == nil {
		return nil
	}

	target := make(map[string]string, len(source))
	for key, value := range source {
		target[key] = value
	}
	return target
}

func matchesTaskFilter(task *domain.ContractReviewTask, filter domain.ReviewListFilter) bool {
	if len(filter.ScopeIDs) > 0 {
		if strings.TrimSpace(task.ScopeID) == "" {
			return false
		}

		allowed := false
		for _, scopeID := range filter.ScopeIDs {
			if strings.TrimSpace(scopeID) == strings.TrimSpace(task.ScopeID) {
				allowed = true
				break
			}
		}
		if !allowed {
			return false
		}
	}
	if filter.Status != "" && task.Status != filter.Status {
		return false
	}
	if filter.ContractType != "" && filter.ContractType != domain.ContractTypeUnknown && task.ContractType != filter.ContractType {
		return false
	}
	if filter.ArbitrationApplied != nil {
		if task.Summary().ArbitrationApplied != *filter.ArbitrationApplied {
			return false
		}
	}
	if filter.ArbitrationFeedback != "" {
		if task.Summary().ArbitrationFeedback != filter.ArbitrationFeedback {
			return false
		}
	}
	if filter.ContractID != "" {
		taskContractID := strings.TrimSpace(task.ContractID)
		if taskContractID == "" {
			taskContractID = strings.TrimSpace(task.TaskID)
		}
		if taskContractID != filter.ContractID {
			return false
		}
	}
	if filter.ProjectID != "" && strings.TrimSpace(task.ProjectID) != filter.ProjectID {
		return false
	}
	if filter.RootTaskID != "" && task.RootTaskID != filter.RootTaskID {
		return false
	}
	if filter.Query == "" {
		return true
	}

	query := strings.ToLower(filter.Query)
	if strings.Contains(strings.ToLower(task.TaskID), query) {
		return true
	}
	if strings.Contains(strings.ToLower(task.ContractID), query) {
		return true
	}
	if strings.Contains(strings.ToLower(task.ProjectID), query) {
		return true
	}
	if strings.Contains(strings.ToLower(task.ProjectName), query) {
		return true
	}
	if strings.Contains(strings.ToLower(task.ContractName), query) {
		return true
	}
	if task.Report != nil && strings.Contains(strings.ToLower(task.Report.Summary), query) {
		return true
	}
	return false
}
