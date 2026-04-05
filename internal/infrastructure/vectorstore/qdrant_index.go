package vectorstore

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"time"

	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/components/retriever"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/domain"
)

type QdrantIndexConfig struct {
	BaseURL    string
	APIKey     string
	Collection string
	Timeout    time.Duration
	Embedder   EmbeddingProvider
	Options    retriever.Options
}

type QdrantIndex struct {
	baseURL    string
	apiKey     string
	collection string
	client     *http.Client
	embedder   EmbeddingProvider
	options    retriever.Options
}

type qdrantResponse[T any] struct {
	Result T `json:"result"`
}

type qdrantCollectionsResult struct {
	Collections []struct {
		Name string `json:"name"`
	} `json:"collections"`
}

type qdrantPoint struct {
	ID      string         `json:"id"`
	Vector  []float64      `json:"vector,omitempty"`
	Payload map[string]any `json:"payload,omitempty"`
	Score   float64        `json:"score,omitempty"`
}

type qdrantSearchRequest struct {
	Vector      []float64     `json:"vector"`
	Limit       int           `json:"limit"`
	Filter      *qdrantFilter `json:"filter,omitempty"`
	WithPayload bool          `json:"with_payload"`
	WithVector  bool          `json:"with_vector"`
}

type qdrantScrollRequest struct {
	Limit       int           `json:"limit"`
	Offset      any           `json:"offset,omitempty"`
	Filter      *qdrantFilter `json:"filter,omitempty"`
	WithPayload bool          `json:"with_payload"`
	WithVector  bool          `json:"with_vector"`
}

type qdrantScrollResult struct {
	Points         []qdrantPoint `json:"points"`
	NextPageOffset any           `json:"next_page_offset"`
}

type qdrantFilter struct {
	Must []qdrantCondition `json:"must,omitempty"`
}

type qdrantCondition struct {
	Key   string           `json:"key"`
	Match qdrantMatchValue `json:"match"`
}

type qdrantMatchValue struct {
	Value any `json:"value"`
}

type qdrantPointPayload struct {
	Category string                  `json:"category"`
	Agent    string                  `json:"agent"`
	Snippet  domain.KnowledgeSnippet `json:"snippet"`
}

func NewQdrantIndex(cfg QdrantIndexConfig) (*QdrantIndex, error) {
	if cfg.Embedder == nil {
		return nil, fmt.Errorf("qdrant index requires an embedding provider")
	}
	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = defaultQdrantTimeout
	}
	collection := strings.TrimSpace(cfg.Collection)
	if collection == "" {
		collection = defaultQdrantCollection
	}
	return &QdrantIndex{
		baseURL:    strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/"),
		apiKey:     strings.TrimSpace(cfg.APIKey),
		collection: collection,
		client: &http.Client{
			Timeout: timeout,
		},
		embedder: cfg.Embedder,
		options:  retriever.NormalizeOptions(cfg.Options),
	}, nil
}

func (q *QdrantIndex) ReplaceCatalog(ctx context.Context, catalog domain.KnowledgeCatalog) error {
	if err := q.recreateCollection(ctx); err != nil {
		return err
	}

	snippets := append([]domain.KnowledgeSnippet(nil), catalog.Clauses...)
	snippets = append(snippets, catalog.Precedents...)
	if len(snippets) == 0 {
		return nil
	}

	points, err := q.buildPoints(ctx, snippets)
	if err != nil {
		return err
	}
	return q.upsertPoints(ctx, points)
}

func (q *QdrantIndex) Upsert(ctx context.Context, category domain.KnowledgeCategory, snippet domain.KnowledgeSnippet) error {
	point, err := q.buildPoint(ctx, category, snippet)
	if err != nil {
		return err
	}
	return q.upsertPoints(ctx, []qdrantPoint{point})
}

func (q *QdrantIndex) Delete(ctx context.Context, category domain.KnowledgeCategory, snippetID string) error {
	body := map[string]any{
		"points": []string{pointID(category, snippetID)},
	}
	return q.request(ctx, http.MethodPost, "/collections/"+q.collection+"/points/delete", body, nil)
}

