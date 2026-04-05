package app

import (
	"context"
	"errors"
	"strings"

	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/domain"
	openaireviewer "gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/infrastructure/model/openai"
	rulebasedmodel "gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/infrastructure/model/rulebased"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/observability"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/ports"
)

func buildSpecialistReviewer(_ context.Context, cfg Config, logger *observability.Logger, store ports.KnowledgeStore, prompts openaireviewer.PromptSettingsReader) (ports.SpecialistReviewer, error) {
	switch domain.NormalizeLLMProvider(cfg.LLMProvider) {
	case domain.LLMProviderRulebased:
		logger.Info("reviewer.specialist", "backend", "rulebased")
		return rulebasedmodel.NewReviewer(store, store), nil
	case domain.LLMProviderOpenAICompatible:
		if strings.TrimSpace(cfg.LLMAPIKey) == "" {
			return nil, errors.New("启用外部模型前，请先填写访问密钥。")
		}
		if strings.TrimSpace(cfg.LLMModel) == "" {
			return nil, errors.New("启用外部模型前，请先选择模型。")
		}

		fallback := rulebasedmodel.NewReviewer(store, store)
		reviewer := openaireviewer.NewReviewer(openaireviewer.Config{
			BaseURL:                  cfg.LLMBaseURL,
			APIKey:                   cfg.LLMAPIKey,
			Model:                    cfg.LLMModel,
			Timeout:                  cfg.LLMTimeout,
			Clauses:                  store,
			Precedents:               store,
			Prompts:                  prompts,
			Fallback:                 fallback,
			RetryMaxAttempts:         cfg.LLMRetryMaxAttempts,
			RetryBaseDelay:           cfg.LLMRetryBaseDelay,
			RetryMaxDelay:            cfg.LLMRetryMaxDelay,
			RequestsPerSecond:        cfg.LLMRequestsPerSecond,
			ExternalReferenceBaseURL: cfg.ExternalReferenceBaseURL,
			ExternalReferenceTimeout: cfg.ExternalReferenceTimeout,
		})
		logger.Info("reviewer.specialist", "backend", "openai_compatible", "model", cfg.LLMModel)
		return reviewer, nil
	default:
		return nil, errors.New("当前模型接入方式不受支持。")
	}
}
