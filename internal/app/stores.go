package app

import (
	"context"
	"errors"
	"net"
	"net/url"
	"strings"

	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/components/alert"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/infrastructure/memory"
	postgresstore "gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/infrastructure/postgres"
	redisstore "gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/infrastructure/redis"
	webhookalert "gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/infrastructure/webhook"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/observability"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/ports"
)

type closeFunc func() error

func buildTaskStore(ctx context.Context, cfg Config, logger *observability.Logger) (ports.TaskStore, closeFunc, error) {
	if cfg.PostgresDSN == "" {
		logger.Info("storage.task_store", "backend", "memory")
		return memory.NewTaskStore(), func() error { return nil }, nil
	}

	store, err := postgresstore.NewTaskStore(ctx, cfg.PostgresDSN, cfg.PostgresAutoMigrate)
	if err != nil {
		return nil, nil, err
	}

	logger.Info("storage.task_store", "backend", "postgres")
	return store, func() error {
		store.Close()
		return nil
	}, nil
}

func buildCheckpointStore(ctx context.Context, cfg Config, logger *observability.Logger) (ports.CheckpointStore, closeFunc, error) {
	if cfg.RedisURL == "" {
		logger.Info("storage.checkpoint_store", "backend", "memory")
		return memory.NewCheckpointStore(), func() error { return nil }, nil
	}

	store, err := redisstore.NewCheckpointStore(ctx, cfg.RedisURL, cfg.RedisCheckpointTTL)
	if err != nil {
		return nil, nil, err
	}

	logger.Info("storage.checkpoint_store", "backend", "redis", "ttl", cfg.RedisCheckpointTTL.String())
	return store, store.Close, nil
}

func buildIdempotencyStore(ctx context.Context, cfg Config, logger *observability.Logger) (ports.IdempotencyStore, closeFunc, error) {
	if cfg.RedisURL == "" {
		logger.Info("storage.idempotency_store", "backend", "memory")
		return memory.NewIdempotencyStore(), func() error { return nil }, nil
	}

	store, err := redisstore.NewIdempotencyStore(ctx, cfg.RedisURL, cfg.IdempotencyTTL)
	if err != nil {
		return nil, nil, err
	}

	logger.Info("storage.idempotency_store", "backend", "redis", "ttl", cfg.IdempotencyTTL.String())
	return store, store.Close, nil
}

func buildAlertDispatcher(ctx context.Context, cfg Config, logger *observability.Logger) (ports.AlertDispatcher, closeFunc, error) {
	if cfg.AlertWebhookURL == "" {
		logger.Info("alert.dispatcher", "backend", "memory")
		return alert.NewDispatcher(), func() error { return nil }, nil
	}
	if err := validateAlertWebhookURL(cfg.AlertWebhookURL); err != nil {
		return nil, nil, err
	}
	if cfg.RedisURL == "" {
		return nil, nil, errors.New("AEGIS_REDIS_URL is required when AEGIS_ALERT_WEBHOOK_URL is configured")
	}

	dispatcher, err := webhookalert.NewDispatcher(ctx, cfg.AlertWebhookURL, cfg.RedisURL, cfg.AlertLockTTL)
	if err != nil {
		return nil, nil, err
	}

	logger.Info("alert.dispatcher", "backend", "webhook", "lock_ttl", cfg.AlertLockTTL.String())
	return dispatcher, dispatcher.Close, nil
}

func validateAlertWebhookURL(rawURL string) error {
	parsed, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return errors.New("AEGIS_ALERT_WEBHOOK_URL is invalid")
	}
	if strings.EqualFold(parsed.Scheme, "https") {
		return nil
	}
	host := strings.TrimSpace(parsed.Hostname())
	if strings.EqualFold(parsed.Scheme, "http") && isLoopbackHost(host) {
		return nil
	}
	return errors.New("AEGIS_ALERT_WEBHOOK_URL must use https unless it targets localhost for local testing")
}

func isLoopbackHost(host string) bool {
	if host == "" {
		return false
	}
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}
