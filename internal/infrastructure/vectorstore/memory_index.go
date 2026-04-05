package vectorstore

import (
	"context"
	"math"
	"sort"
	"strings"
	"sync"
	"time"

	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/components/retriever"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/domain"
)

type MemoryIndex struct {
	mu         sync.RWMutex
	options    retriever.Options
	embedder   EmbeddingProvider
	clauses    []vectorEntry
	precedents []vectorEntry
	updatedAt  time.Time
}

type vectorEntry struct {
	Snippet domain.KnowledgeSnippet
	Vector  []float64
}

type scoredEntry struct {
	Entry vectorEntry
	Score float64
	Order int
}

func NewMemoryIndex(embedder EmbeddingProvider, options retriever.Options) *MemoryIndex {
	return &MemoryIndex{
		embedder: embedder,
		options:  retriever.NormalizeOptions(options),
	}
}

func (m *MemoryIndex) ReplaceCatalog(ctx context.Context, catalog domain.KnowledgeCatalog) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	clauses, err := m.buildEntries(ctx, catalog.Clauses)
	if err != nil {
		return err
	}
	precedents, err := m.buildEntries(ctx, catalog.Precedents)
	if err != nil {
		return err
	}
	m.clauses = clauses
	m.precedents = precedents
	m.updatedAt = time.Now()
	return nil
}

func (m *MemoryIndex) Upsert(ctx context.Context, category domain.KnowledgeCategory, snippet domain.KnowledgeSnippet) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	entry, err := m.buildEntry(ctx, snippet)
	if err != nil {
		return err
	}
	if category == domain.KnowledgeCategoryPrecedent {
		m.precedents = replaceEntry(m.precedents, entry)
	} else {
		m.clauses = replaceEntry(m.clauses, entry)
	}
	m.updatedAt = time.Now()
	return nil
}

func (m *MemoryIndex) Delete(_ context.Context, category domain.KnowledgeCategory, snippetID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if category == domain.KnowledgeCategoryPrecedent {
		m.precedents = deleteEntry(m.precedents, snippetID)
	} else {
		m.clauses = deleteEntry(m.clauses, snippetID)
	}
	m.updatedAt = time.Now()
	return nil
}

func (m *MemoryIndex) Search(ctx context.Context, request SearchRequest) ([]domain.KnowledgeSnippet, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	queryVector, err := m.embedQuery(ctx, request.Query, request.Agent)
	if err != nil {
		return nil, err
	}
	options := retriever.NormalizeOptions(m.options)
	limit := request.Limit
	if limit <= 0 {
		limit = options.ResultLimit
	}

	entries := m.entriesForCategory(request.Category)
	keywords := retriever.KnowledgeTerms(request.Query, request.Agent)
	scored := make([]scoredEntry, 0, len(entries))
	fallback := make([]domain.KnowledgeSnippet, 0, min(limit, len(entries)))
	for index, entry := range entries {
		if request.Agent != "" && entry.Snippet.Agent != request.Agent {
			continue
		}
		vectorScore := cosineSimilarity(queryVector, entry.Vector)
		lexicalScore := lexicalScore(entry.Snippet, request.Query, keywords)
		score := combineScore(options.Strategy, lexicalScore, vectorScore)
		if score > 0 {
			scored = append(scored, scoredEntry{Entry: entry, Score: score, Order: index})
			continue
		}
		if len(fallback) < limit {
			fallback = append(fallback, entry.Snippet)
		}
	}

	if len(scored) == 0 {
		return fallback, nil
	}

	sort.SliceStable(scored, func(i, j int) bool {
		if scored[i].Score == scored[j].Score {
			return scored[i].Order < scored[j].Order
		}
		return scored[i].Score > scored[j].Score
	})

	result := make([]domain.KnowledgeSnippet, 0, min(limit, len(scored)))
	for _, item := range scored {
		result = append(result, item.Entry.Snippet)
		if len(result) == limit {
			break
		}
	}
	return result, nil
}

func (m *MemoryIndex) List(ctx context.Context, filter domain.KnowledgeListFilter) ([]domain.KnowledgeSnippet, error) {
	if strings.TrimSpace(filter.Query) == "" {
		m.mu.RLock()
		defer m.mu.RUnlock()
		entries := m.entriesForCategory(filter.Category)
		items := make([]domain.KnowledgeSnippet, 0, len(entries))
		for _, entry := range entries {
			if filter.Agent != "" && entry.Snippet.Agent != filter.Agent {
				continue
			}
			items = append(items, entry.Snippet)
			if filter.Limit > 0 && len(items) == filter.Limit {
				break
			}
		}
		return items, nil
	}

	return m.Search(ctx, SearchRequest{
		Query:    filter.Query,
		Agent:    filter.Agent,
		Category: filter.Category,
		Limit:    filter.Limit,
	})
}

