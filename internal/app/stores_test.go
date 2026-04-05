package app

import (
	"context"
	"testing"
	"time"

	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/observability"
)

func TestBuildStoresDefaultToMemoryBackends(t *testing.T) {
	logger := observability.NewLogger()

	taskStore, closeTask, err := buildTaskStore(context.Background(), Config{}, logger)
	if err != nil {
		t.Fatalf("buildTaskStore returned error: %v", err)
	}
	if taskStore == nil {
		t.Fatal("expected memory task store")
	}
	if closeTask != nil {
		_ = closeTask()
	}

	checkpointStore, closeCheckpoint, err := buildCheckpointStore(context.Background(), Config{}, logger)
	if err != nil {
		t.Fatalf("buildCheckpointStore returned error: %v", err)
	}
	if checkpointStore == nil {
		t.Fatal("expected memory checkpoint store")
	}
	if closeCheckpoint != nil {
		_ = closeCheckpoint()
	}

	idempotencyStore, closeIdempotency, err := buildIdempotencyStore(context.Background(), Config{}, logger)
	if err != nil {
		t.Fatalf("buildIdempotencyStore returned error: %v", err)
	}
	if idempotencyStore == nil {
		t.Fatal("expected memory idempotency store")
	}
	if closeIdempotency != nil {
		_ = closeIdempotency()
	}

	alertDispatcher, closeAlert, err := buildAlertDispatcher(context.Background(), Config{}, logger)
	if err != nil {
		t.Fatalf("buildAlertDispatcher returned error: %v", err)
	}
	if alertDispatcher == nil {
		t.Fatal("expected memory alert dispatcher")
	}
	if closeAlert != nil {
		_ = closeAlert()
	}
}

func TestBuildAlertDispatcherRequiresRedisForWebhook(t *testing.T) {
	_, _, err := buildAlertDispatcher(context.Background(), Config{
		AlertWebhookURL: "https://example.com/hook",
		AlertLockTTL:    2 * time.Second,
	}, observability.NewLogger())
	if err == nil {
		t.Fatal("expected missing redis configuration error")
	}
}

func TestBuildAlertDispatcherRejectsInsecureWebhookURL(t *testing.T) {
	_, _, err := buildAlertDispatcher(context.Background(), Config{
		AlertWebhookURL: "http://example.com/hook",
		AlertLockTTL:    2 * time.Second,
		RedisURL:        "redis://127.0.0.1:6379/0",
	}, observability.NewLogger())
	if err == nil {
		t.Fatal("expected insecure webhook url to fail")
	}
}

func TestBuildStoreHelpersReturnErrorsForInvalidRemoteConfig(t *testing.T) {
	logger := observability.NewLogger()

	if _, _, err := buildTaskStore(context.Background(), Config{
		PostgresDSN: "://bad-dsn",
	}, logger); err == nil {
		t.Fatal("expected invalid postgres dsn error")
	}

	if _, _, err := buildCheckpointStore(context.Background(), Config{
		RedisURL: "bad://redis",
	}, logger); err == nil {
		t.Fatal("expected invalid redis url error for checkpoint store")
	}

	if _, _, err := buildIdempotencyStore(context.Background(), Config{
		RedisURL: "bad://redis",
	}, logger); err == nil {
		t.Fatal("expected invalid redis url error for idempotency store")
	}
}
