package http

import (
	"encoding/json"
	stdhttp "net/http"
	"testing"

	"github.com/cloudwego/hertz/pkg/common/ut"

	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/domain"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/observability"
)

func TestHandleGetRetrieverSettingsReturnsCurrentSettings(t *testing.T) {
	handler := NewHandler(observability.NewLogger(), nil, nil, nil, nil, nil, &stubRetrieverSettingsService{
		current: domain.RetrieverSettingsView{
			Provider:                      domain.RetrieverProviderVectorstore,
			Strategy:                      "hybrid",
			ResultLimit:                   6,
			CandidateLimit:                80,
			VectorEmbeddingProvider:       "hash",
			VectorIndexBackend:            "memory",
			VectorQdrantCollection:        "aegis_knowledge",
			VectorQdrantTimeoutSeconds:    10,
			VectorEmbeddingTimeoutSeconds: 15,
		},
	}, AuthConfig{})

	resp := performRequest(t, handler.Routes(), stdhttp.MethodGet, "/v1/admin/settings/retriever", "")
	if resp.StatusCode() != stdhttp.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode())
	}

	var response struct {
		Data domain.RetrieverSettingsView `json:"data"`
	}
	if err := json.Unmarshal(resp.Body(), &response); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if response.Data.Provider != domain.RetrieverProviderVectorstore {
		t.Fatalf("expected vectorstore provider, got %q", response.Data.Provider)
	}
}

func TestHandleSaveRetrieverSettingsPassesSecretsFlags(t *testing.T) {
	service := &stubRetrieverSettingsService{
		saved: domain.RetrieverSettingsView{
			Provider:                        domain.RetrieverProviderVectorstore,
			Strategy:                        "hybrid",
			ResultLimit:                     4,
			CandidateLimit:                  20,
			VectorEmbeddingProvider:         "openai_compatible",
			VectorIndexBackend:              "qdrant",
			VectorEmbeddingAPIKeyConfigured: true,
			VectorQdrantAPIKeyConfigured:    true,
		},
	}
	handler := NewHandler(observability.NewLogger(), nil, nil, nil, nil, nil, service, AuthConfig{})

	resp := performRequest(t, handler.Routes(), stdhttp.MethodPut, "/v1/admin/settings/retriever", `{
		"provider":"vectorstore",
		"strategy":"hybrid",
		"result_limit":4,
		"candidate_limit":20,
		"vector_embedding_provider":"openai_compatible",
		"vector_embedding_base_url":"https://example.com/v1",
		"vector_embedding_model":"text-embedding-3-small",
		"vector_embedding_dimensions":128,
		"vector_embedding_timeout_seconds":15,
		"vector_index_backend":"qdrant",
		"vector_qdrant_base_url":"http://qdrant:6333",
		"vector_qdrant_collection":"contracts",
		"vector_qdrant_timeout_seconds":10,
		"keep_existing_vector_embedding_api_key":true,
		"keep_existing_vector_qdrant_api_key":true
	}`, ut.Header{Key: "Content-Type", Value: "application/json"})

	if resp.StatusCode() != stdhttp.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode())
	}
	if !service.lastInput.KeepExistingVectorEmbeddingAPIKey || !service.lastInput.KeepExistingVectorQdrantAPIKey {
		t.Fatal("expected retriever secret retention flags to be forwarded")
	}
}