func (m *MemoryIndex) Summary(_ context.Context) (domain.KnowledgeSummary, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	return domain.KnowledgeSummary{
		ClauseCount:    len(m.clauses),
		PrecedentCount: len(m.precedents),
		UpdatedAt:      m.updatedAt,
	}, nil
}

func (m *MemoryIndex) TestConnection(_ context.Context) (string, error) {
	return "当前使用内存向量索引，不依赖外部向量数据库。", nil
}

func (m *MemoryIndex) buildEntries(ctx context.Context, snippets []domain.KnowledgeSnippet) ([]vectorEntry, error) {
	if len(snippets) == 0 {
		return nil, nil
	}

	inputs := make([]string, 0, len(snippets))
	for _, snippet := range snippets {
		inputs = append(inputs, prepareEmbeddingText(snippet.Title+" "+snippet.Summary+" "+snippet.Content+" "+strings.Join(snippet.Tags, " "), snippet.Agent))
	}
	vectors, err := m.embedder.EmbedTexts(ctx, inputs)
	if err != nil {
		return nil, err
	}

	result := make([]vectorEntry, 0, len(snippets))
	for index, snippet := range snippets {
		result = append(result, vectorEntry{
			Snippet: snippet,
			Vector:  cloneVector(vectors, index),
		})
	}
	return result, nil
}

func (m *MemoryIndex) buildEntry(ctx context.Context, snippet domain.KnowledgeSnippet) (vectorEntry, error) {
	vectors, err := m.embedder.EmbedTexts(ctx, []string{
		prepareEmbeddingText(snippet.Title+" "+snippet.Summary+" "+snippet.Content+" "+strings.Join(snippet.Tags, " "), snippet.Agent),
	})
	if err != nil {
		return vectorEntry{}, err
	}
	return vectorEntry{Snippet: snippet, Vector: cloneVector(vectors, 0)}, nil
}

func (m *MemoryIndex) embedQuery(ctx context.Context, query string, agent domain.SpecialistAgent) ([]float64, error) {
	vectors, err := m.embedder.EmbedTexts(ctx, []string{prepareEmbeddingText(query, agent)})
	if err != nil {
		return nil, err
	}
	return cloneVector(vectors, 0), nil
}

func (m *MemoryIndex) entriesForCategory(category domain.KnowledgeCategory) []vectorEntry {
	switch category {
	case domain.KnowledgeCategoryClause:
		return m.clauses
	case domain.KnowledgeCategoryPrecedent:
		return m.precedents
	default:
		result := make([]vectorEntry, 0, len(m.clauses)+len(m.precedents))
		result = append(result, m.clauses...)
		result = append(result, m.precedents...)
		return result
	}
}

func cloneVector(vectors [][]float64, index int) []float64 {
	if index < 0 || index >= len(vectors) || vectors[index] == nil {
		return nil
	}
	return append([]float64(nil), vectors[index]...)
}

func replaceEntry(target []vectorEntry, entry vectorEntry) []vectorEntry {
	for index, item := range target {
		if item.Snippet.ID == entry.Snippet.ID {
			target[index] = entry
			return target
		}
	}
	return append(target, entry)
}

func deleteEntry(items []vectorEntry, snippetID string) []vectorEntry {
	filtered := items[:0]
	for _, item := range items {
		if item.Snippet.ID == snippetID {
			continue
		}
		filtered = append(filtered, item)
	}
	return filtered
}

func cosineSimilarity(queryVector, docVector []float64) float64 {
	if len(queryVector) == 0 || len(docVector) == 0 {
		return 0
	}
	dot := 0.0
	queryNorm := 0.0
	docNorm := 0.0
	for index := range queryVector {
		dot += queryVector[index] * docVector[index]
		queryNorm += queryVector[index] * queryVector[index]
		docNorm += docVector[index] * docVector[index]
	}
	if queryNorm == 0 || docNorm == 0 {
		return 0
	}
	return dot / (math.Sqrt(queryNorm) * math.Sqrt(docNorm))
}
