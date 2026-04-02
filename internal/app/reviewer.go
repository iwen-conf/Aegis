package app

import (
	"context"
	"errors"
	"strings"

	openaireviewer "gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/infrastructure/model/openai"
	rulebasedmodel "gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/infrastructure/model/rulebased"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/observability"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/ports"
)

func buildSpecialistReviewer(_ context.Context, cfg Config, logger *observability.Logger, store ports.KnowledgeStore) (ports.SpecialistReviewer, error) {
	switch strings.TrimSpace(strings.ToLower(cfg.LLMProvider)) {
	case "", "rulebased":
		logger.Info("reviewer.specialist", "backend", "rulebased")
		return rulebasedmodel.NewReviewer(store, store), nil
	case "openai_compatible":
		if strings.TrimSpace(cfg.LLMAPIKey) == "" {
			return nil, errors.New("AEGIS_LLM_API_KEY is required when AEGIS_LLM_PROVIDER=openai_compatible")
		}
		if strings.TrimSpace(cfg.LLMModel) == "" {
			return nil, errors.New("AEGIS_LLM_MODEL is required when AEGIS_LLM_PROVIDER=openai_compatible")
		}

		reviewer := openaireviewer.NewReviewer(openaireviewer.Config{
			BaseURL:    cfg.LLMBaseURL,
			APIKey:     cfg.LLMAPIKey,
			Model:      cfg.LLMModel,
			Timeout:    cfg.LLMTimeout,
			Clauses:    store,
			Precedents: store,
		})
		logger.Info("reviewer.specialist", "backend", "openai_compatible", "model", cfg.LLMModel)
		return reviewer, nil
	default:
		return nil, errors.New("AEGIS_LLM_PROVIDER is invalid, supported values are rulebased and openai_compatible")
	}
}
