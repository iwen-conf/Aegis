package app

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/components/retriever"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/domain"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/observability"
)

func TestLLMSettingsManagerSavePersistsSettings(t *testing.T) {
	configFile := filepath.Join(t.TempDir(), "llm-settings.json")
	manager, err := NewLLMSettingsManager(context.Background(), Config{
		LLMProvider:   domain.LLMProviderRulebased,
		LLMTimeout:    5 * time.Second,
		LLMConfigFile: configFile,
	}, observability.NewLogger(), retriever.NewLibrary(), &stubPromptSettingsReader{})
	if err != nil {
		t.Fatalf("NewLLMSettingsManager returned error: %v", err)
	}

	view, err := manager.Save(context.Background(), domain.LLMSettingsInput{
		Provider: domain.LLMProviderOpenAICompatible,
		BaseURL:  "https://example.com/v1/",
		APIKey:   "secret-key",
		Model:    "gpt-test",
		AgentProfiles: map[domain.SpecialistAgent]domain.LLMProfileInput{
			domain.SpecialistAgentFinance: {
				Provider: domain.LLMProviderOpenAICompatible,
				BaseURL:  "https://finance.example/v1",
				APIKey:   "finance-key",
				Model:    "grok-3-finance",
			},
		},
	})
	if err != nil {
		t.Fatalf("Save returned error: %v", err)
	}

	if view.Provider != domain.LLMProviderOpenAICompatible {
		t.Fatalf("expected provider %q, got %q", domain.LLMProviderOpenAICompatible, view.Provider)
	}
	if view.BaseURL != "https://example.com/v1" {
		t.Fatalf("expected normalized base URL, got %q", view.BaseURL)
	}
	if !view.APIKeyConfigured {
		t.Fatal("expected API key to be marked as configured")
	}
	if got := view.AgentProfiles[domain.SpecialistAgentFinance].Model; got != "grok-3-finance" {
		t.Fatalf("expected finance agent model to be returned, got %q", got)
	}

	content, err := os.ReadFile(configFile)
	if err != nil {
		t.Fatalf("failed to read saved config file: %v", err)
	}
	if !strings.Contains(string(content), "secret-key") {
		t.Fatal("expected saved file to include the API key")
	}
	if !strings.Contains(string(content), "finance-key") {
		t.Fatal("expected saved file to include agent profile access key")
	}
}

func TestLLMSettingsManagerListModelsUsesStoredAPIKey(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/models" {
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer saved-key" {
			t.Fatalf("expected Authorization header to use saved key, got %q", got)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":[{"id":"model-z"},{"id":"model-a"}]}`))
	}))
	defer server.Close()

	manager, err := NewLLMSettingsManager(context.Background(), Config{
		LLMProvider:   domain.LLMProviderRulebased,
		LLMTimeout:    5 * time.Second,
		LLMConfigFile: filepath.Join(t.TempDir(), "llm-settings.json"),
	}, observability.NewLogger(), retriever.NewLibrary(), &stubPromptSettingsReader{})
	if err != nil {
		t.Fatalf("NewLLMSettingsManager returned error: %v", err)
	}

	if _, err := manager.Save(context.Background(), domain.LLMSettingsInput{
		Provider: domain.LLMProviderOpenAICompatible,
		BaseURL:  server.URL,
		APIKey:   "saved-key",
		Model:    "model-a",
	}); err != nil {
		t.Fatalf("Save returned error: %v", err)
	}

	items, err := manager.ListModels(context.Background(), domain.LLMSettingsInput{
		Provider:           domain.LLMProviderOpenAICompatible,
		BaseURL:            server.URL,
		KeepExistingAPIKey: true,
	})
	if err != nil {
		t.Fatalf("ListModels returned error: %v", err)
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}
	if items[0].ID != "model-a" || items[1].ID != "model-z" {
		t.Fatalf("expected sorted models, got %#v", items)
	}
}

