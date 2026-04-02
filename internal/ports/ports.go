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

type AlertDispatcher interface {
	SendHumanReviewAlert(ctx context.Context, task *domain.ContractReviewTask) (*domain.AlertResult, error)
}

type Reporter interface {
	Build(ctx context.Context, task *domain.ContractReviewTask) (*domain.ReviewReport, error)
}

type TaskStore interface {
	Save(ctx context.Context, task *domain.ContractReviewTask) error
	Get(ctx context.Context, taskID string) (*domain.ContractReviewTask, error)
}

type CheckpointStore interface {
	Save(ctx context.Context, checkpoint *domain.ReviewCheckpoint) error
	Get(ctx context.Context, checkpointID string) (*domain.ReviewCheckpoint, error)
	Delete(ctx context.Context, checkpointID string) error
}
