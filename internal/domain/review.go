package domain

import (
	"errors"
	"strings"
	"time"
)

var (
	ErrReviewTaskNotFound          = errors.New("review task not found")
	ErrProjectContextNotFound      = errors.New("project context not found")
	ErrCheckpointNotFound          = errors.New("checkpoint not found")
	ErrCheckpointInvalid           = errors.New("review checkpoint invalid")
	ErrCheckpointMismatch          = errors.New("review checkpoint mismatch")
	ErrHumanReviewNotReady         = errors.New("review task is not waiting for human review")
	ErrArbitrationFeedbackRequired = errors.New("arbitration feedback is required")
	ErrArbitrationFeedbackInvalid  = errors.New("arbitration feedback is invalid")
	ErrReportNotFound              = errors.New("review report not found")
	ErrReviewSourceMissing         = errors.New("review source content not found")
	ErrTaskVersionConflict         = errors.New("review task version conflict")
	ErrTaskAlreadyFinalized        = errors.New("review task already finalized")
	ErrRerunBlocked                = errors.New("review task rerun blocked")
	ErrAccessDenied                = errors.New("review access denied")
	ErrScopeSelectionNeeded        = errors.New("review scope selection required")
	ErrScopeNotAllowed             = errors.New("review scope not allowed")
)

type ContractType string

const (
	ContractTypeUnknown             ContractType = "unknown"
	ContractTypeSoftwareDevelopment ContractType = "software_development_agreement"
	ContractTypeNDA                 ContractType = "nda"
)

func NormalizeContractType(value string) ContractType {
	switch strings.TrimSpace(strings.ToLower(value)) {
	case "", "unknown":
		return ContractTypeUnknown
	case string(ContractTypeSoftwareDevelopment):
		return ContractTypeSoftwareDevelopment
	case string(ContractTypeNDA):
		return ContractTypeNDA
	default:
		return ContractTypeUnknown
	}
}

type TaskStatus string

const (
	TaskStatusPending             TaskStatus = "pending"
	TaskStatusAwaitingHumanReview TaskStatus = "awaiting_human_review"
	TaskStatusCompleted           TaskStatus = "completed"
	TaskStatusFailed              TaskStatus = "failed"
)

const ResumeActionSubmitHumanReview = "submit_human_review"

type ReviewStage string

const (
	StageIngest      ReviewStage = "ingest"
	StageParse       ReviewStage = "parse"
	StageRules       ReviewStage = "rules"
	StageSpecialist  ReviewStage = "specialist_review"
	StageAggregate   ReviewStage = "aggregate"
	StageHumanReview ReviewStage = "human_review"
	StageReport      ReviewStage = "report"
)

type TaskEventType string

const (
	TaskEventCreated              TaskEventType = "task_created"
	TaskEventParseCompleted       TaskEventType = "parse_completed"
	TaskEventRulesEvaluated       TaskEventType = "rules_evaluated"
	TaskEventSpecialistCompleted  TaskEventType = "specialist_completed"
	TaskEventAggregateCompleted   TaskEventType = "aggregate_completed"
	TaskEventHumanReviewQueued    TaskEventType = "human_review_queued"
	TaskEventHumanReviewCompleted TaskEventType = "human_review_completed"
	TaskEventReportGenerated      TaskEventType = "report_generated"
	TaskEventRerunCreated         TaskEventType = "task_rerun_created"
	TaskEventFailed               TaskEventType = "task_failed"
)

type RiskLevel string

const (
	RiskLevelLow    RiskLevel = "low"
	RiskLevelMedium RiskLevel = "medium"
	RiskLevelHigh   RiskLevel = "high"
)

type SpecialistAgent string

const (
	SpecialistAgentLegal   SpecialistAgent = "legal"
	SpecialistAgentFinance SpecialistAgent = "finance"
	SpecialistAgentBiz     SpecialistAgent = "business"
	SpecialistAgentSystem  SpecialistAgent = "system"
	SpecialistAgentHuman   SpecialistAgent = "human_reviewer"
)

