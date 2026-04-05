package vectorstore

import (
	"strings"
	"time"

	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/components/retriever"
)

const (
	EmbeddingProviderHash             = "hash"
	EmbeddingProviderOpenAICompatible = "openai_compatible"
	IndexBackendMemory                = "memory"
	IndexBackendQdrant                = "qdrant"
	defaultVectorDimensions           = 128
	defaultEmbeddingTimeout           = 15 * time.Second
	defaultQdrantTimeout              = 10 * time.Second
	defaultQdrantCollection           = "aegis_knowledge"
)

type Config struct {
	Options             retriever.Options
	KnowledgeFile       string
	EmbeddingProvider   string
	EmbeddingBaseURL    string
	EmbeddingAPIKey     string
	EmbeddingModel      string
	EmbeddingDimensions int
	EmbeddingTimeout    time.Duration
	IndexBackend        string
	QdrantBaseURL       string
	QdrantAPIKey        string
	QdrantCollection    string
	QdrantTimeout       time.Duration
	Provider            EmbeddingProvider
	Index               VectorIndex
}

func normalizeConfig(cfg Config) Config {
	cfg.Options = retriever.NormalizeOptions(cfg.Options)
	switch strings.TrimSpace(strings.ToLower(cfg.EmbeddingProvider)) {
	case "", EmbeddingProviderHash:
		cfg.EmbeddingProvider = EmbeddingProviderHash
	case EmbeddingProviderOpenAICompatible:
		cfg.EmbeddingProvider = EmbeddingProviderOpenAICompatible
	default:
		cfg.EmbeddingProvider = EmbeddingProviderHash
	}
	if cfg.EmbeddingDimensions <= 0 {
		cfg.EmbeddingDimensions = defaultVectorDimensions
	}
	if cfg.EmbeddingTimeout <= 0 {
		cfg.EmbeddingTimeout = defaultEmbeddingTimeout
	}
	switch strings.TrimSpace(strings.ToLower(cfg.IndexBackend)) {
	case "", IndexBackendMemory:
		cfg.IndexBackend = IndexBackendMemory
	case IndexBackendQdrant:
		cfg.IndexBackend = IndexBackendQdrant
	default:
		cfg.IndexBackend = IndexBackendMemory
	}
	cfg.QdrantBaseURL = strings.TrimRight(strings.TrimSpace(cfg.QdrantBaseURL), "/")
	if cfg.QdrantCollection == "" {
		cfg.QdrantCollection = defaultQdrantCollection
	}
	if cfg.QdrantTimeout <= 0 {
		cfg.QdrantTimeout = defaultQdrantTimeout
	}
	return cfg
}
