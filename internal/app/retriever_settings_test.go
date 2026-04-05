package app

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/domain"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/observability"
)

func TestRetrieverSettingsManagerSavePreservesKnowledgeAndRebuildsStore(t *testing.T) {
	manager, err := NewRetrieverSettingsManager(context.Background(), Config{
		RetrieverProvider:   domain.RetrieverProviderEmbedded,
		KnowledgeFile:       filepath.Join(t.TempDir(), "knowledge.json"),
		RetrieverConfigFile: filepath.Join(t.TempDir(), "retriever-settings.json"),
	}, observability.NewLogger())
	if err != nil {
		t.Fatalf("NewRetrieverSettingsManager returned error: %v", err)
	}

	if err := manager.UpsertKnowledge(context.Background(), domain.KnowledgeCategoryClause, domain.KnowledgeSnippet{
		ID:      "custom_clause",
		Title:   "自定义条款",
		Source:  "运营后台",
		Summary: "摘要",
		Content: "内容",
		Agent:   domain.SpecialistAgentFinance,
	}); err != nil {
		t.Fatalf("UpsertKnowledge returned error: %v", err)
	}

	view, err := manager.Save(context.Background(), domain.RetrieverSettingsInput{
		Provider:                      domain.RetrieverProviderVectorstore,
		Strategy:                      "hybrid",
		ResultLimit:                   4,
		CandidateLimit:                20,
		VectorEmbeddingProvider:       "hash",
		VectorEmbeddingDimensions:     64,
		VectorEmbeddingTimeoutSeconds: 10,
		VectorIndexBackend:            "memory",
		VectorQdrantCollection:        "contracts",
		VectorQdrantTimeoutSeconds:    8,
	})
	if err != nil {
		t.Fatalf("Save returned error: %v", err)
	}
	if view.Provider != domain.RetrieverProviderVectorstore {
		t.Fatalf("expected provider vectorstore, got %q", view.Provider)
	}

	items, err := manager.ListKnowledge(context.Background(), domain.KnowledgeListFilter{
		Category: domain.KnowledgeCategoryClause,
		Query:    "自定义",
		Limit:    10,
	})
	if err != nil {
		t.Fatalf("ListKnowledge returned error: %v", err)
	}
	if len(items) == 0 || items[0].ID != "custom_clause" {
		t.Fatalf("expected custom clause to survive store rebuild, got %#v", items)
	}
}

func TestRetrieverSettingsManagerReadWriteHelpers(t *testing.T) {
	path := filepath.Join(t.TempDir(), "retriever-settings.json")

	if _, ok, err := readRetrieverSettingsFile(path); err != nil || ok {
		t.Fatalf("expected missing file to return ok=false, got ok=%t err=%v", ok, err)
	}

	settings := domain.RetrieverSettings{
		Provider:                      domain.RetrieverProviderVectorstore,
		Strategy:                      "hybrid",
		ResultLimit:                   5,
		CandidateLimit:                50,
		VectorEmbeddingProvider:       "hash",
		VectorEmbeddingDimensions:     128,
		VectorEmbeddingTimeoutSeconds: 15,
		VectorIndexBackend:            "qdrant",
		VectorQdrantBaseURL:           "http://qdrant:6333",
		VectorQdrantCollection:        "contracts",
		VectorQdrantTimeoutSeconds:    10,
	}
	if err := writeRetrieverSettingsFile(path, settings); err != nil {
		t.Fatalf("writeRetrieverSettingsFile returned error: %v", err)
	}

	loaded, ok, err := readRetrieverSettingsFile(path)
	if err != nil || !ok {
		t.Fatalf("expected stored settings, got ok=%t err=%v", ok, err)
	}
	if loaded.VectorIndexBackend != "qdrant" {
		t.Fatalf("expected qdrant backend, got %q", loaded.VectorIndexBackend)
	}
}

