package retriever

import (
	"context"
	"encoding/json"
	"os"
	"sync"

	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/domain"
)

func NewLibraryFromFile(path string) (*Library, error) {
	catalog, err := LoadCatalogFromFile(path)
	if err != nil {
		return nil, err
	}

	return NewLibraryFromCatalog(catalog), nil
}

type FileStore struct {
	path    string
	library *Library
	mu      sync.Mutex
}

func NewFileStore(path string) (*FileStore, error) {
	return NewFileStoreWithOptions(path, Options{})
}

func NewFileStoreWithOptions(path string, options Options) (*FileStore, error) {
	library, err := NewLibraryFromFile(path)
	if err != nil {
		return nil, err
	}
	library.options = NormalizeOptions(options)

	return &FileStore{
		path:    path,
		library: library,
	}, nil
}

func LoadCatalogFromFile(path string) (domain.KnowledgeCatalog, error) {
	blob, err := os.ReadFile(path)
	if err != nil {
		return domain.KnowledgeCatalog{}, err
	}

	var catalog domain.KnowledgeCatalog
	if err := json.Unmarshal(blob, &catalog); err != nil {
		return domain.KnowledgeCatalog{}, err
	}

	return catalog, nil
}

func (s *FileStore) RetrieveClauses(ctx context.Context, task *domain.ContractReviewTask, agent domain.SpecialistAgent) ([]domain.KnowledgeSnippet, error) {
	return s.library.RetrieveClauses(ctx, task, agent)
}

func (s *FileStore) RetrievePrecedents(ctx context.Context, task *domain.ContractReviewTask, agent domain.SpecialistAgent) ([]domain.KnowledgeSnippet, error) {
	return s.library.RetrievePrecedents(ctx, task, agent)
}

func (s *FileStore) ListKnowledge(ctx context.Context, filter domain.KnowledgeListFilter) ([]domain.KnowledgeSnippet, error) {
	return s.library.ListKnowledge(ctx, filter)
}

func (s *FileStore) UpsertKnowledge(ctx context.Context, category domain.KnowledgeCategory, snippet domain.KnowledgeSnippet) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := s.library.UpsertKnowledge(ctx, category, snippet); err != nil {
		return err
	}
	return s.persist()
}

func (s *FileStore) DeleteKnowledge(ctx context.Context, category domain.KnowledgeCategory, snippetID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := s.library.DeleteKnowledge(ctx, category, snippetID); err != nil {
		return err
	}
	return s.persist()
}

func (s *FileStore) ReplaceKnowledge(ctx context.Context, catalog domain.KnowledgeCatalog) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := s.library.ReplaceKnowledge(ctx, catalog); err != nil {
		return err
	}
	return s.persist()
}

func (s *FileStore) SummarizeKnowledge(ctx context.Context) (domain.KnowledgeSummary, error) {
	return s.library.SummarizeKnowledge(ctx)
}

func (s *FileStore) persist() error {
	catalog := s.library.ExportCatalog()
	blob, err := json.MarshalIndent(catalog, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.path, blob, 0o644)
}
