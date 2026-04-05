package vectorstore

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/components/retriever"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/domain"
)

type qdrantTestServer struct {
	mu     sync.Mutex
	points map[string]qdrantPoint
}

func newQdrantTestServer() *qdrantTestServer {
	return &qdrantTestServer{
		points: make(map[string]qdrantPoint),
	}
}

func (s *qdrantTestServer) handler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	switch {
	case r.Method == http.MethodGet && r.URL.Path == "/collections":
		_ = json.NewEncoder(w).Encode(map[string]any{"result": map[string]any{"collections": []any{}}})
	case r.Method == http.MethodDelete && strings.HasPrefix(r.URL.Path, "/collections/"):
		_ = json.NewEncoder(w).Encode(map[string]any{"result": map[string]any{"status": "ok"}})
	case r.Method == http.MethodPut && strings.HasSuffix(r.URL.Path, "/index"):
		_ = json.NewEncoder(w).Encode(map[string]any{"result": map[string]any{"status": "ok"}})
	case r.Method == http.MethodPut && strings.HasPrefix(r.URL.Path, "/collections/") && !strings.Contains(r.URL.Path, "/points"):
		_ = json.NewEncoder(w).Encode(map[string]any{"result": map[string]any{"status": "ok"}})
	case r.Method == http.MethodPut && strings.HasSuffix(r.URL.Path, "/points"):
		var request struct {
			Points []qdrantPoint `json:"points"`
		}
		_ = json.NewDecoder(r.Body).Decode(&request)
		s.mu.Lock()
		for _, point := range request.Points {
			s.points[point.ID] = point
		}
		s.mu.Unlock()
		_ = json.NewEncoder(w).Encode(map[string]any{"result": map[string]any{"status": "ok"}})
	case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/points/search"):
		var request qdrantSearchRequest
		_ = json.NewDecoder(r.Body).Decode(&request)
		points := s.filteredPoints(request.Filter)
		for index := range points {
			points[index].Score = 0.9 - float64(index)*0.1
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"result": points})
	case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/points/scroll"):
		var request qdrantScrollRequest
		_ = json.NewDecoder(r.Body).Decode(&request)
		points := s.filteredPoints(request.Filter)
		_ = json.NewEncoder(w).Encode(map[string]any{"result": qdrantScrollResult{Points: points}})
	case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/points/delete"):
		var request struct {
			Points []string `json:"points"`
		}
		_ = json.NewDecoder(r.Body).Decode(&request)
		s.mu.Lock()
		for _, pointID := range request.Points {
			delete(s.points, pointID)
		}
		s.mu.Unlock()
		_ = json.NewEncoder(w).Encode(map[string]any{"result": map[string]any{"status": "ok"}})
	default:
		http.NotFound(w, r)
	}
}

func (s *qdrantTestServer) filteredPoints(filter *qdrantFilter) []qdrantPoint {
	s.mu.Lock()
	defer s.mu.Unlock()

	result := make([]qdrantPoint, 0, len(s.points))
	for _, point := range s.points {
		payload, ok := decodePointPayload(point.Payload)
		if !ok {
			continue
		}
		if filter != nil {
			matches := true
			for _, condition := range filter.Must {
				switch condition.Key {
				case "category":
					if payload.Category != condition.Match.Value {
						matches = false
					}
				case "agent":
					if payload.Agent != condition.Match.Value {
						matches = false
					}
				}
			}
			if !matches {
				continue
			}
		}
		result = append(result, point)
	}
	return result
}

func TestQdrantIndexReplaceSearchListDeleteAndSummary(t *testing.T) {
	serverState := newQdrantTestServer()
	server := httptest.NewServer(http.HandlerFunc(serverState.handler))
	defer server.Close()

	index, err := NewQdrantIndex(QdrantIndexConfig{
		BaseURL:    server.URL,
		Collection: "contracts",
		Timeout:    5 * time.Second,
		Embedder:   NewHashEmbedder(8),
		Options: retriever.Options{
			Strategy:       retriever.StrategyHybrid,
			ResultLimit:    4,
			CandidateLimit: 10,
		},
	})
	if err != nil {
		t.Fatalf("NewQdrantIndex returned error: %v", err)
	}

	catalog := domain.KnowledgeCatalog{
		Clauses: []domain.KnowledgeSnippet{
			{
				ID:      "finance_clause",
				Title:   "付款条款",
				Source:  "标准条款库",
				Summary: "付款应与里程碑绑定。",
				Content: "付款应分阶段与交付里程碑绑定。",
				Tags:    []string{"payment"},
				Agent:   domain.SpecialistAgentFinance,
			},
		},
		Precedents: []domain.KnowledgeSnippet{
			{
				ID:      "finance_precedent",
				Title:   "付款判例",
				Source:  "判例库",
				Summary: "前置付款会放大履约风险。",
				Content: "前置付款会放大履约风险。",
				Tags:    []string{"payment"},
				Agent:   domain.SpecialistAgentFinance,
			},
		},
	}

	if err := index.ReplaceCatalog(context.Background(), catalog); err != nil {
		t.Fatalf("ReplaceCatalog returned error: %v", err)
	}

	items, err := index.Search(context.Background(), SearchRequest{
		Query:    "付款方式为一次性全款",
		Agent:    domain.SpecialistAgentFinance,
		Category: domain.KnowledgeCategoryClause,
		Limit:    3,
	})
	if err != nil {
		t.Fatalf("Search returned error: %v", err)
	}
	if len(items) != 1 || items[0].ID != "finance_clause" {
		t.Fatalf("expected finance clause from qdrant search, got %#v", items)
	}

	listed, err := index.List(context.Background(), domain.KnowledgeListFilter{
		Category: domain.KnowledgeCategoryPrecedent,
		Agent:    domain.SpecialistAgentFinance,
		Limit:    10,
	})
	if err != nil {
		t.Fatalf("List returned error: %v", err)
	}
	if len(listed) != 1 || listed[0].ID != "finance_precedent" {
		t.Fatalf("expected precedent listing, got %#v", listed)
	}

	message, err := index.TestConnection(context.Background())
	if err != nil {
		t.Fatalf("TestConnection returned error: %v", err)
	}
	if message == "" {
		t.Fatal("expected qdrant connection message")
	}

	if err := index.Upsert(context.Background(), domain.KnowledgeCategoryClause, domain.KnowledgeSnippet{
		ID:      "finance_clause_new",
		Title:   "付款补充条款",
		Source:  "标准条款库",
		Summary: "付款应绑定里程碑。",
		Content: "付款应绑定里程碑。",
		Tags:    []string{"payment"},
		Agent:   domain.SpecialistAgentFinance,
	}); err != nil {
		t.Fatalf("Upsert returned error: %v", err)
	}

	if err := index.Delete(context.Background(), domain.KnowledgeCategoryPrecedent, "finance_precedent"); err != nil {
		t.Fatalf("Delete returned error: %v", err)
	}

	summary, err := index.Summary(context.Background())
	if err != nil {
		t.Fatalf("Summary returned error: %v", err)
	}
	if summary.ClauseCount != 2 || summary.PrecedentCount != 0 {
		t.Fatalf("unexpected qdrant summary: %#v", summary)
	}
}
