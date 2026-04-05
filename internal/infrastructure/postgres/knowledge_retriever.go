package postgres

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/components/retriever"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/domain"
)

const createKnowledgeSnippetsTable = `
CREATE TABLE IF NOT EXISTS knowledge_snippets (
    snippet_id TEXT PRIMARY KEY,
    category TEXT NOT NULL,
    agent TEXT NOT NULL,
    payload JSONB NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);`

type KnowledgeRetriever struct {
	pool    pgxPool
	options retriever.Options
}

func NewKnowledgeRetriever(ctx context.Context, dsn string, autoMigrate bool, knowledgeFile string) (*KnowledgeRetriever, error) {
	return NewKnowledgeRetrieverWithOptions(ctx, dsn, autoMigrate, knowledgeFile, retriever.Options{})
}

func NewKnowledgeRetrieverWithOptions(ctx context.Context, dsn string, autoMigrate bool, knowledgeFile string, options retriever.Options) (*KnowledgeRetriever, error) {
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

	store := &KnowledgeRetriever{
		pool:    pool,
		options: retriever.NormalizeOptions(options),
	}
	if autoMigrate {
		if err := store.ensureSchema(ctx); err != nil {
			pool.Close()
			return nil, err
		}
		if err := store.seedCatalog(ctx, knowledgeFile); err != nil {
			pool.Close()
			return nil, err
		}
	}

	return store, nil
}

func (s *KnowledgeRetriever) RetrieveClauses(ctx context.Context, task *domain.ContractReviewTask, agent domain.SpecialistAgent) ([]domain.KnowledgeSnippet, error) {
	return s.query(ctx, "clause", agent, task.OriginalText)
}

func (s *KnowledgeRetriever) RetrievePrecedents(ctx context.Context, task *domain.ContractReviewTask, agent domain.SpecialistAgent) ([]domain.KnowledgeSnippet, error) {
	return s.query(ctx, "precedent", agent, task.OriginalText)
}

func (s *KnowledgeRetriever) Close() {
	s.pool.Close()
}

func (s *KnowledgeRetriever) ensureSchema(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, createKnowledgeSnippetsTable)
	return err
}

func (s *KnowledgeRetriever) seedCatalog(ctx context.Context, knowledgeFile string) error {
	var (
		catalog domain.KnowledgeCatalog
		err     error
	)

	if knowledgeFile != "" {
		catalog, err = retriever.LoadCatalogFromFile(knowledgeFile)
		if err != nil {
			return err
		}
	} else {
		catalog = retriever.DefaultCatalog()
	}

	for _, snippet := range append(catalog.Clauses, catalog.Precedents...) {
		category := "precedent"
		if snippet.Source == "标准条款库" {
			category = "clause"
		}
		payload, err := json.Marshal(snippet)
		if err != nil {
			return err
		}
		_, err = s.pool.Exec(ctx, `
INSERT INTO knowledge_snippets (snippet_id, category, agent, payload)
VALUES ($1, $2, $3, $4)
ON CONFLICT (snippet_id) DO UPDATE SET
    category = EXCLUDED.category,
    agent = EXCLUDED.agent,
    payload = EXCLUDED.payload,
    updated_at = NOW()
`, snippet.ID, category, snippet.Agent, payload)
		if err != nil {
			return err
		}
	}

	return nil
}

func (s *KnowledgeRetriever) ListKnowledge(ctx context.Context, filter domain.KnowledgeListFilter) ([]domain.KnowledgeSnippet, error) {
	query := `
SELECT payload
FROM knowledge_snippets
WHERE 1 = 1`
	args := make([]any, 0, 4)
	index := 1

	if filter.Category != "" {
		query += " AND category = $" + itoa(index)
		args = append(args, string(filter.Category))
		index++
	}
	if filter.Agent != "" {
		query += " AND agent = $" + itoa(index)
		args = append(args, string(filter.Agent))
		index++
	}
	if filter.Query != "" {
		query += " AND (payload->>'title' ILIKE $" + itoa(index) + " OR payload->>'summary' ILIKE $" + itoa(index) + " OR payload->>'content' ILIKE $" + itoa(index) + " OR snippet_id ILIKE $" + itoa(index) + ")"
		args = append(args, "%"+filter.Query+"%")
		index++
	}

	query += " ORDER BY updated_at DESC"
	if filter.Limit > 0 {
		query += " LIMIT $" + itoa(index)
		args = append(args, filter.Limit)
	}

	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]domain.KnowledgeSnippet, 0)
	for rows.Next() {
		var payload []byte
		if err := rows.Scan(&payload); err != nil {
			return nil, err
		}
		var snippet domain.KnowledgeSnippet
		if err := json.Unmarshal(payload, &snippet); err != nil {
			return nil, err
		}
		items = append(items, snippet)
	}
	return items, rows.Err()
}

