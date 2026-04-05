package http

import (
	"context"
	"encoding/json"
	stdhttp "net/http"
	"testing"

	"github.com/cloudwego/hertz/pkg/common/ut"

	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/domain"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/observability"
)

type stubLLMSettingsService struct {
	current   domain.LLMSettingsView
	saved     domain.LLMSettingsView
	models    []domain.LLMModelOption
	lastInput domain.LLMSettingsInput
}

type stubPromptSettingsService struct {
	current   domain.PromptSettings
	saved     domain.PromptSettings
	lastInput domain.PromptSettingsInput
}

type stubRetrieverSettingsService struct {
	current     domain.RetrieverSettingsView
	saved       domain.RetrieverSettingsView
	lastInput   domain.RetrieverSettingsInput
	diagnostics domain.RetrieverDiagnosticsView
	probe       domain.RetrieverProbeView
	models      []domain.RetrieverOption
	collections []domain.RetrieverOption
}

func (s *stubLLMSettingsService) Current(context.Context) (domain.LLMSettingsView, error) {
	return s.current, nil
}

func (s *stubLLMSettingsService) Save(_ context.Context, input domain.LLMSettingsInput) (domain.LLMSettingsView, error) {
	s.lastInput = input
	return s.saved, nil
}

func (s *stubLLMSettingsService) ListModels(_ context.Context, input domain.LLMSettingsInput) ([]domain.LLMModelOption, error) {
	s.lastInput = input
	return s.models, nil
}

func (s *stubPromptSettingsService) Current(context.Context) (domain.PromptSettings, error) {
	return s.current, nil
}

func (s *stubPromptSettingsService) Save(_ context.Context, input domain.PromptSettingsInput) (domain.PromptSettings, error) {
	s.lastInput = input
	return s.saved, nil
}

func (s *stubRetrieverSettingsService) Current(context.Context) (domain.RetrieverSettingsView, error) {
	return s.current, nil
}

func (s *stubRetrieverSettingsService) Save(_ context.Context, input domain.RetrieverSettingsInput) (domain.RetrieverSettingsView, error) {
	s.lastInput = input
	return s.saved, nil
}

func (s *stubRetrieverSettingsService) TestConnection(_ context.Context, input domain.RetrieverSettingsInput) (domain.RetrieverDiagnosticsView, error) {
	s.lastInput = input
	return s.diagnostics, nil
}

func (s *stubRetrieverSettingsService) SuggestDefaults(_ context.Context, input domain.RetrieverSettingsInput) (domain.RetrieverProbeView, error) {
	s.lastInput = input
	return s.probe, nil
}

func (s *stubRetrieverSettingsService) ListEmbeddingModels(_ context.Context, input domain.RetrieverSettingsInput) ([]domain.RetrieverOption, error) {
	s.lastInput = input
	return s.models, nil
}

func (s *stubRetrieverSettingsService) ListQdrantCollections(_ context.Context, input domain.RetrieverSettingsInput) ([]domain.RetrieverOption, error) {
	s.lastInput = input
	return s.collections, nil
}

func TestHandleGetLLMSettingsReturnsCurrentSettings(t *testing.T) {
	handler := NewHandler(observability.NewLogger(), nil, nil, nil, &stubLLMSettingsService{
		current: domain.LLMSettingsView{
			Provider:         domain.LLMProviderOpenAICompatible,
			BaseURL:          "https://example.com/v1",
			Model:            "gpt-test",
			APIKeyConfigured: true,
		},
	}, nil, nil, AuthConfig{})

	resp := performRequest(t, handler.Routes(), stdhttp.MethodGet, "/v1/admin/settings/llm", "")
	if resp.StatusCode() != stdhttp.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode())
	}

	var response struct {
		Message string                 `json:"message"`
		Data    domain.LLMSettingsView `json:"data"`
	}
	if err := json.Unmarshal(resp.Body(), &response); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if response.Data.Model != "gpt-test" {
		t.Fatalf("expected model gpt-test, got %q", response.Data.Model)
	}
}

func TestHandleSaveLLMSettingsPassesAPIKeyFlags(t *testing.T) {
	service := &stubLLMSettingsService{
		saved: domain.LLMSettingsView{
			Provider:         domain.LLMProviderOpenAICompatible,
			BaseURL:          "https://example.com/v1",
			Model:            "gpt-test",
			APIKeyConfigured: true,
		},
	}
	handler := NewHandler(observability.NewLogger(), nil, nil, nil, service, nil, nil, AuthConfig{})

	resp := performRequest(t, handler.Routes(), stdhttp.MethodPut, "/v1/admin/settings/llm", `{
		"provider":"openai_compatible",
		"base_url":"https://example.com/v1",
		"model":"gpt-test",
		"keep_existing_api_key":true
	}`, ut.Header{Key: "Content-Type", Value: "application/json"})

	if resp.StatusCode() != stdhttp.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode())
	}
	if !service.lastInput.KeepExistingAPIKey {
		t.Fatal("expected keep_existing_api_key to be forwarded")
	}
}

func TestHandleSaveLLMSettingsPassesClearAPIKeyFlag(t *testing.T) {
	service := &stubLLMSettingsService{
		saved: domain.LLMSettingsView{
			Provider:         domain.LLMProviderRulebased,
			BaseURL:          "https://api.openai.com/v1",
			Model:            "",
			APIKeyConfigured: false,
		},
	}
	handler := NewHandler(observability.NewLogger(), nil, nil, nil, service, nil, nil, AuthConfig{})

	resp := performRequest(t, handler.Routes(), stdhttp.MethodPut, "/v1/admin/settings/llm", `{
		"provider":"rulebased",
		"base_url":"https://api.openai.com/v1",
		"model":"",
		"clear_api_key":true
	}`, ut.Header{Key: "Content-Type", Value: "application/json"})

	if resp.StatusCode() != stdhttp.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode())
	}
	if !service.lastInput.ClearAPIKey {
		t.Fatal("expected clear_api_key to be forwarded")
	}
}

func TestHandleListLLMModelsReturnsOptions(t *testing.T) {
	handler := NewHandler(observability.NewLogger(), nil, nil, nil, &stubLLMSettingsService{
		models: []domain.LLMModelOption{{ID: "gpt-4.1"}, {ID: "gpt-4o-mini"}},
	}, nil, nil, AuthConfig{})

	resp := performRequest(t, handler.Routes(), stdhttp.MethodPost, "/v1/admin/settings/llm/models", `{
		"provider":"openai_compatible",
		"base_url":"https://example.com/v1",
		"keep_existing_api_key":true
	}`, ut.Header{Key: "Content-Type", Value: "application/json"})

	if resp.StatusCode() != stdhttp.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode())
	}

	var response struct {
		Message string `json:"message"`
		Data    struct {
			Items []domain.LLMModelOption `json:"items"`
			Count int                     `json:"count"`
		} `json:"data"`
	}
	if err := json.Unmarshal(resp.Body(), &response); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if response.Data.Count != 2 {
		t.Fatalf("expected count 2, got %d", response.Data.Count)
	}
}
