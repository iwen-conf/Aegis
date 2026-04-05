package vectorstore

import (
	"context"

	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/domain"
)

type SearchRequest struct {
	Query    string
	Agent    domain.SpecialistAgent
	Category domain.KnowledgeCategory
	Limit    int
}

type VectorIndex interface {
	ReplaceCatalog(ctx context.Context, catalog domain.KnowledgeCatalog) error
	Upsert(ctx context.Context, category domain.KnowledgeCategory, snippet domain.KnowledgeSnippet) error
	Delete(ctx context.Context, category domain.KnowledgeCategory, snippetID string) error
	Search(ctx context.Context, request SearchRequest) ([]domain.KnowledgeSnippet, error)
	List(ctx context.Context, filter domain.KnowledgeListFilter) ([]domain.KnowledgeSnippet, error)
	Summary(ctx context.Context) (domain.KnowledgeSummary, error)
}

type indexConnectionTester interface {
	TestConnection(ctx context.Context) (string, error)
}
