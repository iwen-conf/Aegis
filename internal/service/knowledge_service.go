package service

import (
	"context"
	"errors"
	"strings"

	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/domain"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/ports"
)

type KnowledgeService struct {
	store ports.KnowledgeStore
}

func NewKnowledgeService(store ports.KnowledgeStore) *KnowledgeService {
	return &KnowledgeService{store: store}
}

func (s *KnowledgeService) ListKnowledge(ctx context.Context, filter domain.KnowledgeListFilter) ([]domain.KnowledgeSnippet, error) {
	if filter.Limit <= 0 {
		filter.Limit = 20
	}
	if filter.Limit > 200 {
		filter.Limit = 200
	}
	filter.Query = strings.TrimSpace(filter.Query)
	return s.store.ListKnowledge(ctx, filter)
}

func (s *KnowledgeService) UpsertKnowledge(ctx context.Context, category domain.KnowledgeCategory, snippet domain.KnowledgeSnippet) error {
	if category == "" {
		return errors.New("知识片段分类不能为空")
	}
	if strings.TrimSpace(snippet.ID) == "" {
		return errors.New("知识片段编号不能为空")
	}
	if strings.TrimSpace(snippet.Title) == "" {
		return errors.New("知识片段标题不能为空")
	}
	if strings.TrimSpace(snippet.Source) == "" {
		return errors.New("知识片段来源不能为空")
	}
	return s.store.UpsertKnowledge(ctx, category, snippet)
}

func (s *KnowledgeService) DeleteKnowledge(ctx context.Context, category domain.KnowledgeCategory, snippetID string) error {
	if category == "" {
		return errors.New("知识片段分类不能为空")
	}
	if strings.TrimSpace(snippetID) == "" {
		return errors.New("知识片段编号不能为空")
	}
	return s.store.DeleteKnowledge(ctx, category, snippetID)
}

func (s *KnowledgeService) ImportKnowledge(ctx context.Context, catalog domain.KnowledgeCatalog) (domain.KnowledgeSummary, error) {
	if err := s.store.ReplaceKnowledge(ctx, catalog); err != nil {
		return domain.KnowledgeSummary{}, err
	}
	return s.store.SummarizeKnowledge(ctx)
}

func (s *KnowledgeService) GetKnowledgeSummary(ctx context.Context) (domain.KnowledgeSummary, error) {
	return s.store.SummarizeKnowledge(ctx)
}