func TestRetrieverSettingsManagerCurrentAndProxyMethods(t *testing.T) {
	manager, err := NewRetrieverSettingsManager(context.Background(), Config{
		RetrieverProvider:   domain.RetrieverProviderEmbedded,
		KnowledgeFile:       filepath.Join(t.TempDir(), "knowledge.json"),
		RetrieverConfigFile: filepath.Join(t.TempDir(), "retriever-settings.json"),
	}, observability.NewLogger())
	if err != nil {
		t.Fatalf("NewRetrieverSettingsManager returned error: %v", err)
	}

	current, err := manager.Current(context.Background())
	if err != nil {
		t.Fatalf("Current returned error: %v", err)
	}
	if current.Provider != domain.RetrieverProviderEmbedded {
		t.Fatalf("expected embedded provider, got %q", current.Provider)
	}

	if _, err := manager.RetrieveClauses(context.Background(), &domain.ContractReviewTask{
		OriginalText: "付款方式为一次性全款。",
	}, domain.SpecialistAgentFinance); err != nil {
		t.Fatalf("RetrieveClauses returned error: %v", err)
	}
	if _, err := manager.RetrievePrecedents(context.Background(), &domain.ContractReviewTask{
		OriginalText: "付款方式为一次性全款。",
	}, domain.SpecialistAgentFinance); err != nil {
		t.Fatalf("RetrievePrecedents returned error: %v", err)
	}

	if err := manager.ReplaceKnowledge(context.Background(), domain.KnowledgeCatalog{
		Clauses: []domain.KnowledgeSnippet{
			{ID: "clause_1", Title: "条款", Source: "标准条款库", Summary: "摘要", Content: "内容", Agent: domain.SpecialistAgentLegal},
		},
	}); err != nil {
		t.Fatalf("ReplaceKnowledge returned error: %v", err)
	}
	summary, err := manager.SummarizeKnowledge(context.Background())
	if err != nil {
		t.Fatalf("SummarizeKnowledge returned error: %v", err)
	}
	if summary.ClauseCount != 1 {
		t.Fatalf("expected clause count 1, got %d", summary.ClauseCount)
	}
	if err := manager.DeleteKnowledge(context.Background(), domain.KnowledgeCategoryClause, "clause_1"); err != nil {
		t.Fatalf("DeleteKnowledge returned error: %v", err)
	}
}

func TestRetrieverSettingsManagerTestConnectionReturnsDiagnostics(t *testing.T) {
	manager, err := NewRetrieverSettingsManager(context.Background(), Config{
		RetrieverProvider:   domain.RetrieverProviderEmbedded,
		KnowledgeFile:       filepath.Join(t.TempDir(), "knowledge.json"),
		RetrieverConfigFile: filepath.Join(t.TempDir(), "retriever-settings.json"),
	}, observability.NewLogger())
	if err != nil {
		t.Fatalf("NewRetrieverSettingsManager returned error: %v", err)
	}

	diagnostics, err := manager.TestConnection(context.Background(), domain.RetrieverSettingsInput{
		Provider: domain.RetrieverProviderEmbedded,
	})
	if err != nil {
		t.Fatalf("TestConnection returned error: %v", err)
	}
	if diagnostics.OverallStatus != "ok" || len(diagnostics.Checks) == 0 {
		t.Fatalf("unexpected diagnostics payload: %#v", diagnostics)
	}
}

func TestRetrieverSettingsManagerTestConnectionForVectorstore(t *testing.T) {
	manager, err := NewRetrieverSettingsManager(context.Background(), Config{
		RetrieverProvider:   domain.RetrieverProviderEmbedded,
		KnowledgeFile:       filepath.Join(t.TempDir(), "knowledge.json"),
		RetrieverConfigFile: filepath.Join(t.TempDir(), "retriever-settings.json"),
	}, observability.NewLogger())
	if err != nil {
		t.Fatalf("NewRetrieverSettingsManager returned error: %v", err)
	}

	diagnostics, err := manager.TestConnection(context.Background(), domain.RetrieverSettingsInput{
		Provider:                      domain.RetrieverProviderVectorstore,
		Strategy:                      "hybrid",
		ResultLimit:                   4,
		CandidateLimit:                20,
		VectorEmbeddingProvider:       "hash",
		VectorEmbeddingDimensions:     64,
		VectorEmbeddingTimeoutSeconds: 10,
		VectorIndexBackend:            "memory",
	})
	if err != nil {
		t.Fatalf("TestConnection returned error: %v", err)
	}
	if diagnostics.Provider != domain.RetrieverProviderVectorstore || diagnostics.OverallStatus != "ok" {
		t.Fatalf("unexpected diagnostics payload: %#v", diagnostics)
	}
}

func TestRetrieverSettingsManagerSuggestDefaultsDetectsQdrant(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/collections" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(`{"result":{"collections":[]}}`))
	}))
	defer server.Close()

	manager, err := NewRetrieverSettingsManager(context.Background(), Config{
		RetrieverProvider:   domain.RetrieverProviderEmbedded,
		KnowledgeFile:       filepath.Join(t.TempDir(), "knowledge.json"),
		RetrieverConfigFile: filepath.Join(t.TempDir(), "retriever-settings.json"),
		VectorQdrantBaseURL: server.URL,
	}, observability.NewLogger())
	if err != nil {
		t.Fatalf("NewRetrieverSettingsManager returned error: %v", err)
	}

	probe, err := manager.SuggestDefaults(context.Background(), domain.RetrieverSettingsInput{
		Provider: domain.RetrieverProviderEmbedded,
	})
	if err != nil {
		t.Fatalf("SuggestDefaults returned error: %v", err)
	}
	if probe.RecommendedSettings.Provider != domain.RetrieverProviderVectorstore {
		t.Fatalf("expected vectorstore recommendation, got %#v", probe.RecommendedSettings)
	}
	if probe.RecommendedSettings.VectorQdrantBaseURL != server.URL {
		t.Fatalf("expected suggested qdrant url %q, got %q", server.URL, probe.RecommendedSettings.VectorQdrantBaseURL)
	}
}