func (q *QdrantIndex) Search(ctx context.Context, request SearchRequest) ([]domain.KnowledgeSnippet, error) {
	vector, err := q.embedQuery(ctx, request.Query, request.Agent)
	if err != nil {
		return nil, err
	}
	limit := request.Limit
	if limit <= 0 {
		limit = q.options.ResultLimit
	}

	var response []qdrantPoint
	if err := q.request(ctx, http.MethodPost, "/collections/"+q.collection+"/points/search", qdrantSearchRequest{
		Vector:      vector,
		Limit:       max(limit, q.options.CandidateLimit),
		Filter:      q.buildFilter(request.Category, request.Agent),
		WithPayload: true,
		WithVector:  false,
	}, &response); err != nil {
		return nil, err
	}

	return q.rerank(request.Query, request.Agent, limit, response), nil
}

func (q *QdrantIndex) List(ctx context.Context, filter domain.KnowledgeListFilter) ([]domain.KnowledgeSnippet, error) {
	if strings.TrimSpace(filter.Query) != "" {
		return q.Search(ctx, SearchRequest{
			Query:    filter.Query,
			Agent:    filter.Agent,
			Category: filter.Category,
			Limit:    filter.Limit,
		})
	}

	points, err := q.scroll(ctx, filter.Category, filter.Agent, filter.Limit)
	if err != nil {
		return nil, err
	}

	result := make([]domain.KnowledgeSnippet, 0, len(points))
	for _, point := range points {
		payload, ok := decodePointPayload(point.Payload)
		if !ok {
			continue
		}
		result = append(result, payload.Snippet)
	}
	return result, nil
}

func (q *QdrantIndex) Summary(ctx context.Context) (domain.KnowledgeSummary, error) {
	clauses, err := q.scroll(ctx, domain.KnowledgeCategoryClause, "", 0)
	if err != nil {
		return domain.KnowledgeSummary{}, err
	}
	precedents, err := q.scroll(ctx, domain.KnowledgeCategoryPrecedent, "", 0)
	if err != nil {
		return domain.KnowledgeSummary{}, err
	}

	return domain.KnowledgeSummary{
		ClauseCount:    len(clauses),
		PrecedentCount: len(precedents),
		UpdatedAt:      time.Now(),
	}, nil
}

func (q *QdrantIndex) TestConnection(ctx context.Context) (string, error) {
	return ProbeQdrantEndpoint(ctx, q.client, q.baseURL, q.apiKey)
}

func ProbeQdrantEndpoint(ctx context.Context, client *http.Client, baseURL, apiKey string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(strings.TrimSpace(baseURL), "/")+"/collections", nil)
	if err != nil {
		return "", err
	}
	if apiKey != "" {
		req.Header.Set("api-key", apiKey)
	}

	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return "", err
	}
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return "", fmt.Errorf("qdrant connection check failed with status %d: %s", resp.StatusCode, string(bodyBytes))
	}
	return "Qdrant 服务连接正常。", nil
}

func ListQdrantCollections(ctx context.Context, client *http.Client, baseURL, apiKey string) ([]string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(strings.TrimSpace(baseURL), "/")+"/collections", nil)
	if err != nil {
		return nil, err
	}
	if apiKey != "" {
		req.Header.Set("api-key", apiKey)
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return nil, fmt.Errorf("qdrant collections request failed with status %d: %s", resp.StatusCode, string(bodyBytes))
	}

	var wrapper qdrantResponse[qdrantCollectionsResult]
	if err := json.Unmarshal(bodyBytes, &wrapper); err != nil {
		return nil, err
	}

	items := make([]string, 0, len(wrapper.Result.Collections))
	for _, collection := range wrapper.Result.Collections {
		name := strings.TrimSpace(collection.Name)
		if name == "" {
			continue
		}
		items = append(items, name)
	}
	sort.Strings(items)
	return items, nil
}