func TestLLMSettingsManagerCanDisableExternalLLMAndClearAPIKey(t *testing.T) {
	configFile := filepath.Join(t.TempDir(), "llm-settings.json")
	manager, err := NewLLMSettingsManager(context.Background(), Config{
		LLMProvider:   domain.LLMProviderRulebased,
		LLMTimeout:    5 * time.Second,
		LLMConfigFile: configFile,
	}, observability.NewLogger(), retriever.NewLibrary(), &stubPromptSettingsReader{})
	if err != nil {
		t.Fatalf("NewLLMSettingsManager returned error: %v", err)
	}

	if _, err := manager.Save(context.Background(), domain.LLMSettingsInput{
		Provider: domain.LLMProviderOpenAICompatible,
		BaseURL:  "https://example.com/v1",
		APIKey:   "secret-key",
		Model:    "gpt-test",
	}); err != nil {
		t.Fatalf("Save returned error: %v", err)
	}

	view, err := manager.Save(context.Background(), domain.LLMSettingsInput{
		Provider:    domain.LLMProviderRulebased,
		BaseURL:     "https://example.com/v1",
		Model:       "",
		ClearAPIKey: true,
	})
	if err != nil {
		t.Fatalf("Save returned error: %v", err)
	}

	if view.Provider != domain.LLMProviderRulebased {
		t.Fatalf("expected provider %q, got %q", domain.LLMProviderRulebased, view.Provider)
	}
	if view.APIKeyConfigured {
		t.Fatal("expected API key to be cleared")
	}

	content, err := os.ReadFile(configFile)
	if err != nil {
		t.Fatalf("failed to read saved config file: %v", err)
	}
	if strings.Contains(string(content), "secret-key") {
		t.Fatal("expected saved file to no longer include the API key")
	}
}

func TestLLMSettingsManagerSaveAllowsFullPerAgentCoverageWithoutDefaultModel(t *testing.T) {
	configFile := filepath.Join(t.TempDir(), "llm-settings.json")
	manager, err := NewLLMSettingsManager(context.Background(), Config{
		LLMProvider:   domain.LLMProviderRulebased,
		LLMTimeout:    5 * time.Second,
		LLMConfigFile: configFile,
	}, observability.NewLogger(), retriever.NewLibrary(), &stubPromptSettingsReader{})
	if err != nil {
		t.Fatalf("NewLLMSettingsManager returned error: %v", err)
	}

	view, err := manager.Save(context.Background(), domain.LLMSettingsInput{
		Provider: domain.LLMProviderRulebased,
		BaseURL:  "https://example.com/v1",
		AgentProfiles: map[domain.SpecialistAgent]domain.LLMProfileInput{
			domain.SpecialistAgentLegal: {
				Provider: domain.LLMProviderOpenAICompatible,
				BaseURL:  "https://legal.example/v1",
				APIKey:   "legal-key",
				Model:    "gpt-legal",
			},
			domain.SpecialistAgentFinance: {
				Provider: domain.LLMProviderOpenAICompatible,
				BaseURL:  "https://finance.example/v1",
				APIKey:   "finance-key",
				Model:    "grok-finance",
			},
			domain.SpecialistAgentBiz: {
				Provider: domain.LLMProviderOpenAICompatible,
				BaseURL:  "https://business.example/v1",
				APIKey:   "business-key",
				Model:    "claude-business",
			},
		},
	})
	if err != nil {
		t.Fatalf("Save returned error: %v", err)
	}

	if view.Model != "" {
		t.Fatalf("expected default model to remain empty, got %q", view.Model)
	}
	if got := view.AgentProfiles[domain.SpecialistAgentBiz].Model; got != "claude-business" {
		t.Fatalf("expected business override to persist, got %q", got)
	}
}

