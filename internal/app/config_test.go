package app

import (
	"os"
	"testing"
	"time"
)

func TestLoadConfigReadsExtendedRuntimeSettings(t *testing.T) {
	t.Setenv("AEGIS_HTTP_ADDR", ":9090")
	t.Setenv("AEGIS_LLM_RETRY_MAX_ATTEMPTS", "5")
	t.Setenv("AEGIS_LLM_RETRY_BASE_DELAY", "2s")
	t.Setenv("AEGIS_LLM_RETRY_MAX_DELAY", "5s")
	t.Setenv("AEGIS_LLM_REQUESTS_PER_SECOND", "3")
	t.Setenv("AEGIS_AGENT_REFERENCE_TIMEOUT", "12s")
	t.Setenv("AEGIS_AUTH_CONFIG_FILE", "config/auth/custom.json")
	t.Setenv("AEGIS_RETRIEVER_STRATEGY", "vector")
	t.Setenv("AEGIS_VECTOR_EMBEDDING_PROVIDER", "openai_compatible")
	t.Setenv("AEGIS_VECTOR_EMBEDDING_BASE_URL", "https://embedding.example/v1")
	t.Setenv("AEGIS_VECTOR_EMBEDDING_MODEL", "text-embedding-3-large")
	t.Setenv("AEGIS_VECTOR_EMBEDDING_DIMENSIONS", "256")
	t.Setenv("AEGIS_VECTOR_EMBEDDING_TIMEOUT", "9s")
	t.Setenv("AEGIS_VECTOR_INDEX_BACKEND", "qdrant")
	t.Setenv("AEGIS_VECTOR_QDRANT_BASE_URL", "http://qdrant:6333")
	t.Setenv("AEGIS_VECTOR_QDRANT_COLLECTION", "contracts")
	t.Setenv("AEGIS_VECTOR_QDRANT_TIMEOUT", "7s")

	config := LoadConfig()
	if config.HTTPAddr != ":9090" {
		t.Fatalf("expected http addr :9090, got %q", config.HTTPAddr)
	}
	if config.LLMRetryMaxAttempts != 5 {
		t.Fatalf("expected retry attempts 5, got %d", config.LLMRetryMaxAttempts)
	}
	if config.LLMRetryBaseDelay != 2*time.Second || config.LLMRetryMaxDelay != 5*time.Second {
		t.Fatalf("unexpected retry delays: %s %s", config.LLMRetryBaseDelay, config.LLMRetryMaxDelay)
	}
	if config.LLMRequestsPerSecond != 3 {
		t.Fatalf("expected requests per second 3, got %v", config.LLMRequestsPerSecond)
	}
	if config.ExternalReferenceTimeout != 12*time.Second {
		t.Fatalf("expected external reference timeout 12s, got %s", config.ExternalReferenceTimeout)
	}
	if config.AuthConfigFile != "config/auth/custom.json" {
		t.Fatalf("expected custom auth config file, got %q", config.AuthConfigFile)
	}
	if config.RetrieverStrategy != "vector" {
		t.Fatalf("expected retriever strategy vector, got %q", config.RetrieverStrategy)
	}
	if config.VectorEmbeddingProvider != "openai_compatible" {
		t.Fatalf("expected vector embedding provider openai_compatible, got %q", config.VectorEmbeddingProvider)
	}
	if config.VectorEmbeddingBaseURL != "https://embedding.example/v1" {
		t.Fatalf("expected custom embedding base url, got %q", config.VectorEmbeddingBaseURL)
	}
	if config.VectorEmbeddingModel != "text-embedding-3-large" {
		t.Fatalf("expected custom embedding model, got %q", config.VectorEmbeddingModel)
	}
	if config.VectorEmbeddingDimensions != 256 {
		t.Fatalf("expected embedding dimensions 256, got %d", config.VectorEmbeddingDimensions)
	}
	if config.VectorEmbeddingTimeout != 9*time.Second {
		t.Fatalf("expected embedding timeout 9s, got %s", config.VectorEmbeddingTimeout)
	}
	if config.VectorIndexBackend != "qdrant" {
		t.Fatalf("expected vector index backend qdrant, got %q", config.VectorIndexBackend)
	}
	if config.VectorQdrantBaseURL != "http://qdrant:6333" {
		t.Fatalf("expected qdrant base url, got %q", config.VectorQdrantBaseURL)
	}
	if config.VectorQdrantCollection != "contracts" {
		t.Fatalf("expected qdrant collection contracts, got %q", config.VectorQdrantCollection)
	}
	if config.VectorQdrantTimeout != 7*time.Second {
		t.Fatalf("expected qdrant timeout 7s, got %s", config.VectorQdrantTimeout)
	}

	_ = os.Unsetenv("AEGIS_HTTP_ADDR")
}
