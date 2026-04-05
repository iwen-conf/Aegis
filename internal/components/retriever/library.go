package retriever

import (
	"context"
	"strings"
	"sync"
	"time"

	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/domain"
)

type Library struct {
	mu         sync.RWMutex
	clauses    []domain.KnowledgeSnippet
	precedents []domain.KnowledgeSnippet
	updatedAt  time.Time
	options    Options
}

func NewLibrary() *Library {
	catalog := DefaultCatalog()
	return NewLibraryFromCatalogWithOptions(catalog, Options{})
}

func NewLibraryFromCatalog(catalog domain.KnowledgeCatalog) *Library {
	return NewLibraryFromCatalogWithOptions(catalog, Options{})
}

func NewLibraryWithOptions(options Options) *Library {
	catalog := DefaultCatalog()
	return NewLibraryFromCatalogWithOptions(catalog, options)
}

func NewLibraryFromCatalogWithOptions(catalog domain.KnowledgeCatalog, options Options) *Library {
	return &Library{
		clauses:    append([]domain.KnowledgeSnippet(nil), catalog.Clauses...),
		precedents: append([]domain.KnowledgeSnippet(nil), catalog.Precedents...),
		updatedAt:  time.Now(),
		options:    NormalizeOptions(options),
	}
}

func (l *Library) RetrieveClauses(_ context.Context, task *domain.ContractReviewTask, agent domain.SpecialistAgent) ([]domain.KnowledgeSnippet, error) {
	l.mu.RLock()
	defer l.mu.RUnlock()
	return SelectRelevantSnippets(task.OriginalText, agent, l.clauses, l.options.ResultLimit), nil
}

func (l *Library) RetrievePrecedents(_ context.Context, task *domain.ContractReviewTask, agent domain.SpecialistAgent) ([]domain.KnowledgeSnippet, error) {
	l.mu.RLock()
	defer l.mu.RUnlock()
	return SelectRelevantSnippets(task.OriginalText, agent, l.precedents, l.options.ResultLimit), nil
}

func (l *Library) ListKnowledge(_ context.Context, filter domain.KnowledgeListFilter) ([]domain.KnowledgeSnippet, error) {
	l.mu.RLock()
	defer l.mu.RUnlock()

	candidates := make([]domain.KnowledgeSnippet, 0, len(l.clauses)+len(l.precedents))
	switch filter.Category {
	case domain.KnowledgeCategoryClause:
		candidates = append(candidates, l.clauses...)
	case domain.KnowledgeCategoryPrecedent:
		candidates = append(candidates, l.precedents...)
	default:
		candidates = append(candidates, l.clauses...)
		candidates = append(candidates, l.precedents...)
	}

	query := strings.ToLower(strings.TrimSpace(filter.Query))
	result := make([]domain.KnowledgeSnippet, 0, len(candidates))
	for _, item := range candidates {
		if filter.Agent != "" && item.Agent != filter.Agent {
			continue
		}
		if query != "" && !matchesKnowledgeQuery(item, query) {
			continue
		}
		result = append(result, item)
	}
	if filter.Limit > 0 && len(result) > filter.Limit {
		result = result[:filter.Limit]
	}
	return result, nil
}

func (l *Library) UpsertKnowledge(_ context.Context, category domain.KnowledgeCategory, snippet domain.KnowledgeSnippet) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	target := l.selectBucket(category)
	replaceOrAppend(target, snippet)
	l.updatedAt = time.Now()
	return nil
}

func (l *Library) DeleteKnowledge(_ context.Context, category domain.KnowledgeCategory, snippetID string) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	target := l.selectBucket(category)
	filtered := (*target)[:0]
	for _, item := range *target {
		if item.ID == snippetID {
			continue
		}
		filtered = append(filtered, item)
	}
	*target = filtered
	l.updatedAt = time.Now()
	return nil
}

func (l *Library) ReplaceKnowledge(_ context.Context, catalog domain.KnowledgeCatalog) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	l.clauses = append([]domain.KnowledgeSnippet(nil), catalog.Clauses...)
	l.precedents = append([]domain.KnowledgeSnippet(nil), catalog.Precedents...)
	l.updatedAt = time.Now()
	return nil
}

func (l *Library) SummarizeKnowledge(_ context.Context) (domain.KnowledgeSummary, error) {
	l.mu.RLock()
	defer l.mu.RUnlock()

	return domain.KnowledgeSummary{
		ClauseCount:    len(l.clauses),
		PrecedentCount: len(l.precedents),
		UpdatedAt:      l.updatedAt,
	}, nil
}

func (l *Library) ExportCatalog() domain.KnowledgeCatalog {
	l.mu.RLock()
	defer l.mu.RUnlock()

	return domain.KnowledgeCatalog{
		Clauses:    append([]domain.KnowledgeSnippet(nil), l.clauses...),
		Precedents: append([]domain.KnowledgeSnippet(nil), l.precedents...),
	}
}

func filterSnippets(task *domain.ContractReviewTask, agent domain.SpecialistAgent, source []domain.KnowledgeSnippet) []domain.KnowledgeSnippet {
	matched := make([]domain.KnowledgeSnippet, 0, 2)
	for _, snippet := range source {
		if snippet.Agent != agent {
			continue
		}
		if matchesSnippet(task.OriginalText, snippet.Tags) {
			matched = append(matched, snippet)
		}
	}
	if len(matched) == 0 {
		for _, snippet := range source {
			if snippet.Agent == agent {
				matched = append(matched, snippet)
			}
		}
	}
	return matched
}

func matchesSnippet(text string, tags []string) bool {
	lowered := strings.ToLower(text)
	for _, tag := range tags {
		switch tag {
		case "jurisdiction":
			if strings.Contains(lowered, "法院") || strings.Contains(lowered, "jurisdiction") {
				return true
			}
		case "ip", "source_code":
			if strings.Contains(lowered, "源码") || strings.Contains(lowered, "源代码") {
				return true
			}
		case "payment":
			if strings.Contains(lowered, "付款") || strings.Contains(lowered, "全款") {
				return true
			}
		case "invoice", "tax":
			if strings.Contains(lowered, "发票") || strings.Contains(lowered, "税") {
				return true
			}
		case "delivery":
			if strings.Contains(lowered, "交付") || strings.Contains(lowered, "文档") {
				return true
			}
		case "acceptance":
			if strings.Contains(lowered, "验收") {
				return true
			}
		}
	}
	return false
}

func matchesKnowledgeQuery(item domain.KnowledgeSnippet, query string) bool {
	return strings.Contains(strings.ToLower(item.ID), query) ||
		strings.Contains(strings.ToLower(item.Title), query) ||
		strings.Contains(strings.ToLower(item.Summary), query) ||
		strings.Contains(strings.ToLower(item.Content), query)
}

func (l *Library) selectBucket(category domain.KnowledgeCategory) *[]domain.KnowledgeSnippet {
	if category == domain.KnowledgeCategoryPrecedent {
		return &l.precedents
	}
	return &l.clauses
}

func replaceOrAppend(target *[]domain.KnowledgeSnippet, snippet domain.KnowledgeSnippet) {
	for index, item := range *target {
		if item.ID == snippet.ID {
			(*target)[index] = snippet
			return
		}
	}
	*target = append(*target, snippet)
}