type ParseResult struct {
	ContractType ContractType      `json:"contract_type"`
	OriginalText string            `json:"original_text"`
	Blocks       map[string]string `json:"blocks"`
}

type KnowledgeSnippet struct {
	ID      string          `json:"id"`
	Title   string          `json:"title"`
	Source  string          `json:"source"`
	Summary string          `json:"summary"`
	Content string          `json:"content"`
	Tags    []string        `json:"tags,omitempty"`
	Agent   SpecialistAgent `json:"agent"`
}

type KnowledgeCategory string

const (
	KnowledgeCategoryClause    KnowledgeCategory = "clause"
	KnowledgeCategoryPrecedent KnowledgeCategory = "precedent"
)

func NormalizeKnowledgeCategory(value string) KnowledgeCategory {
	switch strings.TrimSpace(strings.ToLower(value)) {
	case string(KnowledgeCategoryClause), "clauses":
		return KnowledgeCategoryClause
	case string(KnowledgeCategoryPrecedent), "precedents":
		return KnowledgeCategoryPrecedent
	default:
		return KnowledgeCategory("")
	}
}

type KnowledgeListFilter struct {
	Category KnowledgeCategory `json:"category"`
	Agent    SpecialistAgent   `json:"agent"`
	Query    string            `json:"query"`
	Limit    int               `json:"limit"`
}

type KnowledgeCatalog struct {
	Clauses    []KnowledgeSnippet `json:"clauses"`
	Precedents []KnowledgeSnippet `json:"precedents"`
}

