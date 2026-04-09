package react

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/cloudwego/eino/schema"

	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/domain"
)

func TestAnthropicToolCallingModelGenerate(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/messages" {
			http.NotFound(w, r)
			return
		}
		if got := r.Header.Get("x-api-key"); got != "anthropic-key" {
			t.Fatalf("expected anthropic key header, got %q", got)
		}
		if got := r.Header.Get("anthropic-version"); got != anthropicVersion {
			t.Fatalf("expected anthropic version header, got %q", got)
		}

		var request anthropicRequest
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Fatalf("decode request: %v", err)
		}
		if len(request.Tools) != 1 || request.Tools[0].Name != "lookup_evidence" {
			t.Fatalf("expected anthropic tools to be forwarded, got %#v", request.Tools)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"content": [
				{"type":"text","text":"先查证据。"},
				{"type":"tool_use","id":"call_1","name":"lookup_evidence","input":{"topic":"付款节点"}}
			]
		}`))
	}))
	defer server.Close()

	model, err := NewToolCallingModel(context.Background(), domain.LLMProfile{
		Provider: domain.LLMProviderAnthropic,
		BaseURL:  server.URL,
		APIKey:   "anthropic-key",
		Model:    "claude-sonnet-test",
	}, 5*time.Second)
	if err != nil {
		t.Fatalf("NewToolCallingModel returned error: %v", err)
	}

	withTools, err := model.WithTools([]*schema.ToolInfo{
		{
			Name: "lookup_evidence",
			Desc: "Look up supporting evidence",
			ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{
				"topic": {Type: schema.String, Required: true},
			}),
		},
	})
	if err != nil {
		t.Fatalf("WithTools returned error: %v", err)
	}

	message, err := withTools.Generate(context.Background(), []*schema.Message{
		schema.SystemMessage("You are a finance specialist."),
		schema.UserMessage("请检查付款安排。"),
	})
	if err != nil {
		t.Fatalf("Generate returned error: %v", err)
	}
	if message == nil || len(message.ToolCalls) != 1 {
		t.Fatalf("expected one tool call, got %#v", message)
	}
	if message.ToolCalls[0].Function.Name != "lookup_evidence" {
		t.Fatalf("expected anthropic tool call name, got %#v", message.ToolCalls[0])
	}
	if !strings.Contains(message.ToolCalls[0].Function.Arguments, "付款节点") {
		t.Fatalf("expected anthropic tool call arguments, got %q", message.ToolCalls[0].Function.Arguments)
	}
}

func TestGeminiToolCallingModelGenerate(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/models/gemini-test:generateContent") {
			http.NotFound(w, r)
			return
		}
		if got := r.Header.Get("x-goog-api-key"); got != "gemini-key" {
			t.Fatalf("expected gemini key header, got %q", got)
		}

		var request geminiGenerateRequest
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Fatalf("decode request: %v", err)
		}
		if request.SystemInstruction == nil || len(request.Tools) != 1 {
			t.Fatalf("expected gemini request to include system instruction and tools, got %#v", request)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"candidates": [{
				"content": {
					"role": "model",
					"parts": [
						{"text":"需要先读取知识依据。"},
						{"functionCall":{"id":"call_2","name":"knowledge_lookup","args":{"topic":"争议解决"}}}
					]
				}
			}]
		}`))
	}))
	defer server.Close()

	model, err := NewToolCallingModel(context.Background(), domain.LLMProfile{
		Provider: domain.LLMProviderGemini,
		BaseURL:  server.URL,
		APIKey:   "gemini-key",
		Model:    "gemini-test",
	}, 5*time.Second)
	if err != nil {
		t.Fatalf("NewToolCallingModel returned error: %v", err)
	}

	withTools, err := model.WithTools([]*schema.ToolInfo{
		{
			Name: "knowledge_lookup",
			Desc: "Read supporting knowledge",
			ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{
				"topic": {Type: schema.String, Required: true},
			}),
		},
	})
	if err != nil {
		t.Fatalf("WithTools returned error: %v", err)
	}

	message, err := withTools.Generate(context.Background(), []*schema.Message{
		schema.SystemMessage("You are a legal specialist."),
		schema.UserMessage("请检查争议解决条款。"),
	})
	if err != nil {
		t.Fatalf("Generate returned error: %v", err)
	}
	if message == nil || len(message.ToolCalls) != 1 {
		t.Fatalf("expected one tool call, got %#v", message)
	}
	if message.ToolCalls[0].ID != "call_2" {
		t.Fatalf("expected gemini tool call id, got %#v", message.ToolCalls[0])
	}
}