func (q *QdrantIndex) recreateCollection(ctx context.Context) error {
	_ = q.request(ctx, http.MethodDelete, "/collections/"+q.collection, nil, nil)

	createBody := map[string]any{
		"vectors": map[string]any{
			"size":     q.embedder.Dimensions(),
			"distance": "Cosine",
		},
	}
	if err := q.request(ctx, http.MethodPut, "/collections/"+q.collection, createBody, nil); err != nil {
		return err
	}

	for _, field := range []string{"category", "agent"} {
		if err := q.request(ctx, http.MethodPut, "/collections/"+q.collection+"/index", map[string]any{
			"field_name":   field,
			"field_schema": "keyword",
		}, nil); err != nil {
			return err
		}
	}
	return nil
}

func (q *QdrantIndex) buildPoints(ctx context.Context, snippets []domain.KnowledgeSnippet) ([]qdrantPoint, error) {
	if len(snippets) == 0 {
		return nil, nil
	}
	inputs := make([]string, 0, len(snippets))
	for _, snippet := range snippets {
		inputs = append(inputs, prepareEmbeddingText(snippet.Title+" "+snippet.Summary+" "+snippet.Content+" "+strings.Join(snippet.Tags, " "), snippet.Agent))
	}
	vectors, err := q.embedder.EmbedTexts(ctx, inputs)
	if err != nil {
		return nil, err
	}

	points := make([]qdrantPoint, 0, len(snippets))
	for index, snippet := range snippets {
		category := domain.KnowledgeCategoryClause
		if snippet.Source == "判例库" {
			category = domain.KnowledgeCategoryPrecedent
		}
		points = append(points, qdrantPoint{
			ID:      pointID(category, snippet.ID),
			Vector:  cloneVector(vectors, index),
			Payload: encodePointPayload(category, snippet),
		})
	}
	return points, nil
}

func (q *QdrantIndex) buildPoint(ctx context.Context, category domain.KnowledgeCategory, snippet domain.KnowledgeSnippet) (qdrantPoint, error) {
	vectors, err := q.embedder.EmbedTexts(ctx, []string{
		prepareEmbeddingText(snippet.Title+" "+snippet.Summary+" "+snippet.Content+" "+strings.Join(snippet.Tags, " "), snippet.Agent),
	})
	if err != nil {
		return qdrantPoint{}, err
	}
	return qdrantPoint{
		ID:      pointID(category, snippet.ID),
		Vector:  cloneVector(vectors, 0),
		Payload: encodePointPayload(category, snippet),
	}, nil
}

func (q *QdrantIndex) embedQuery(ctx context.Context, query string, agent domain.SpecialistAgent) ([]float64, error) {
	vectors, err := q.embedder.EmbedTexts(ctx, []string{prepareEmbeddingText(query, agent)})
	if err != nil {
		return nil, err
	}
	return cloneVector(vectors, 0), nil
}

func (q *QdrantIndex) upsertPoints(ctx context.Context, points []qdrantPoint) error {
	if len(points) == 0 {
		return nil
	}
	body := map[string]any{"points": points}
	return q.request(ctx, http.MethodPut, "/collections/"+q.collection+"/points", body, nil)
}

