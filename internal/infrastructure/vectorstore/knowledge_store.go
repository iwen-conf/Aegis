package vectorstore

import (
	"context"
	"os"
	"strings"

	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/components/retriever"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/domain"
)

type KnowledgeStore struct {
	options retriever.Options
	index   VectorIndex
}

func NewKnowledgeStore(options retriever.Options, knowledgeFile string) (*KnowledgeStore, error) {
	return NewKnowledgeStoreWithConfig(Config{
		Options:       options,
		KnowledgeFile: knowledgeFile,
	})
}

func NewKnowledgeStoreWithConfig(cfg Config) (*KnowledgeStore, error) {
	cfg = normalizeConfig(cfg)

	provider, err := buildEmbeddingProvider(cfg)
	if err != nil {
		return nil, err
	}

	index, err := buildVectorIndex(cfg, provider)
	if err != nil {
		return nil, err
	}

	catalog, err := loadCatalog(cfg.KnowledgeFile)
	if err != nil {
		return nil, err
	}
	if err := index.ReplaceCatalog(context.Background(), catalog); err != nil {
		return nil, err
	}

	return &KnowledgeStore{
		options: cfg.Options,
		index:   index,
	}, nil
}

func (s *KnowledgeStore) RetrieveClauses(ctx context.Context, task *domain.ContractReviewTask, agent domain.SpecialistAgent) ([]domain.KnowledgeSnippet, error) {
	return s.index.Search(ctx, SearchRequest{
		Query:    task.OriginalText,
		Agent:    agent,
		Category: domain.KnowledgeCategoryClause,
		Limit:    retriever.NormalizeOptions(s.options).ResultLimit,
	})
}

func (s *KnowledgeStore) RetrievePrecedents(ctx context.Context, task *domain.ContractReviewTask, agent domain.SpecialistAgent) ([]domain.KnowledgeSnippet, error) {
	return s.index.Search(ctx, SearchRequest{
		Query:    task.OriginalText,
		Agent:    agent,
		Category: domain.KnowledgeCategoryPrecedent,
		Limit:    retriever.NormalizeOptions(s.options).ResultLimit,
	})
}

func (s *KnowledgeStore) ListKnowledge(ctx context.Context, filter domain.KnowledgeListFilter) ([]domain.KnowledgeSnippet, error) {
	return s.index.List(ctx, filter)
}

func (s *KnowledgeStore) UpsertKnowledge(ctx context.Context, category domain.KnowledgeCategory, snippet domain.KnowledgeSnippet) error {
	return s.index.Upsert(ctx, category, snippet)
}

func (s *KnowledgeStore) DeleteKnowledge(ctx context.Context, category domain.KnowledgeCategory, snippetID string) error {
	return s.index.Delete(ctx, category, snippetID)
}

func (s *KnowledgeStore) ReplaceKnowledge(ctx context.Context, catalog domain.KnowledgeCatalog) error {
	return s.index.ReplaceCatalog(ctx, catalog)
}

func (s *KnowledgeStore) SummarizeKnowledge(ctx context.Context) (domain.KnowledgeSummary, error) {
	return s.index.Summary(ctx)
}

func loadCatalog(path string) (domain.KnowledgeCatalog, error) {
	if strings.TrimSpace(path) != "" {
		if _, statErr := os.Stat(path); statErr == nil {
			return retriever.LoadCatalogFromFile(path)
		} else if !os.IsNotExist(statErr) {
			return domain.KnowledgeCatalog{}, statErr
		}
	}
	return retriever.DefaultCatalog(), nil
}