type KnowledgeSummary struct {
	ClauseCount    int       `json:"clause_count"`
	PrecedentCount int       `json:"precedent_count"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type RuleEvaluationResult struct {
	ValidationErrors []string   `json:"validation_errors"`
	RuleHits         []string   `json:"rule_hits"`
	RiskItems        []RiskItem `json:"risk_items"`
	PendingQuestions []string   `json:"pending_questions"`
	NeedsHumanReview bool       `json:"needs_human_review"`
}

type RiskItem struct {
	ID             string          `json:"id"`
	ClauseRef      string          `json:"clause_ref,omitempty"`
	RiskLevel      RiskLevel       `json:"risk_level"`
	Title          string          `json:"title"`
	Description    string          `json:"description"`
	Recommendation string          `json:"recommendation"`
	SourceAgent    SpecialistAgent `json:"source_agent"`
	EvidenceRefs   []string        `json:"evidence_refs,omitempty"`
	CreatedAt      time.Time       `json:"created_at"`
}

type SpecialistFinding struct {
	Agent             SpecialistAgent `json:"agent"`
	Kind              string          `json:"kind,omitempty"`
	Summary           string          `json:"summary"`
	RiskItems         []RiskItem      `json:"risk_items"`
	Degraded          bool            `json:"degraded,omitempty"`
	DegradationReason string          `json:"degradation_reason,omitempty"`
}

type ArbitrationResult struct {
	Summary          string     `json:"summary"`
	RiskItems        []RiskItem `json:"risk_items"`
	PendingQuestions []string   `json:"pending_questions,omitempty"`
	NeedsHumanReview bool       `json:"needs_human_review"`
}

type HumanReviewDecision struct {
	Action              string              `json:"action"`
	Reviewer            string              `json:"reviewer"`
	Notes               string              `json:"notes"`
	ArbitrationFeedback ArbitrationFeedback `json:"arbitration_feedback,omitempty"`
	DecidedAt           time.Time           `json:"decided_at"`
}

type AlertResult struct {
	Status  string    `json:"status"`
	Message string    `json:"message"`
	SentAt  time.Time `json:"sent_at"`
}

type ReviewCounts struct {
	High   int `json:"high"`
	Medium int `json:"medium"`
	Low    int `json:"low"`
}

type ReviewReport struct {
	TaskID              string              `json:"task_id"`
	Summary             string              `json:"summary"`
	ArbitrationSummary  string              `json:"arbitration_summary,omitempty"`
	ArbitrationReasons  []string            `json:"arbitration_reasons,omitempty"`
	ArbitrationFeedback ArbitrationFeedback `json:"arbitration_feedback,omitempty"`
	RecommendedNextStep string              `json:"recommended_next_step"`
	Counts              ReviewCounts        `json:"counts"`
	RiskItems           []RiskItem          `json:"risk_items"`
	PendingQuestions    []string            `json:"pending_questions,omitempty"`
	HumanReviewApplied  bool                `json:"human_review_applied"`
	ArbitrationApplied  bool                `json:"arbitration_applied,omitempty"`
	GeneratedAt         time.Time           `json:"generated_at"`
}

type ReportFormat string

const (
	ReportFormatJSON     ReportFormat = "json"
	ReportFormatMarkdown ReportFormat = "markdown"
)

func NormalizeReportFormat(value string) ReportFormat {
	switch strings.TrimSpace(strings.ToLower(value)) {
	case "", string(ReportFormatJSON):
		return ReportFormatJSON
	case string(ReportFormatMarkdown), "md":
		return ReportFormatMarkdown
	default:
		return ReportFormat("")
	}
}

type ReviewReportExport struct {
	TaskID      string       `json:"task_id"`
	Format      ReportFormat `json:"format"`
	FileName    string       `json:"file_name"`
	ContentType string       `json:"content_type"`
	Content     string       `json:"content"`
	GeneratedAt time.Time    `json:"generated_at"`
}

type ReviewCheckpoint struct {
	CheckpointID     string      `json:"checkpoint_id"`
	ScopeID          string      `json:"scope_id,omitempty"`
	TaskID           string      `json:"task_id"`
	CurrentStage     ReviewStage `json:"current_stage"`
	PendingQuestions []string    `json:"pending_questions"`
	InterruptIDs     []string    `json:"interrupt_ids,omitempty"`
	CreatedAt        time.Time   `json:"created_at"`
}

type ReviewListFilter struct {
	Status              TaskStatus          `json:"status"`
	ContractType        ContractType        `json:"contract_type"`
	ArbitrationApplied  *bool               `json:"arbitration_applied,omitempty"`
	ArbitrationFeedback ArbitrationFeedback `json:"arbitration_feedback,omitempty"`
	ContractID          string              `json:"contract_id,omitempty"`
	ProjectID           string              `json:"project_id,omitempty"`
	RootTaskID          string              `json:"root_task_id"`
	ScopeIDs            []string            `json:"scope_ids,omitempty"`
	Query               string              `json:"query"`
	Limit               int                 `json:"limit"`
}

type ReviewTaskSummary struct {
	TaskID              string              `json:"task_id"`
	RootTaskID          string              `json:"root_task_id"`
	ParentTaskID        string              `json:"parent_task_id,omitempty"`
	ContractID          string              `json:"contract_id"`
	ProjectID           string              `json:"project_id,omitempty"`
	ProjectName         string              `json:"project_name,omitempty"`
	ScopeID             string              `json:"scope_id,omitempty"`
	Revision            int                 `json:"revision"`
	Version             int64               `json:"version"`
	ContractName        string              `json:"contract_name"`
	ContractType        ContractType        `json:"contract_type"`
	Status              TaskStatus          `json:"status"`
	CurrentStage        ReviewStage         `json:"current_stage"`
	NeedsHumanReview    bool                `json:"needs_human_review"`
	HumanReviewApplied  bool                `json:"human_review_applied,omitempty"`
	ArbitrationApplied  bool                `json:"arbitration_applied,omitempty"`
	ArbitrationFeedback ArbitrationFeedback `json:"arbitration_feedback,omitempty"`
	HighRiskCount       int                 `json:"high_risk_count"`
	MediumRiskCount     int                 `json:"medium_risk_count"`
	LowRiskCount        int                 `json:"low_risk_count"`
	ReportSummary       string              `json:"report_summary,omitempty"`
	ArbitrationSummary  string              `json:"arbitration_summary,omitempty"`
	ArbitrationReasons  []string            `json:"arbitration_reasons,omitempty"`
	ContentExcerpt      string              `json:"content_excerpt,omitempty"`
	Runtime             ReviewRuntimeState  `json:"runtime"`
	CreatedAt           time.Time           `json:"created_at"`
	UpdatedAt           time.Time           `json:"updated_at"`
}

type ReviewRuntimeState struct {
	TaskID           string      `json:"task_id"`
	Status           TaskStatus  `json:"status"`
	CurrentStage     ReviewStage `json:"current_stage"`
	NeedsHumanReview bool        `json:"needs_human_review"`
	LastError        string      `json:"last_error,omitempty"`
	CheckpointID     string      `json:"checkpoint_id,omitempty"`
	ResumeAction     string      `json:"resume_action,omitempty"`
	UpdatedAt        int64       `json:"updated_at_unix"`
}

type ReviewStatusCounts struct {
	Total               int `json:"total"`
	Pending             int `json:"pending"`
	AwaitingHumanReview int `json:"awaiting_human_review"`
	Completed           int `json:"completed"`
	Failed              int `json:"failed"`
}

type ReviewContractTypeCounts struct {
	SoftwareDevelopment int `json:"software_development_agreement"`
	NDA                 int `json:"nda"`
	Unknown             int `json:"unknown"`
}

type ReviewAutomationCounts struct {
	MeasuredTotal            int     `json:"measured_total"`
	AutoCompleted            int     `json:"auto_completed"`
	EscalatedToHumanReview   int     `json:"escalated_to_human_review"`
	ArbitrationApplied       int     `json:"arbitration_applied"`
	ArbitrationCorrect       int     `json:"arbitration_correct"`
	ArbitrationInsufficient  int     `json:"arbitration_insufficient"`
	ArbitrationWrong         int     `json:"arbitration_wrong"`
	ArbitrationRate          float64 `json:"arbitration_rate"`
	ArbitratedEscalated      int     `json:"arbitrated_escalated_to_human_review"`
	ArbitratedEscalationRate float64 `json:"arbitrated_escalation_rate"`
	AutoCompletionRate       float64 `json:"auto_completion_rate"`
}

type ReviewAdminOverview struct {
	StatusCounts       ReviewStatusCounts       `json:"status_counts"`
	ContractTypeCounts ReviewContractTypeCounts `json:"contract_type_counts"`
	AutomationCounts   ReviewAutomationCounts   `json:"automation_counts"`
	RecentItems        []ReviewTaskSummary      `json:"recent_items"`
	HumanReviewQueue   []ReviewTaskSummary      `json:"human_review_queue"`
	GeneratedAt        time.Time                `json:"generated_at"`
}

type ProjectContractLink struct {
	ContractID      string       `json:"contract_id"`
	TaskID          string       `json:"task_id"`
	ContractName    string       `json:"contract_name"`
	ContractType    ContractType `json:"contract_type"`
	Status          TaskStatus   `json:"status"`
	CurrentStage    ReviewStage  `json:"current_stage"`
	HighRiskCount   int          `json:"high_risk_count"`
	MediumRiskCount int          `json:"medium_risk_count"`
	LowRiskCount    int          `json:"low_risk_count"`
	ReportSummary   string       `json:"report_summary,omitempty"`
	ContentExcerpt  string       `json:"content_excerpt,omitempty"`
	UpdatedAt       time.Time    `json:"updated_at"`
}

type ProjectContext struct {
	ProjectID   string                `json:"project_id"`
	ProjectName string                `json:"project_name,omitempty"`
	Contracts   []ProjectContractLink `json:"contracts,omitempty"`
	GeneratedAt time.Time             `json:"generated_at"`
}

type TaskEvent struct {
	Type      TaskEventType     `json:"type"`
	Stage     ReviewStage       `json:"stage"`
	Message   string            `json:"message"`
	Metadata  map[string]string `json:"metadata,omitempty"`
	CreatedAt time.Time         `json:"created_at"`
}

type ContractReviewTask struct {
	TaskID           string               `json:"task_id"`
	RootTaskID       string               `json:"root_task_id"`
	ParentTaskID     string               `json:"parent_task_id,omitempty"`
	ContractID       string               `json:"contract_id"`
	ProjectID        string               `json:"project_id,omitempty"`
	ProjectName      string               `json:"project_name,omitempty"`
	ScopeID          string               `json:"scope_id,omitempty"`
	CreatedBy        string               `json:"created_by,omitempty"`
	Revision         int                  `json:"revision"`
	Version          int64                `json:"version"`
	CheckpointID     string               `json:"checkpoint_id,omitempty"`
	ContractName     string               `json:"contract_name"`
	ContractType     ContractType         `json:"contract_type"`
	Status           TaskStatus           `json:"status"`
	CurrentStage     ReviewStage          `json:"current_stage"`
	OriginalText     string               `json:"original_text,omitempty"`
	Blocks           map[string]string    `json:"blocks,omitempty"`
	ValidationErrors []string             `json:"validation_errors,omitempty"`
	RuleHits         []string             `json:"rule_hits,omitempty"`
	Findings         []SpecialistFinding  `json:"findings,omitempty"`
	RiskItems        []RiskItem           `json:"risk_items,omitempty"`
	NeedsHumanReview bool                 `json:"needs_human_review"`
	PendingQuestions []string             `json:"pending_questions,omitempty"`
	Alert            *AlertResult         `json:"alert,omitempty"`
	HumanDecision    *HumanReviewDecision `json:"human_decision,omitempty"`
	Report           *ReviewReport        `json:"report,omitempty"`
	ProjectContext   *ProjectContext      `json:"project_context,omitempty"`
	Timeline         []TaskEvent          `json:"timeline,omitempty"`
	LastError        string               `json:"last_error,omitempty"`
	CreatedAt        time.Time            `json:"created_at"`
	UpdatedAt        time.Time            `json:"updated_at"`
}

func (t *ContractReviewTask) Summary() ReviewTaskSummary {
	summary := ReviewTaskSummary{
		TaskID:              t.TaskID,
		RootTaskID:          t.RootTaskID,
		ParentTaskID:        t.ParentTaskID,
		ContractID:          t.ContractID,
		ProjectID:           t.ProjectID,
		ProjectName:         t.ProjectName,
		ScopeID:             t.ScopeID,
		Revision:            t.Revision,
		Version:             t.Version,
		ContractName:        t.ContractName,
		ContractType:        t.ContractType,
		Status:              t.Status,
		CurrentStage:        t.CurrentStage,
		NeedsHumanReview:    t.NeedsHumanReview,
		HumanReviewApplied:  t.humanReviewApplied(),
		ArbitrationApplied:  t.arbitrationApplied(),
		ArbitrationFeedback: t.arbitrationFeedback(),
		Runtime:             ReviewRuntimeStateFromTask(t),
		CreatedAt:           t.CreatedAt,
		UpdatedAt:           t.UpdatedAt,
		ContentExcerpt:      taskContentExcerpt(t.OriginalText),
	}

	for _, item := range t.RiskItems {
		switch item.RiskLevel {
		case RiskLevelHigh:
			summary.HighRiskCount++
		case RiskLevelMedium:
			summary.MediumRiskCount++
		case RiskLevelLow:
			summary.LowRiskCount++
		}
	}

	if t.Report != nil {
		summary.ReportSummary = t.Report.Summary
		summary.ArbitrationSummary = t.Report.ArbitrationSummary
		summary.ArbitrationReasons = append([]string(nil), t.Report.ArbitrationReasons...)
	}

	return summary
}

func (t *ContractReviewTask) humanReviewApplied() bool {
	if t == nil {
		return false
	}
	if t.HumanDecision != nil {
		return true
	}
	return t.Report != nil && t.Report.HumanReviewApplied
}

func (t *ContractReviewTask) arbitrationApplied() bool {
	if t == nil {
		return false
	}
	if t.Report != nil && t.Report.ArbitrationApplied {
		return true
	}
	for _, finding := range t.Findings {
		if finding.Kind == "arbitration" {
			return true
		}
	}
	return false
}

func (t *ContractReviewTask) ArbitrationFeedback() ArbitrationFeedback {
	if t == nil {
		return ""
	}
	if t.HumanDecision != nil {
		return NormalizeArbitrationFeedback(string(t.HumanDecision.ArbitrationFeedback))
	}
	if t.Report != nil {
		return NormalizeArbitrationFeedback(string(t.Report.ArbitrationFeedback))
	}
	return ""
}

func (t *ContractReviewTask) arbitrationFeedback() ArbitrationFeedback {
	return t.ArbitrationFeedback()
}

func ReviewRuntimeStateFromTask(task *ContractReviewTask) ReviewRuntimeState {
	if task == nil {
		return ReviewRuntimeState{}
	}

	return ReviewRuntimeState{
		TaskID:           task.TaskID,
		Status:           task.Status,
		CurrentStage:     task.CurrentStage,
		NeedsHumanReview: task.NeedsHumanReview,
		LastError:        task.LastError,
		CheckpointID:     task.CheckpointID,
		ResumeAction:     reviewResumeAction(task.Status, task.CheckpointID),
		UpdatedAt:        task.UpdatedAt.Unix(),
	}
}

func reviewResumeAction(status TaskStatus, checkpointID string) string {
	if status == TaskStatusAwaitingHumanReview && strings.TrimSpace(checkpointID) != "" {
		return ResumeActionSubmitHumanReview
	}
	return ""
}

func (t *ContractReviewTask) AddEvent(eventType TaskEventType, stage ReviewStage, message string, metadata map[string]string) {
	event := TaskEvent{
		Type:      eventType,
		Stage:     stage,
		Message:   message,
		CreatedAt: time.Now(),
	}
	if len(metadata) > 0 {
		cloned := make(map[string]string, len(metadata))
		for key, value := range metadata {
			cloned[key] = value
		}
		event.Metadata = cloned
	}
	t.Timeline = append(t.Timeline, event)
}

type CreateReviewRequest struct {
	ContractName   string       `json:"contract_name"`
	ContractType   ContractType `json:"contract_type"`
	ProjectID      string       `json:"project_id,omitempty"`
	ProjectName    string       `json:"project_name,omitempty"`
	Content        string       `json:"content"`
	ScopeID        string       `json:"scope_id,omitempty"`
	CreatedBy      string       `json:"created_by,omitempty"`
	FileName       string       `json:"file_name,omitempty"`
	FileData       []byte       `json:"-"`
	IdempotencyKey string       `json:"idempotency_key,omitempty"`
}

type ResumeReviewRequest struct {
	Reviewer            string `json:"reviewer"`
	Action              string `json:"action"`
	Notes               string `json:"notes"`
	ArbitrationFeedback string `json:"arbitration_feedback,omitempty"`
	IdempotencyKey      string `json:"idempotency_key,omitempty"`
}

type ArbitrationFeedback string

const (
	ArbitrationFeedbackCorrect      ArbitrationFeedback = "correct"
	ArbitrationFeedbackInsufficient ArbitrationFeedback = "insufficient"
	ArbitrationFeedbackWrong        ArbitrationFeedback = "wrong"
)

func NormalizeArbitrationFeedback(value string) ArbitrationFeedback {
	switch strings.TrimSpace(strings.ToLower(value)) {
	case string(ArbitrationFeedbackCorrect):
		return ArbitrationFeedbackCorrect
	case string(ArbitrationFeedbackInsufficient):
		return ArbitrationFeedbackInsufficient
	case string(ArbitrationFeedbackWrong):
		return ArbitrationFeedbackWrong
	default:
		return ArbitrationFeedback("")
	}
}

func taskContentExcerpt(text string) string {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return ""
	}

	runes := []rune(trimmed)
	if len(runes) <= 220 {
		return trimmed
	}

	return string(runes[:220]) + "..."
}