func (q *QdrantIndex) rerank(query string, agent domain.SpecialistAgent, limit int, points []qdrantPoint) []domain.KnowledgeSnippet {
	keywords := retriever.KnowledgeTerms(query, agent)
	scored := make([]scoredEntry, 0, len(points))
	fallback := make([]domain.KnowledgeSnippet, 0, min(limit, len(points)))
	for index, point := range points {
		payload, ok := decodePointPayload(point.Payload)
		if !ok {
			continue
		}
		score := combineScore(q.options.Strategy, lexicalScore(payload.Snippet, query, keywords), point.Score)
		if score > 0 {
			scored = append(scored, scoredEntry{
				Entry: qdrantPointToEntry(payload.Snippet, point),
				Score: score,
				Order: index,
			})
			continue
		}
		if len(fallback) < limit {
			fallback = append(fallback, payload.Snippet)
		}
	}
	if len(scored) == 0 {
		return fallback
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
	return result
}

func (q *QdrantIndex) scroll(ctx context.Context, category domain.KnowledgeCategory, agent domain.SpecialistAgent, limit int) ([]qdrantPoint, error) {
	pageLimit := limit
	if pageLimit <= 0 {
		pageLimit = 256
	}
	points := make([]qdrantPoint, 0)
	var offset any
	for {
		var response qdrantScrollResult
		if err := q.request(ctx, http.MethodPost, "/collections/"+q.collection+"/points/scroll", qdrantScrollRequest{
			Limit:       pageLimit,
			Offset:      offset,
			Filter:      q.buildFilter(category, agent),
			WithPayload: true,
			WithVector:  false,
		}, &response); err != nil {
			return nil, err
		}
		points = append(points, response.Points...)
		if limit > 0 && len(points) >= limit {
			return points[:limit], nil
		}
		if response.NextPageOffset == nil || len(response.Points) == 0 {
			break
		}
		offset = response.NextPageOffset
	}
	return points, nil
}

func (q *QdrantIndex) buildFilter(category domain.KnowledgeCategory, agent domain.SpecialistAgent) *qdrantFilter {
	filter := &qdrantFilter{}
	if category != "" {
		filter.Must = append(filter.Must, qdrantCondition{
			Key:   "category",
			Match: qdrantMatchValue{Value: string(category)},
		})
	}
	if agent != "" {
		filter.Must = append(filter.Must, qdrantCondition{
			Key:   "agent",
			Match: qdrantMatchValue{Value: string(agent)},
		})
	}
	if len(filter.Must) == 0 {
		return nil
	}
	return filter
}

func (q *QdrantIndex) request(ctx context.Context, method, path string, body any, target any) error {
	var reader io.Reader
	if body != nil {
		payload, err := json.Marshal(body)
		if err != nil {
			return err
		}
		reader = bytes.NewReader(payload)
	}

	req, err := http.NewRequestWithContext(ctx, method, q.baseURL+path, reader)
	if err != nil {
		return err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if q.apiKey != "" {
		req.Header.Set("api-key", q.apiKey)
	}

	resp, err := q.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound && method == http.MethodDelete {
		return nil
	}

	bodyBytes, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return err
	}
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf("qdrant request failed with status %d: %s", resp.StatusCode, string(bodyBytes))
	}
	if target == nil {
		return nil
	}

	switch typed := target.(type) {
	case *[]qdrantPoint:
		var wrapper qdrantResponse[[]qdrantPoint]
		if err := json.Unmarshal(bodyBytes, &wrapper); err != nil {
			return err
		}
		*typed = wrapper.Result
		return nil
	case *qdrantScrollResult:
		var wrapper qdrantResponse[qdrantScrollResult]
		if err := json.Unmarshal(bodyBytes, &wrapper); err != nil {
			return err
		}
		*typed = wrapper.Result
		return nil
	default:
		var wrapper qdrantResponse[json.RawMessage]
		if err := json.Unmarshal(bodyBytes, &wrapper); err != nil {
			return err
		}
		if len(wrapper.Result) == 0 {
			return nil
		}
		return json.Unmarshal(wrapper.Result, target)
	}
}

func pointID(category domain.KnowledgeCategory, snippetID string) string {
	return string(category) + "::" + snippetID
}

func encodePointPayload(category domain.KnowledgeCategory, snippet domain.KnowledgeSnippet) map[string]any {
	return map[string]any{
		"category": string(category),
		"agent":    string(snippet.Agent),
		"snippet":  snippet,
	}
}

func decodePointPayload(payload map[string]any) (qdrantPointPayload, bool) {
	rawSnippet, ok := payload["snippet"]
	if !ok {
		return qdrantPointPayload{}, false
	}
	blob, err := json.Marshal(rawSnippet)
	if err != nil {
		return qdrantPointPayload{}, false
	}
	var snippet domain.KnowledgeSnippet
	if err := json.Unmarshal(blob, &snippet); err != nil {
		return qdrantPointPayload{}, false
	}
	return qdrantPointPayload{
		Category: fmt.Sprintf("%v", payload["category"]),
		Agent:    fmt.Sprintf("%v", payload["agent"]),
		Snippet:  snippet,
	}, true
}

func qdrantPointToEntry(snippet domain.KnowledgeSnippet, point qdrantPoint) vectorEntry {
	return vectorEntry{
		Snippet: snippet,
		Vector:  point.Vector,
	}
}
