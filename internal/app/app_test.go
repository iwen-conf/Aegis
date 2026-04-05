package app

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	hertzserver "github.com/cloudwego/hertz/pkg/app/server"
)

func TestNewBuildsApplicationWithMemoryBackends(t *testing.T) {
	t.Setenv("AEGIS_HTTP_ADDR", "127.0.0.1:0")
	t.Setenv("AEGIS_PROMPT_DEFAULTS_FILE", filepath.Join("..", "..", "config", "prompts", "default.json"))
	t.Setenv("AEGIS_AUTH_CONFIG_FILE", filepath.Join("..", "..", "config", "auth", "default.json"))
	t.Setenv("AEGIS_AUTH_DISABLED", "true")
	t.Setenv("AEGIS_PROMPT_CONFIG_FILE", filepath.Join(t.TempDir(), "prompt-settings.json"))
	t.Setenv("AEGIS_LLM_CONFIG_FILE", filepath.Join(t.TempDir(), "llm-settings.json"))

	application, err := New()
	if err != nil {
		t.Fatalf("New returned error: %v", err)
	}
	if application.server == nil {
		t.Fatal("expected application server to be initialized")
	}
	if len(application.closers) == 0 {
		t.Fatal("expected closers to be registered")
	}
}

func TestApplicationRunStopsOnCanceledContext(t *testing.T) {
	t.Setenv("AEGIS_HTTP_ADDR", "127.0.0.1:0")
	t.Setenv("AEGIS_PROMPT_DEFAULTS_FILE", filepath.Join("..", "..", "config", "prompts", "default.json"))
	t.Setenv("AEGIS_AUTH_CONFIG_FILE", filepath.Join("..", "..", "config", "auth", "default.json"))
	t.Setenv("AEGIS_AUTH_DISABLED", "true")
	t.Setenv("AEGIS_PROMPT_CONFIG_FILE", filepath.Join(t.TempDir(), "prompt-settings.json"))
	t.Setenv("AEGIS_LLM_CONFIG_FILE", filepath.Join(t.TempDir(), "llm-settings.json"))

	application, err := New()
	if err != nil {
		t.Fatalf("New returned error: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		time.Sleep(50 * time.Millisecond)
		cancel()
	}()

	if err := application.Run(ctx); err != nil {
		t.Fatalf("Run returned error: %v", err)
	}
}

func TestApplicationCloseResourcesReturnsFirstError(t *testing.T) {
	expectedErr := errors.New("close failed")
	application := &Application{
		server: hertzserver.New(hertzserver.WithHostPorts("127.0.0.1:0")),
		closers: []closeFunc{
			func() error { return expectedErr },
			func() error { return nil },
		},
	}

	if err := application.closeResources(); !errors.Is(err, expectedErr) {
		t.Fatalf("expected closeResources to return %v, got %v", expectedErr, err)
	}
}