func TestHandleTestRetrieverSettingsReturnsDiagnostics(t *testing.T) {
	service := &stubRetrieverSettingsService{
		diagnostics: domain.RetrieverDiagnosticsView{
			Provider:      domain.RetrieverProviderVectorstore,
			OverallStatus: "ok",
			Checks: []domain.RetrieverDiagnosticCheck{
				{Name: "vector_embedding", Status: "ok", Message: "Embedding 服务连接正常。"},
				{Name: "vector_index", Status: "ok", Message: "Qdrant 服务连接正常。"},
			},
		},
	}

	handler := NewHandler(observability.NewLogger(), nil, nil, nil, nil, nil, service, AuthConfig{})
	resp := performRequest(t, handler.Routes(), stdhttp.MethodPost, "/v1/admin/settings/retriever/test", `{
		"provider":"vectorstore",
		"strategy":"hybrid",
		"vector_embedding_provider":"hash",
		"vector_index_backend":"memory"
	}`, ut.Header{Key: "Content-Type", Value: "application/json"})

	if resp.StatusCode() != stdhttp.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode())
	}

	var response struct {
		Data domain.RetrieverDiagnosticsView `json:"data"`
	}
	if err := json.Unmarshal(resp.Body(), &response); err != nil {
		t.Fatalf("failed to decode diagnostics response: %v", err)
	}
	if response.Data.OverallStatus != "ok" || len(response.Data.Checks) != 2 {
		t.Fatalf("unexpected diagnostics payload: %#v", response.Data)
	}
}

func TestHandleProbeRetrieverSettingsReturnsSuggestedDefaults(t *testing.T) {
	service := &stubRetrieverSettingsService{
		probe: domain.RetrieverProbeView{
			RecommendedSettings: domain.RetrieverSettingsView{
				Provider:                   domain.RetrieverProviderVectorstore,
				Strategy:                   "hybrid",
				ResultLimit:                6,
				CandidateLimit:             80,
				VectorEmbeddingProvider:    "hash",
				VectorIndexBackend:         "qdrant",
				VectorQdrantBaseURL:        "http://qdrant:6333",
				VectorQdrantCollection:     "aegis_knowledge",
				VectorQdrantTimeoutSeconds: 10,
			},
			Checks: []domain.RetrieverDiagnosticCheck{
				{Name: "qdrant_probe", Status: "ok", Message: "http://qdrant:6333 可用"},
			},
		},
	}

	handler := NewHandler(observability.NewLogger(), nil, nil, nil, nil, nil, service, AuthConfig{})
	resp := performRequest(t, handler.Routes(), stdhttp.MethodPost, "/v1/admin/settings/retriever/probe", `{
		"provider":"embedded"
	}`, ut.Header{Key: "Content-Type", Value: "application/json"})

	if resp.StatusCode() != stdhttp.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode())
	}

	var response struct {
		Data domain.RetrieverProbeView `json:"data"`
	}
	if err := json.Unmarshal(resp.Body(), &response); err != nil {
		t.Fatalf("failed to decode probe response: %v", err)
	}
	if response.Data.RecommendedSettings.VectorIndexBackend != "qdrant" {
		t.Fatalf("expected suggested qdrant backend, got %#v", response.Data.RecommendedSettings)
	}
}

func TestHandleListRetrieverEmbeddingModelsReturnsOptions(t *testing.T) {
	handler := NewHandler(observability.NewLogger(), nil, nil, nil, nil, nil, &stubRetrieverSettingsService{
		models: []domain.RetrieverOption{{ID: "text-embedding-3-small"}, {ID: "text-embedding-3-large"}},
	}, AuthConfig{})

	resp := performRequest(t, handler.Routes(), stdhttp.MethodPost, "/v1/admin/settings/retriever/models", `{
		"provider":"vectorstore",
		"vector_embedding_provider":"openai_compatible",
		"keep_existing_vector_embedding_api_key":true
	}`, ut.Header{Key: "Content-Type", Value: "application/json"})

	if resp.StatusCode() != stdhttp.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode())
	}
}

func TestHandleListRetrieverCollectionsReturnsOptions(t *testing.T) {
	handler := NewHandler(observability.NewLogger(), nil, nil, nil, nil, nil, &stubRetrieverSettingsService{
		collections: []domain.RetrieverOption{{ID: "aegis_knowledge"}, {ID: "contracts"}},
	}, AuthConfig{})

	resp := performRequest(t, handler.Routes(), stdhttp.MethodPost, "/v1/admin/settings/retriever/collections", `{
		"provider":"vectorstore",
		"vector_index_backend":"qdrant",
		"vector_qdrant_base_url":"http://qdrant:6333"
	}`, ut.Header{Key: "Content-Type", Value: "application/json"})

	if resp.StatusCode() != stdhttp.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode())
	}
}
