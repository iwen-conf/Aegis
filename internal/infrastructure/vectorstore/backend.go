package vectorstore

import (
	"errors"
	"strings"
)

func buildVectorIndex(cfg Config, provider EmbeddingProvider) (VectorIndex, error) {
	if cfg.Index != nil {
		return cfg.Index, nil
	}

	switch cfg.IndexBackend {
	case IndexBackendMemory:
		return NewMemoryIndex(provider, cfg.Options), nil
	case IndexBackendQdrant:
		if strings.TrimSpace(cfg.QdrantBaseURL) == "" {
			return nil, errors.New("qdrant base url is required when using qdrant vector index backend")
		}
		return NewQdrantIndex(QdrantIndexConfig{
			BaseURL:    cfg.QdrantBaseURL,
			APIKey:     cfg.QdrantAPIKey,
			Collection: cfg.QdrantCollection,
			Timeout:    cfg.QdrantTimeout,
			Embedder:   provider,
			Options:    cfg.Options,
		})
	default:
		return NewMemoryIndex(provider, cfg.Options), nil
	}
}
