package app

import (
	"context"
	"errors"
	"strings"

	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/components/retriever"
	postgresstore "gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/infrastructure/postgres"
	vectorstore "gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/infrastructure/vectorstore"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/observability"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/ports"
)

func buildKnowledgeStore(ctx context.Context, cfg Config, logger *observability.Logger) (ports.KnowledgeStore, closeFunc, error) {
	options := retriever.Options{
		ResultLimit:    cfg.RetrieverResultLimit,
		CandidateLimit: cfg.RetrieverCandidateLimit,
		Strategy:       cfg.RetrieverStrategy,
	}

	switch strings.TrimSpace(strings.ToLower(cfg.RetrieverProvider)) {
	case "", "embedded":
		library := retriever.NewLibraryWithOptions(options)
		logger.Info("retriever.backend", "backend", "embedded")
		return library, func() error { return nil }, nil
	case "file":
		library, err := retriever.NewFileStoreWithOptions(cfg.KnowledgeFile, options)
		if err != nil {
			return nil, nil, err
		}
		logger.Info("retriever.backend", "backend", "file", "path", cfg.KnowledgeFile)
		return library, func() error { return nil }, nil
	case "postgres":
		if strings.TrimSpace(cfg.PostgresDSN) == "" {
			return nil, nil, errors.New("AEGIS_POSTGRES_DSN is required when AEGIS_RETRIEVER_PROVIDER=postgres")
		}
		store, err := postgresstore.NewKnowledgeRetrieverWithOptions(ctx, cfg.PostgresDSN, cfg.PostgresAutoMigrate, cfg.KnowledgeFile, options)
		if err != nil {
			return nil, nil, err
		}
		logger.Info("retriever.backend", "backend", "postgres")
		return store, func() error {
			store.Close()
			return nil
		}, nil
	case "vectorstore":
		store, err := vectorstore.NewKnowledgeStoreWithConfig(vectorstore.Config{
			Options:             options,
			KnowledgeFile:       cfg.KnowledgeFile,
			EmbeddingProvider:   cfg.VectorEmbeddingProvider,
			EmbeddingBaseURL:    cfg.VectorEmbeddingBaseURL,
			EmbeddingAPIKey:     cfg.VectorEmbeddingAPIKey,
			EmbeddingModel:      cfg.VectorEmbeddingModel,
			EmbeddingDimensions: cfg.VectorEmbeddingDimensions,
			EmbeddingTimeout:    cfg.VectorEmbeddingTimeout,
			IndexBackend:        cfg.VectorIndexBackend,
			QdrantBaseURL:       cfg.VectorQdrantBaseURL,
			QdrantAPIKey:        cfg.VectorQdrantAPIKey,
			QdrantCollection:    cfg.VectorQdrantCollection,
			QdrantTimeout:       cfg.VectorQdrantTimeout,
		})
		if err != nil {
			return nil, nil, err
		}
		logger.Info("retriever.backend", "backend", "vectorstore", "strategy", options.Strategy)
		return store, func() error { return nil }, nil
	default:
		return nil, nil, errors.New("AEGIS_RETRIEVER_PROVIDER is invalid, supported values are embedded, file, postgres, and vectorstore")
	}
}
