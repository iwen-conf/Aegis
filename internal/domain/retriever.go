package domain

import (
	"strings"
	"time"
)

const (
	RetrieverProviderEmbedded    = "embedded"
	RetrieverProviderFile        = "file"
	RetrieverProviderPostgres    = "postgres"
	RetrieverProviderVectorstore = "vectorstore"
)

type RetrieverSettings struct {
	Provider                      string
	Strategy                      string
	ResultLimit                   int
	CandidateLimit                int
	VectorEmbeddingProvider       string
	VectorEmbeddingBaseURL        string
	VectorEmbeddingAPIKey         string
	VectorEmbeddingModel          string
	VectorEmbeddingDimensions     int
	VectorEmbeddingTimeoutSeconds int
	VectorIndexBackend            string
	VectorQdrantBaseURL           string
	VectorQdrantAPIKey            string
	VectorQdrantCollection        string
	VectorQdrantTimeoutSeconds    int
}

type RetrieverSettingsInput struct {
	Provider                          string `json:"provider"`
	Strategy                          string `json:"strategy"`
	ResultLimit                       int    `json:"result_limit"`
	CandidateLimit                    int    `json:"candidate_limit"`
	VectorEmbeddingProvider           string `json:"vector_embedding_provider"`
	VectorEmbeddingBaseURL            string `json:"vector_embedding_base_url"`
	VectorEmbeddingAPIKey             string `json:"vector_embedding_api_key"`
	VectorEmbeddingModel              string `json:"vector_embedding_model"`
	VectorEmbeddingDimensions         int    `json:"vector_embedding_dimensions"`
	VectorEmbeddingTimeoutSeconds     int    `json:"vector_embedding_timeout_seconds"`
	VectorIndexBackend                string `json:"vector_index_backend"`
	VectorQdrantBaseURL               string `json:"vector_qdrant_base_url"`
	VectorQdrantAPIKey                string `json:"vector_qdrant_api_key"`
	VectorQdrantCollection            string `json:"vector_qdrant_collection"`
	VectorQdrantTimeoutSeconds        int    `json:"vector_qdrant_timeout_seconds"`
	KeepExistingVectorEmbeddingAPIKey bool   `json:"keep_existing_vector_embedding_api_key"`
	ClearVectorEmbeddingAPIKey        bool   `json:"clear_vector_embedding_api_key"`
	KeepExistingVectorQdrantAPIKey    bool   `json:"keep_existing_vector_qdrant_api_key"`
	ClearVectorQdrantAPIKey           bool   `json:"clear_vector_qdrant_api_key"`
}

type RetrieverSettingsView struct {
	Provider                        string `json:"provider"`
	Strategy                        string `json:"strategy"`
	ResultLimit                     int    `json:"result_limit"`
	CandidateLimit                  int    `json:"candidate_limit"`
	VectorEmbeddingProvider         string `json:"vector_embedding_provider"`
	VectorEmbeddingBaseURL          string `json:"vector_embedding_base_url"`
	VectorEmbeddingModel            string `json:"vector_embedding_model"`
	VectorEmbeddingDimensions       int    `json:"vector_embedding_dimensions"`
	VectorEmbeddingTimeoutSeconds   int    `json:"vector_embedding_timeout_seconds"`
	VectorEmbeddingAPIKeyConfigured bool   `json:"vector_embedding_api_key_configured"`
	VectorIndexBackend              string `json:"vector_index_backend"`
	VectorQdrantBaseURL             string `json:"vector_qdrant_base_url"`
	VectorQdrantCollection          string `json:"vector_qdrant_collection"`
	VectorQdrantTimeoutSeconds      int    `json:"vector_qdrant_timeout_seconds"`
	VectorQdrantAPIKeyConfigured    bool   `json:"vector_qdrant_api_key_configured"`
}

type RetrieverDiagnosticCheck struct {
	Name       string `json:"name"`
	Status     string `json:"status"`
	Message    string `json:"message"`
	Suggestion string `json:"suggestion,omitempty"`
}

type RetrieverDiagnosticsView struct {
	Provider      string                     `json:"provider"`
	OverallStatus string                     `json:"overall_status"`
	Checks        []RetrieverDiagnosticCheck `json:"checks"`
	CheckedAt     time.Time                  `json:"checked_at"`
}

type RetrieverProbeView struct {
	RecommendedSettings RetrieverSettingsView      `json:"recommended_settings"`
	Checks              []RetrieverDiagnosticCheck `json:"checks"`
	CheckedAt           time.Time                  `json:"checked_at"`
}

type RetrieverOption struct {
	ID string `json:"id"`
}

func NormalizeRetrieverProvider(value string) string {
	switch strings.TrimSpace(strings.ToLower(value)) {
	case "", RetrieverProviderEmbedded:
		return RetrieverProviderEmbedded
	case RetrieverProviderFile:
		return RetrieverProviderFile
	case RetrieverProviderPostgres:
		return RetrieverProviderPostgres
	case RetrieverProviderVectorstore:
		return RetrieverProviderVectorstore
	default:
		return strings.TrimSpace(strings.ToLower(value))
	}
}
