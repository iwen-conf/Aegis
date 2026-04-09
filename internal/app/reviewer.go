package app

import (
	"context"

	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/domain"
	openaireviewer "gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/infrastructure/model/openai"
	rulebasedmodel "gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/infrastructure/model/rulebased"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/observability"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/ports"
)

func buildSpecialistReviewer(_ context.Context, cfg Config, logger *observability.Logger, store ports.KnowledgeStore, prompts openaireviewer.PromptSettingsReader) (ports.SpecialistReviewer, error) {
	defaultProfile := domain.LLMProfile{
		Provider: cfg.LLMProvider,
		BaseURL:  cfg.LLMBaseURL,
		APIKey:   cfg.LLMAPIKey,
		Model:    cfg.LLMModel,
	}

	rulebased := rulebasedmodel.NewReviewer(store, store)
	if !domain.HasAnyExternalLLMProfile(defaultProfile, cfg.LLMAgentProfiles) {
		logger.Info("reviewer.specialist", "backend", "rulebased")
		return rulebased, nil
	}

	reviewer := openaireviewer.NewReviewer(openaireviewer.Config{
		DefaultProfile:           defaultProfile,
		AgentProfiles:            cfg.LLMAgentProfiles,
		Timeout:                  cfg.LLMTimeout,
		Clauses:                  store,
		Precedents:               store,
		Prompts:                  prompts,
		Fallback:                 rulebased,
		RetryMaxAttempts:         cfg.LLMRetryMaxAttempts,
		RetryBaseDelay:           cfg.LLMRetryBaseDelay,
		RetryMaxDelay:            cfg.LLMRetryMaxDelay,
		RequestsPerSecond:        cfg.LLMRequestsPerSecond,
		ExternalReferenceBaseURL: cfg.ExternalReferenceBaseURL,
		ExternalReferenceTimeout: cfg.ExternalReferenceTimeout,
	})
	logger.Info("reviewer.specialist", "backend", "mixed", "default_provider", defaultProfile.Provider, "agent_profile_count", len(cfg.LLMAgentProfiles))
	return reviewer, nil
}
