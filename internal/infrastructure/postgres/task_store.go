package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/domain"
)

const createReviewTasksTable = `
CREATE TABLE IF NOT EXISTS review_tasks (
    task_id TEXT PRIMARY KEY,
    version BIGINT NOT NULL DEFAULT 1,
    status TEXT NOT NULL,
    current_stage TEXT NOT NULL,
    contract_type TEXT NOT NULL,
    needs_human_review BOOLEAN NOT NULL,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL,
    payload JSONB NOT NULL
);`

type TaskStore struct {
	pool pgxPool
}

func NewTaskStore(ctx context.Context, dsn string, autoMigrate bool) (*TaskStore, error) {
	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, err
	}

	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, err
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}

	store := &TaskStore{pool: pool}
	if autoMigrate {
		if err := store.ensureSchema(ctx); err != nil {
			pool.Close()
			return nil, err
		}
	}

	return store, nil
}

func (s *TaskStore) Save(ctx context.Context, task *domain.ContractReviewTask) error {
	payload, err := marshalTask(task)
	if err != nil {
		return err
	}

	if task.Version == 0 {
		task.Version = 1
		payload, err = marshalTask(task)
		if err != nil {
			return err
		}
		commandTag, err := s.pool.Exec(ctx, `
INSERT INTO review_tasks (
    task_id, version, status, current_stage, contract_type, needs_human_review, created_at, updated_at, payload
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
ON CONFLICT DO NOTHING
`,
			task.TaskID,
			task.Version,
			task.Status,
			task.CurrentStage,
			task.ContractType,
			task.NeedsHumanReview,
			task.CreatedAt,
			task.UpdatedAt,
			payload,
		)
		if err != nil {
			return err
		}
		if commandTag.RowsAffected() == 0 {
			return domain.ErrTaskVersionConflict
		}
		return nil
	}

	nextVersion := task.Version + 1
	task.Version = nextVersion
	payload, err = marshalTask(task)
	if err != nil {
		return err
	}

	commandTag, err := s.pool.Exec(ctx, `
UPDATE review_tasks
SET version = $2,
    status = $3,
    current_stage = $4,
    contract_type = $5,
    needs_human_review = $6,
    updated_at = $7,
    payload = $8
WHERE task_id = $1 AND version = $9
`,
		task.TaskID,
		nextVersion,
		task.Status,
		task.CurrentStage,
		task.ContractType,
		task.NeedsHumanReview,
		task.UpdatedAt,
		payload,
		nextVersion-1,
	)
	if err != nil {
		return err
	}
	if commandTag.RowsAffected() == 0 {
		var exists bool
		if err := s.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM review_tasks WHERE task_id = $1)`, task.TaskID).Scan(&exists); err != nil {
			return err
		}
		if !exists {
			return domain.ErrReviewTaskNotFound
		}
		task.Version--
		return domain.ErrTaskVersionConflict
	}
	return nil
}

func (s *TaskStore) Get(ctx context.Context, taskID string) (*domain.ContractReviewTask, error) {
	var payload []byte
	err := s.pool.QueryRow(ctx, `SELECT payload FROM review_tasks WHERE task_id = $1`, taskID).Scan(&payload)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrReviewTaskNotFound
		}
		return nil, err
	}

	return unmarshalTask(payload)
}

func (s *TaskStore) List(ctx context.Context, filter domain.ReviewListFilter) ([]domain.ReviewTaskSummary, error) {
	query := `
SELECT payload
FROM review_tasks
WHERE 1 = 1`

	args := make([]any, 0, 3)
	index := 1

	if filter.Status != "" {
		query += fmt.Sprintf(" AND status = $%d", index)
		args = append(args, filter.Status)
		index++
	}
	if filter.ContractType != "" && filter.ContractType != domain.ContractTypeUnknown {
		query += fmt.Sprintf(" AND contract_type = $%d", index)
		args = append(args, filter.ContractType)
		index++
	}
	if filter.ArbitrationApplied != nil {
		query += fmt.Sprintf(" AND COALESCE((payload->'report'->>'arbitration_applied')::boolean, false) = $%d", index)
		args = append(args, *filter.ArbitrationApplied)
		index++
	}
	if filter.ArbitrationFeedback != "" {
		query += fmt.Sprintf(" AND COALESCE(payload->'human_decision'->>'arbitration_feedback', payload->'report'->>'arbitration_feedback', '') = $%d", index)
		args = append(args, filter.ArbitrationFeedback)
		index++
	}
	if filter.ContractID != "" {
		query += fmt.Sprintf(" AND COALESCE(NULLIF(payload->>'contract_id', ''), task_id) = $%d", index)
		args = append(args, filter.ContractID)
		index++
	}
	if filter.ProjectID != "" {
		query += fmt.Sprintf(" AND payload->>'project_id' = $%d", index)
		args = append(args, filter.ProjectID)
		index++
	}
	if filter.RootTaskID != "" {
		query += fmt.Sprintf(" AND payload->>'root_task_id' = $%d", index)
		args = append(args, filter.RootTaskID)
		index++
	}
	if len(filter.ScopeIDs) > 0 {
		query += fmt.Sprintf(" AND payload->>'scope_id' = ANY($%d)", index)
		args = append(args, filter.ScopeIDs)
		index++
	}
	if filter.Query != "" {
		query += fmt.Sprintf(" AND (payload->>'contract_name' ILIKE $%d OR task_id ILIKE $%d OR payload->>'contract_id' ILIKE $%d OR payload->>'project_id' ILIKE $%d OR payload->>'project_name' ILIKE $%d OR payload->'report'->>'summary' ILIKE $%d)", index, index, index, index, index, index)
		args = append(args, "%"+filter.Query+"%")
		index++
	}

	query += " ORDER BY updated_at DESC"
	if filter.Limit > 0 {
		query += fmt.Sprintf(" LIMIT $%d", index)
		args = append(args, filter.Limit)
	}

	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	summaries := make([]domain.ReviewTaskSummary, 0)
	for rows.Next() {
		var payload []byte
		if err := rows.Scan(&payload); err != nil {
			return nil, err
		}
		task, err := unmarshalTask(payload)
		if err != nil {
			return nil, err
		}
		summaries = append(summaries, task.Summary())
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return summaries, nil
}

func (s *TaskStore) Close() {
	s.pool.Close()
}

func (s *TaskStore) ensureSchema(ctx context.Context) error {
	if _, err := s.pool.Exec(ctx, createReviewTasksTable); err != nil {
		return err
	}
	_, err := s.pool.Exec(ctx, `ALTER TABLE review_tasks ADD COLUMN IF NOT EXISTS version BIGINT NOT NULL DEFAULT 1`)
	return err
}

func marshalTask(task *domain.ContractReviewTask) ([]byte, error) {
	return json.Marshal(task)
}

func unmarshalTask(payload []byte) (*domain.ContractReviewTask, error) {
	var task domain.ContractReviewTask
	if err := json.Unmarshal(payload, &task); err != nil {
		return nil, err
	}
	return &task, nil
}