func TestListNativeModelsSupportsAnthropicAndGemini(t *testing.T) {
	anthropicServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/models" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":[{"id":"claude-sonnet"},{"id":"claude-haiku"}]}`))
	}))
	defer anthropicServer.Close()

	anthropicModels, err := ListNativeModels(context.Background(), domain.LLMProfile{
		Provider: domain.LLMProviderAnthropic,
		BaseURL:  anthropicServer.URL,
		APIKey:   "anthropic-key",
	}, 5*time.Second)
	if err != nil {
		t.Fatalf("ListNativeModels(anthropic) returned error: %v", err)
	}
	if len(anthropicModels) != 2 {
		t.Fatalf("expected 2 anthropic models, got %#v", anthropicModels)
	}

	geminiServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/models" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"models": [
				{"name":"models/gemini-2.5-pro","supportedGenerationMethods":["generateContent"]},
				{"name":"models/embedding-only","supportedGenerationMethods":["embedContent"]}
			]
		}`))
	}))
	defer geminiServer.Close()

	geminiModels, err := ListNativeModels(context.Background(), domain.LLMProfile{
		Provider: domain.LLMProviderGemini,
		BaseURL:  geminiServer.URL,
		APIKey:   "gemini-key",
	}, 5*time.Second)
	if err != nil {
		t.Fatalf("ListNativeModels(gemini) returned error: %v", err)
	}
	if len(geminiModels) != 1 || geminiModels[0].ID != "gemini-2.5-pro" {
		t.Fatalf("expected filtered gemini model list, got %#v", geminiModels)
	}
}

func TestXAIToolCallingModelGenerateAndListModels(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/models":
			if got := r.Header.Get("Authorization"); got != "Bearer xai-key" {
				t.Fatalf("expected xai bearer token, got %q", got)
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"data":[{"id":"grok-4-fast"},{"id":"grok-4"}]}`))
		case "/chat/completions":
			if got := r.Header.Get("Authorization"); got != "Bearer xai-key" {
				t.Fatalf("expected xai bearer token, got %q", got)
			}
			var request struct {
				Model string `json:"model"`
			}
			if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
				t.Fatalf("decode request: %v", err)
			}
			if request.Model != "grok-4-fast" {
				t.Fatalf("expected xai model to be forwarded, got %q", request.Model)
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{
				"choices": [{
					"message": {
						"role": "assistant",
						"content": "xAI 已完成审查。"
					}
				}]
			}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	models, err := ListModels(context.Background(), domain.LLMProfile{
		Provider: domain.LLMProviderXAI,
		BaseURL:  server.URL,
		APIKey:   "xai-key",
	}, 5*time.Second)
	if err != nil {
		t.Fatalf("ListModels(xai) returned error: %v", err)
	}
	if len(models) != 2 || models[0].ID != "grok-4" || models[1].ID != "grok-4-fast" {
		t.Fatalf("expected sorted xai models, got %#v", models)
	}

	model, err := NewToolCallingModel(context.Background(), domain.LLMProfile{
		Provider: domain.LLMProviderXAI,
		BaseURL:  server.URL,
		APIKey:   "xai-key",
		Model:    "grok-4-fast",
	}, 5*time.Second)
	if err != nil {
		t.Fatalf("NewToolCallingModel(xai) returned error: %v", err)
	}

	message, err := model.Generate(context.Background(), []*schema.Message{
		schema.SystemMessage("You are a business specialist."),
		schema.UserMessage("请总结商务风险。"),
	})
	if err != nil {
		t.Fatalf("Generate(xai) returned error: %v", err)
	}
	if message == nil || message.Content != "xAI 已完成审查。" {
		t.Fatalf("expected xai response content, got %#v", message)
	}
}

func TestListModelsFormatsProviderSpecificErrors(t *testing.T) {
	anthropicServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"type":"error","error":{"type":"authentication_error","message":"invalid x-api-key"}}`))
	}))
	defer anthropicServer.Close()

	_, err := ListModels(context.Background(), domain.LLMProfile{
		Provider: domain.LLMProviderAnthropic,
		BaseURL:  anthropicServer.URL,
		APIKey:   "bad-key",
	}, 5*time.Second)
	if err == nil || !strings.Contains(err.Error(), "Anthropic 服务返回错误：invalid x-api-key") {
		t.Fatalf("expected anthropic error copy, got %v", err)
	}

	geminiServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"error":{"code":400,"message":"API key not valid. Please pass a valid API key.","status":"INVALID_ARGUMENT"}}`))
	}))
	defer geminiServer.Close()

	_, err = ListModels(context.Background(), domain.LLMProfile{
		Provider: domain.LLMProviderGemini,
		BaseURL:  geminiServer.URL,
		APIKey:   "bad-key",
	}, 5*time.Second)
	if err == nil || !strings.Contains(err.Error(), "Gemini 服务返回错误：API key not valid. Please pass a valid API key.") {
		t.Fatalf("expected gemini error copy, got %v", err)
	}

	xaiServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = w.Write([]byte(`{"error":{"message":"Rate limit exceeded"}}`))
	}))
	defer xaiServer.Close()

	_, err = ListModels(context.Background(), domain.LLMProfile{
		Provider: domain.LLMProviderXAI,
		BaseURL:  xaiServer.URL,
		APIKey:   "xai-key",
	}, 5*time.Second)
	if err == nil || !strings.Contains(err.Error(), "xAI 服务返回错误：Rate limit exceeded") {
		t.Fatalf("expected xai error copy, got %v", err)
	}
}
