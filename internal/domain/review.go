package domain

import (
	"errors"
	"strings"
	"time"
)

var (
	ErrReviewTaskNotFound  = errors.New("review task not found")
	ErrCheckpointNotFound  = errors.New("checkpoint not found")
	ErrHumanReviewNotReady = errors.New("review task is not waiting for human review")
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
	Agent     SpecialistAgent `json:"agent"`
	Summary   string          `json:"summary"`
	RiskItems []RiskItem      `json:"risk_items"`
}

type HumanReviewDecision struct {
	Action    string    `json:"action"`
	Reviewer  string    `json:"reviewer"`
	Notes     string    `json:"notes"`
	DecidedAt time.Time `json:"decided_at"`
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
	TaskID              string       `json:"task_id"`
	Summary             string       `json:"summary"`
	RecommendedNextStep string       `json:"recommended_next_step"`
	Counts              ReviewCounts `json:"counts"`
	RiskItems           []RiskItem   `json:"risk_items"`
	HumanReviewApplied  bool         `json:"human_review_applied"`
	GeneratedAt         time.Time    `json:"generated_at"`
}

type ReviewCheckpoint struct {
	CheckpointID     string      `json:"checkpoint_id"`
	TaskID           string      `json:"task_id"`
	CurrentStage     ReviewStage `json:"current_stage"`
	PendingQuestions []string    `json:"pending_questions"`
	CreatedAt        time.Time   `json:"created_at"`
}

type ContractReviewTask struct {
	TaskID           string               `json:"task_id"`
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
	LastError        string               `json:"last_error,omitempty"`
	CreatedAt        time.Time            `json:"created_at"`
	UpdatedAt        time.Time            `json:"updated_at"`
}

type CreateReviewRequest struct {
	ContractName string       `json:"contract_name"`
	ContractType ContractType `json:"contract_type"`
	Content      string       `json:"content"`
}

type ResumeReviewRequest struct {
	Reviewer string `json:"reviewer"`
	Action   string `json:"action"`
	Notes    string `json:"notes"`
}
