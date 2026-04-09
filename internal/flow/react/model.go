package react

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"time"

	openaimodel "github.com/cloudwego/eino-ext/components/model/openai"
	"github.com/cloudwego/eino/components/model"

	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/domain"
)

type OpenAICompatibleConfig struct {
	BaseURL string
	APIKey  string
	Model   string
	Timeout time.Duration
}

func NewOpenAICompatibleModel(ctx context.Context, cfg OpenAICompatibleConfig) (model.ToolCallingChatModel, error) {
	return NewToolCallingModel(ctx, domain.LLMProfile{
		Provider: domain.LLMProviderOpenAICompatible,
		BaseURL:  cfg.BaseURL,
		APIKey:   cfg.APIKey,
		Model:    cfg.Model,
	}, cfg.Timeout)
}

func NewToolCallingModel(ctx context.Context, profile domain.LLMProfile, timeout time.Duration) (model.ToolCallingChatModel, error) {
	normalized := domain.NormalizeLLMProfile(profile)
	switch domain.NormalizeLLMProvider(normalized.Provider) {
	case domain.LLMProviderOpenAICompatible:
		return newOpenAICompatibleModel(ctx, normalized, timeout)
	case domain.LLMProviderXAI:
		return newXAIModel(ctx, normalized, timeout)
	case domain.LLMProviderAnthropic, domain.LLMProviderGemini:
		return newNativeToolCallingModel(normalized, timeout)
	default:
		return nil, errors.New("unsupported llm provider")
	}
}

func ListModels(ctx context.Context, profile domain.LLMProfile, timeout time.Duration) ([]domain.LLMModelOption, error) {
	normalized := domain.NormalizeLLMProfile(profile)
	switch domain.NormalizeLLMProvider(normalized.Provider) {
	case domain.LLMProviderOpenAICompatible:
		return listOpenAICompatibleModels(ctx, normalized, timeout)
	case domain.LLMProviderXAI:
		return listXAIModels(ctx, normalized, timeout)
	case domain.LLMProviderAnthropic, domain.LLMProviderGemini:
		return ListNativeModels(ctx, normalized, timeout)
	default:
		return nil, errors.New("unsupported llm provider")
	}
}

func newXAIModel(ctx context.Context, profile domain.LLMProfile, timeout time.Duration) (model.ToolCallingChatModel, error) {
	return newOpenAICompatibleModel(ctx, profile, timeout)
}

type openAIModelsResponse struct {
	Data []struct {
		ID string `json:"id"`
	} `json:"data"`
}

func listOpenAICompatibleModels(ctx context.Context, profile domain.LLMProfile, timeout time.Duration) ([]domain.LLMModelOption, error) {
	return listOpenAIStyleModels(ctx, profile, timeout)
}

func listXAIModels(ctx context.Context, profile domain.LLMProfile, timeout time.Duration) ([]domain.LLMModelOption, error) {
	return listOpenAIStyleModels(ctx, profile, timeout)
}

func listOpenAIStyleModels(ctx context.Context, profile domain.LLMProfile, timeout time.Duration) ([]domain.LLMModelOption, error) {
	endpoint := strings.TrimRight(strings.TrimSpace(profile.BaseURL), "/")
	if endpoint == "" {
		endpoint = domain.DefaultLLMBaseURLForProvider(profile.Provider)
	}
	if endpoint == "" {
		endpoint = "https://api.openai.com/v1"
	}
	clientTimeout := timeout
	if clientTimeout <= 0 {
		clientTimeout = 30 * time.Second
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint+"/models", nil)
	if err != nil {
		return nil, err
	}
	applyProviderHeaders(request, profile.Provider, profile.APIKey)

	response, err := (&http.Client{Timeout: clientTimeout}).Do(request)
	if err != nil {
		return nil, fmt.Errorf("%s暂时无法连接，请检查服务地址和网络后重试。", providerServiceLabel(profile.Provider))
	}
	defer response.Body.Close()

	body, err := io.ReadAll(io.LimitReader(response.Body, 1<<20))
	if err != nil {
		return nil, err
	}
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return nil, formatProviderAPIStatusError(profile.Provider, response.StatusCode, body)
	}

	var parsed openAIModelsResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, err
	}

	options := make([]domain.LLMModelOption, 0, len(parsed.Data))
	for _, item := range parsed.Data {
		modelID := strings.TrimSpace(item.ID)
		if modelID == "" {
			continue
		}
		options = append(options, domain.LLMModelOption{ID: modelID})
	}
	sort.SliceStable(options, func(i, j int) bool {
		return options[i].ID < options[j].ID
	})
	return options, nil
}

func newOpenAICompatibleModel(ctx context.Context, profile domain.LLMProfile, timeout time.Duration) (model.ToolCallingChatModel, error) {
	if strings.TrimSpace(profile.APIKey) == "" {
		return nil, errors.New("openai-compatible model api key is required")
	}
	if strings.TrimSpace(profile.Model) == "" {
		return nil, errors.New("openai-compatible model name is required")
	}

	if timeout <= 0 {
		timeout = 30 * time.Second
	}

	return openaimodel.NewChatModel(ctx, &openaimodel.ChatModelConfig{
		BaseURL: profile.BaseURL,
		APIKey:  profile.APIKey,
		Model:   profile.Model,
		Timeout: timeout,
	})
}
