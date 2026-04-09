package ports

import (
	"context"

	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/domain"
)

type DocumentParser interface {
	Parse(ctx context.Context, fileData []byte, contractName string, requestedType domain.ContractType) (domain.ParseResult, error)
}

type RuleEvaluator interface {
	Evaluate(ctx context.Context, task *domain.ContractReviewTask) (domain.RuleEvaluationResult, error)
}

type SpecialistReviewer interface {
	Review(ctx context.Context, task *domain.ContractReviewTask, agent domain.SpecialistAgent) (domain.SpecialistFinding, error)
}

type FindingArbiter interface {
	Arbitrate(ctx context.Context, task *domain.ContractReviewTask, findings []domain.SpecialistFinding) (domain.ArbitrationResult, error)
}

type ClauseRetriever interface {
	RetrieveClauses(ctx context.Context, task *domain.ContractReviewTask, agent domain.SpecialistAgent) ([]domain.KnowledgeSnippet, error)
}

type PrecedentRetriever interface {
	RetrievePrecedents(ctx context.Context, task *domain.ContractReviewTask, agent domain.SpecialistAgent) ([]domain.KnowledgeSnippet, error)
}

type AlertDispatcher interface {
	SendHumanReviewAlert(ctx context.Context, task *domain.ContractReviewTask) (*domain.AlertResult, error)
}

type Reporter interface {
	Build(ctx context.Context, task *domain.ContractReviewTask) (*domain.ReviewReport, error)
}

type ReportRenderer interface {
	RenderMarkdown(ctx context.Context, task *domain.ContractReviewTask) (string, error)
}

type KnowledgeStore interface {
	ClauseRetriever
	PrecedentRetriever
	ListKnowledge(ctx context.Context, filter domain.KnowledgeListFilter) ([]domain.KnowledgeSnippet, error)
	UpsertKnowledge(ctx context.Context, category domain.KnowledgeCategory, snippet domain.KnowledgeSnippet) error
	DeleteKnowledge(ctx context.Context, category domain.KnowledgeCategory, snippetID string) error
	ReplaceKnowledge(ctx context.Context, catalog domain.KnowledgeCatalog) error
	SummarizeKnowledge(ctx context.Context) (domain.KnowledgeSummary, error)
}

type TaskStore interface {
	Save(ctx context.Context, task *domain.ContractReviewTask) error
	Get(ctx context.Context, taskID string) (*domain.ContractReviewTask, error)
	List(ctx context.Context, filter domain.ReviewListFilter) ([]domain.ReviewTaskSummary, error)
}

type CheckpointStore interface {
	Save(ctx context.Context, checkpoint *domain.ReviewCheckpoint) error
	Get(ctx context.Context, checkpointID, scopeID string) (*domain.ReviewCheckpoint, error)
	GetGraph(ctx context.Context, checkpointID string) ([]byte, bool, error)
	SetGraph(ctx context.Context, checkpointID string, checkpoint []byte) error
	Delete(ctx context.Context, checkpointID string) error
}

type IdempotencyStore interface {
	Get(ctx context.Context, scope, key string) (string, bool, error)
	Save(ctx context.Context, scope, key, value string) error
}