func (s *KnowledgeRetriever) UpsertKnowledge(ctx context.Context, category domain.KnowledgeCategory, snippet domain.KnowledgeSnippet) error {
	payload, err := json.Marshal(snippet)
	if err != nil {
		return err
	}
	_, err = s.pool.Exec(ctx, `
INSERT INTO knowledge_snippets (snippet_id, category, agent, payload)
VALUES ($1, $2, $3, $4)
ON CONFLICT (snippet_id) DO UPDATE SET
    category = EXCLUDED.category,
    agent = EXCLUDED.agent,
    payload = EXCLUDED.payload,
    updated_at = NOW()
`, snippet.ID, string(category), snippet.Agent, payload)
	return err
}

func (s *KnowledgeRetriever) DeleteKnowledge(ctx context.Context, category domain.KnowledgeCategory, snippetID string) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM knowledge_snippets WHERE snippet_id = $1 AND category = $2`, snippetID, string(category))
	return err
}

func (s *KnowledgeRetriever) ReplaceKnowledge(ctx context.Context, catalog domain.KnowledgeCatalog) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, `DELETE FROM knowledge_snippets`); err != nil {
		return err
	}

	for _, snippet := range catalog.Clauses {
		payload, err := json.Marshal(snippet)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO knowledge_snippets (snippet_id, category, agent, payload) VALUES ($1, $2, $3, $4)`, snippet.ID, string(domain.KnowledgeCategoryClause), snippet.Agent, payload); err != nil {
			return err
		}
	}
	for _, snippet := range catalog.Precedents {
		payload, err := json.Marshal(snippet)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO knowledge_snippets (snippet_id, category, agent, payload) VALUES ($1, $2, $3, $4)`, snippet.ID, string(domain.KnowledgeCategoryPrecedent), snippet.Agent, payload); err != nil {
			return err
		}
	}

	return tx.Commit(ctx)
}

func (s *KnowledgeRetriever) SummarizeKnowledge(ctx context.Context) (domain.KnowledgeSummary, error) {
	rows, err := s.pool.Query(ctx, `SELECT category, COUNT(*) FROM knowledge_snippets GROUP BY category`)
	if err != nil {
		return domain.KnowledgeSummary{}, err
	}
	defer rows.Close()

	summary := domain.KnowledgeSummary{}
	for rows.Next() {
		var category string
		var count int
		if err := rows.Scan(&category, &count); err != nil {
			return domain.KnowledgeSummary{}, err
		}
		switch category {
		case string(domain.KnowledgeCategoryClause):
			summary.ClauseCount = count
		case string(domain.KnowledgeCategoryPrecedent):
			summary.PrecedentCount = count
		}
	}
	summary.UpdatedAt = time.Now()
	return summary, rows.Err()
}

func (s *KnowledgeRetriever) query(ctx context.Context, category string, agent domain.SpecialistAgent, text string) ([]domain.KnowledgeSnippet, error) {
	options := retriever.NormalizeOptions(s.options)
	query, args := buildKnowledgeCandidateQuery(category, agent, retriever.KnowledgeTerms(text, agent), options.CandidateLimit)
	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]domain.KnowledgeSnippet, 0)
	for rows.Next() {
		var payload []byte
		if err := rows.Scan(&payload); err != nil {
			return nil, err
		}
		var snippet domain.KnowledgeSnippet
		if err := json.Unmarshal(payload, &snippet); err != nil {
			return nil, err
		}
		items = append(items, snippet)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return retriever.SelectRelevantSnippets(text, agent, items, options.ResultLimit), nil
}

func itoa(v int) string {
	return fmt.Sprintf("%d", v)
}

func buildKnowledgeCandidateQuery(category string, agent domain.SpecialistAgent, terms []string, limit int) (string, []any) {
	query := `
SELECT payload
FROM knowledge_snippets
WHERE category = $1
  AND agent = $2`

	args := []any{category, agent}
	uniqueTerms := uniqueKnowledgeTerms(terms)
	if len(uniqueTerms) > 0 {
		query += "\n  AND ("
		for index, term := range uniqueTerms {
			if index > 0 {
				query += " OR "
			}
			argIndex := len(args) + 1
			query += fmt.Sprintf("payload->>'title' ILIKE $%d OR payload->>'summary' ILIKE $%d OR payload->>'content' ILIKE $%d", argIndex, argIndex, argIndex)
			args = append(args, "%"+term+"%")
		}
		query += ")"
	}

	args = append(args, limit)
	query += fmt.Sprintf("\nORDER BY updated_at DESC\nLIMIT $%d\n", len(args))
	return query, args
}

func uniqueKnowledgeTerms(terms []string) []string {
	seen := make(map[string]struct{}, len(terms))
	result := make([]string, 0, min(6, len(terms)))
	for _, term := range terms {
		trimmed := strings.TrimSpace(strings.ToLower(term))
		if trimmed == "" {
			continue
		}
		if _, ok := seen[trimmed]; ok {
			continue
		}
		seen[trimmed] = struct{}{}
		result = append(result, trimmed)
		if len(result) == 6 {
			break
		}
	}
	return result
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