func TestLLMSettingsManagerListModelsUsesAgentProfileAPIKey(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer finance-key" {
			t.Fatalf("expected Authorization header to use finance key, got %q", got)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":[{"id":"finance-a"},{"id":"finance-b"}]}`))
	}))
	defer server.Close()

	manager, err := NewLLMSettingsManager(context.Background(), Config{
		LLMProvider:   domain.LLMProviderRulebased,
		LLMTimeout:    5 * time.Second,
		LLMConfigFile: filepath.Join(t.TempDir(), "llm-settings.json"),
	}, observability.NewLogger(), retriever.NewLibrary(), &stubPromptSettingsReader{})
	if err != nil {
		t.Fatalf("NewLLMSettingsManager returned error: %v", err)
	}

	if _, err := manager.Save(context.Background(), domain.LLMSettingsInput{
		Provider: domain.LLMProviderRulebased,
		AgentProfiles: map[domain.SpecialistAgent]domain.LLMProfileInput{
			domain.SpecialistAgentFinance: {
				Provider: domain.LLMProviderOpenAICompatible,
				BaseURL:  server.URL,
				APIKey:   "finance-key",
				Model:    "finance-a",
			},
		},
	}); err != nil {
		t.Fatalf("Save returned error: %v", err)
	}

	items, err := manager.ListModels(context.Background(), domain.LLMSettingsInput{
		TargetAgent: domain.SpecialistAgentFinance,
		AgentProfiles: map[domain.SpecialistAgent]domain.LLMProfileInput{
			domain.SpecialistAgentFinance: {
				Provider:           domain.LLMProviderOpenAICompatible,
				BaseURL:            server.URL,
				KeepExistingAPIKey: true,
				Model:              "finance-a",
			},
		},
	})
	if err != nil {
		t.Fatalf("ListModels returned error: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}
}

func TestLLMSettingsManagerCurrentAndReviewUseLiveReviewer(t *testing.T) {
	manager, err := NewLLMSettingsManager(context.Background(), Config{
		LLMProvider:   domain.LLMProviderRulebased,
		LLMTimeout:    5 * time.Second,
		LLMConfigFile: filepath.Join(t.TempDir(), "llm-settings.json"),
	}, observability.NewLogger(), retriever.NewLibrary(), &stubPromptSettingsReader{})
	if err != nil {
		t.Fatalf("NewLLMSettingsManager returned error: %v", err)
	}

	current, err := manager.Current(context.Background())
	if err != nil {
		t.Fatalf("Current returned error: %v", err)
	}
	if current.Provider != domain.LLMProviderRulebased {
		t.Fatalf("expected rulebased provider, got %q", current.Provider)
	}

	finding, err := manager.Review(context.Background(), &domain.ContractReviewTask{
		OriginalText: "付款方式为一次性全款。",
	}, domain.SpecialistAgentFinance)
	if err != nil {
		t.Fatalf("Review returned error: %v", err)
	}
	if len(finding.RiskItems) == 0 {
		t.Fatal("expected live reviewer to return finance findings")
	}
}

func TestReadAndWriteLLMSettingsFileHelpers(t *testing.T) {
	path := filepath.Join(t.TempDir(), "llm-settings.json")

	if _, ok, err := readLLMSettingsFile(path); err != nil || ok {
		t.Fatalf("expected missing file to return ok=false, got ok=%t err=%v", ok, err)
	}

	if err := writeLLMSettingsFile(path, domain.LLMSettings{
		Provider: domain.LLMProviderOpenAICompatible,
		BaseURL:  "https://example.com/v1",
		APIKey:   "secret",
		Model:    "gpt-test",
		AgentProfiles: map[domain.SpecialistAgent]domain.LLMProfile{
			domain.SpecialistAgentLegal: {
				Provider: domain.LLMProviderOpenAICompatible,
				BaseURL:  "https://legal.example/v1",
				APIKey:   "legal-key",
				Model:    "gpt-legal",
			},
		},
	}); err != nil {
		t.Fatalf("writeLLMSettingsFile returned error: %v", err)
	}

	settings, ok, err := readLLMSettingsFile(path)
	if err != nil || !ok {
		t.Fatalf("expected persisted settings, got ok=%t err=%v", ok, err)
	}
	if settings.Model != "gpt-test" {
		t.Fatalf("expected stored model gpt-test, got %q", settings.Model)
	}
	if got := settings.AgentProfiles[domain.SpecialistAgentLegal].Model; got != "gpt-legal" {
		t.Fatalf("expected stored legal profile model, got %q", got)
	}
}
