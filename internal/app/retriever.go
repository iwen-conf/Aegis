package app

import (
	"context"
	"errors"
	"strings"

	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/components/retriever"
	postgresstore "gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/infrastructure/postgres"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/observability"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/ports"
)

func buildKnowledgeStore(ctx context.Context, cfg Config, logger *observability.Logger) (ports.KnowledgeStore, closeFunc, error) {
	switch strings.TrimSpace(strings.ToLower(cfg.RetrieverProvider)) {
	case "", "embedded":
		library := retriever.NewLibrary()
		logger.Info("retriever.backend", "backend", "embedded")
		return library, func() error { return nil }, nil
	case "file":
		library, err := retriever.NewFileStore(cfg.KnowledgeFile)
		if err != nil {
			return nil, nil, err
		}
		logger.Info("retriever.backend", "backend", "file", "path", cfg.KnowledgeFile)
		return library, func() error { return nil }, nil
	case "postgres":
		if strings.TrimSpace(cfg.PostgresDSN) == "" {
			return nil, nil, errors.New("AEGIS_POSTGRES_DSN is required when AEGIS_RETRIEVER_PROVIDER=postgres")
		}
		store, err := postgresstore.NewKnowledgeRetriever(ctx, cfg.PostgresDSN, cfg.PostgresAutoMigrate, cfg.KnowledgeFile)
		if err != nil {
			return nil, nil, err
		}
		logger.Info("retriever.backend", "backend", "postgres")
		return store, func() error {
			store.Close()
			return nil
		}, nil
	default:
		return nil, nil, errors.New("AEGIS_RETRIEVER_PROVIDER is invalid, supported values are embedded, file, and postgres")
	}
}
