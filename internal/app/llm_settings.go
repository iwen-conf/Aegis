package app

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/domain"
	flowreact "gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/flow/react"
	arbitermodel "gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/infrastructure/model/arbitration"
	openaireviewer "gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/infrastructure/model/openai"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/observability"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/ports"
)

type LLMSettingsManager struct {
	mu         sync.RWMutex
	baseConfig Config
	logger     *observability.Logger
	store      ports.KnowledgeStore
	prompts    openaireviewer.PromptSettingsReader
	configFile string
	settings   domain.LLMSettings
	reviewer   ports.SpecialistReviewer
	arbiter    ports.FindingArbiter
}

type persistedLLMProfile struct {
	Provider string `json:"provider"`
	BaseURL  string `json:"base_url"`
	APIKey   string `json:"api_key"`
	Model    string `json:"model"`
}

type persistedLLMSettings struct {
	Provider           string                                         `json:"provider"`
	BaseURL            string                                         `json:"base_url"`
	APIKey             string                                         `json:"api_key"`
	Model              string                                         `json:"model"`
	AgentProfiles      map[domain.SpecialistAgent]persistedLLMProfile `json:"agent_profiles,omitempty"`
	ArbitrationProfile *persistedLLMProfile                           `json:"arbitration_profile,omitempty"`
	LegacyAgentModels  map[domain.SpecialistAgent]string              `json:"agent_models,omitempty"`
}

func NewLLMSettingsManager(ctx context.Context, cfg Config, logger *observability.Logger, store ports.KnowledgeStore, prompts openaireviewer.PromptSettingsReader) (*LLMSettingsManager, error) {
	initialSettings := normalizeLLMSettings(domain.LLMSettings{
		Provider:           cfg.LLMProvider,
		BaseURL:            cfg.LLMBaseURL,
		APIKey:             cfg.LLMAPIKey,
		Model:              cfg.LLMModel,
		AgentProfiles:      cfg.LLMAgentProfiles,
		ArbitrationProfile: cfg.ArbitrationProfile,
	})

	if persistedSettings, ok, err := readLLMSettingsFile(cfg.LLMConfigFile); err != nil {
		return nil, err
	} else if ok {
		initialSettings = normalizeLLMSettings(persistedSettings)
	}

	if err := validateLLMSettings(initialSettings); err != nil {
		return nil, err
	}

	reviewer, err := buildSpecialistReviewer(ctx, configWithLLMSettings(cfg, initialSettings), logger, store, prompts)
	if err != nil {
		return nil, err
	}
	arbiter := buildFindingArbiter(configWithLLMSettings(cfg, initialSettings), prompts)

	return &LLMSettingsManager{
		baseConfig: cfg,
		logger:     logger,
		store:      store,
		prompts:    prompts,
		configFile: cfg.LLMConfigFile,
		settings:   initialSettings,
		reviewer:   reviewer,
		arbiter:    arbiter,
	}, nil
}

func (m *LLMSettingsManager) Review(ctx context.Context, task *domain.ContractReviewTask, agent domain.SpecialistAgent) (domain.SpecialistFinding, error) {
	m.mu.RLock()
	reviewer := m.reviewer
	m.mu.RUnlock()

	if reviewer == nil {
		return domain.SpecialistFinding{}, errors.New("当前模型能力暂时不可用，请稍后重试。")
	}

	return reviewer.Review(ctx, task, agent)
}

func (m *LLMSettingsManager) Arbitrate(ctx context.Context, task *domain.ContractReviewTask, findings []domain.SpecialistFinding) (domain.ArbitrationResult, error) {
	m.mu.RLock()
	arbiter := m.arbiter
	m.mu.RUnlock()

	if arbiter == nil {
		return domain.ArbitrationResult{}, nil
	}

	return arbiter.Arbitrate(ctx, task, findings)
}

func (m *LLMSettingsManager) Current(_ context.Context) (domain.LLMSettingsView, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	return llmSettingsView(m.settings), nil
}

func (m *LLMSettingsManager) Save(ctx context.Context, input domain.LLMSettingsInput) (domain.LLMSettingsView, error) {
	m.mu.RLock()
	current := m.settings
	baseConfig := m.baseConfig
	m.mu.RUnlock()

	nextSettings := resolveLLMSettings(current, input)
	if err := validateLLMSettings(nextSettings); err != nil {
		return domain.LLMSettingsView{}, err
	}

	reviewer, err := buildSpecialistReviewer(ctx, configWithLLMSettings(baseConfig, nextSettings), m.logger, m.store, m.prompts)
	if err != nil {
		return domain.LLMSettingsView{}, err
	}
	arbiter := buildFindingArbiter(configWithLLMSettings(baseConfig, nextSettings), m.prompts)

	if err := writeLLMSettingsFile(m.configFile, nextSettings); err != nil {
		return domain.LLMSettingsView{}, err
	}

	m.mu.Lock()
	m.settings = nextSettings
	m.reviewer = reviewer
	m.arbiter = arbiter
	m.mu.Unlock()

	m.logger.Info(
		"settings.llm_updated",
		"provider", nextSettings.Provider,
		"model", nextSettings.Model,
		"agent_profile_count", len(nextSettings.AgentProfiles),
		"has_arbitration_profile", nextSettings.ArbitrationProfile != nil,
	)
	return llmSettingsView(nextSettings), nil
}

func buildFindingArbiter(cfg Config, prompts arbitermodel.PromptSettingsReader) ports.FindingArbiter {
	profile, ok := domain.ResolveArbitrationProfile(cfg.ArbitrationProfile, domain.LLMProfile{
		Provider: cfg.LLMProvider,
		BaseURL:  cfg.LLMBaseURL,
		APIKey:   cfg.LLMAPIKey,
		Model:    cfg.LLMModel,
	}, cfg.LLMAgentProfiles)
	if !ok {
		return nil
	}

	return arbitermodel.NewArbiter(arbitermodel.Config{
		Profile: profile,
		Timeout: cfg.LLMTimeout,
		Prompts: prompts,
	})
}

func (m *LLMSettingsManager) ListModels(ctx context.Context, input domain.LLMSettingsInput) ([]domain.LLMModelOption, error) {
	m.mu.RLock()
	current := m.settings
	timeout := m.baseConfig.LLMTimeout
	m.mu.RUnlock()

	settings := resolveLLMSettings(current, input)
	profile, err := resolveModelListProfile(settings, input.TargetAgent, input.TargetProfile)
	if err != nil {
		return nil, err
	}

	if domain.NormalizeLLMProvider(profile.Provider) == domain.LLMProviderRulebased {
		return nil, errors.New("当前内置审查模式不需要读取外部模型列表。")
	}
	if strings.TrimSpace(profile.BaseURL) == "" {
		return nil, errors.New("请先补全模型服务地址，再读取模型列表。")
	}
	if strings.TrimSpace(profile.APIKey) == "" {
		return nil, errors.New("请先填写访问密钥，再读取模型列表。")
	}

	return flowreact.ListModels(ctx, profile, timeout)
}

func configWithLLMSettings(cfg Config, settings domain.LLMSettings) Config {
	next := cfg
	next.LLMProvider = settings.Provider
	next.LLMBaseURL = settings.BaseURL
	next.LLMAPIKey = settings.APIKey
	next.LLMModel = settings.Model
	next.LLMAgentProfiles = domain.NormalizeLLMAgentProfiles(settings.AgentProfiles)
	next.ArbitrationProfile = cloneLLMProfilePointer(settings.ArbitrationProfile)
	return next
}

func resolveLLMSettings(current domain.LLMSettings, input domain.LLMSettingsInput) domain.LLMSettings {
	next := domain.LLMSettings{
		AgentProfiles:      resolveLLMAgentProfiles(current.AgentProfiles, input.AgentProfiles),
		ArbitrationProfile: resolveOptionalLLMProfile(current.ArbitrationProfile, input.ArbitrationProfile),
	}

	defaultProfile := resolveLLMProfile(
		domain.LLMProfile{
			Provider: current.Provider,
			BaseURL:  current.BaseURL,
			APIKey:   current.APIKey,
			Model:    current.Model,
		},
		domain.LLMProfileInput{
			Provider:           input.Provider,
			BaseURL:            input.BaseURL,
			APIKey:             input.APIKey,
			Model:              input.Model,
			KeepExistingAPIKey: input.KeepExistingAPIKey,
			ClearAPIKey:        input.ClearAPIKey,
		},
	)
	next.Provider = defaultProfile.Provider
	next.BaseURL = defaultProfile.BaseURL
	next.APIKey = defaultProfile.APIKey
	next.Model = defaultProfile.Model

	return normalizeLLMSettings(next)
}

func resolveLLMAgentProfiles(current map[domain.SpecialistAgent]domain.LLMProfile, input map[domain.SpecialistAgent]domain.LLMProfileInput) map[domain.SpecialistAgent]domain.LLMProfile {
	if len(input) == 0 {
		return nil
	}

	next := make(map[domain.SpecialistAgent]domain.LLMProfile, len(input))
	normalizedCurrent := domain.NormalizeLLMAgentProfiles(current)
	for agent, profileInput := range input {
		next[agent] = resolveLLMProfile(normalizedCurrent[agent], profileInput)
	}

	return domain.NormalizeLLMAgentProfiles(next)
}

func resolveLLMProfile(current domain.LLMProfile, input domain.LLMProfileInput) domain.LLMProfile {
	next := domain.LLMProfile{
		Provider: input.Provider,
		BaseURL:  input.BaseURL,
		Model:    input.Model,
	}

	switch {
	case input.ClearAPIKey:
		next.APIKey = ""
	case strings.TrimSpace(input.APIKey) != "":
		next.APIKey = strings.TrimSpace(input.APIKey)
	case input.KeepExistingAPIKey:
		next.APIKey = current.APIKey
	default:
		next.APIKey = ""
	}

	return domain.NormalizeLLMProfile(next)
}

func normalizeLLMSettings(settings domain.LLMSettings) domain.LLMSettings {
	defaultProfile := domain.NormalizeLLMProfile(domain.LLMProfile{
		Provider: settings.Provider,
		BaseURL:  settings.BaseURL,
		APIKey:   settings.APIKey,
		Model:    settings.Model,
	})
	if defaultProfile.BaseURL == "" {
		if defaultBaseURL := domain.DefaultLLMBaseURLForProvider(defaultProfile.Provider); defaultBaseURL != "" {
			defaultProfile.BaseURL = defaultBaseURL
		} else {
			defaultProfile.BaseURL = defaultLLMBaseURL
		}
	}

	settings.Provider = defaultProfile.Provider
	settings.BaseURL = defaultProfile.BaseURL
	settings.APIKey = defaultProfile.APIKey
	settings.Model = defaultProfile.Model
	settings.AgentProfiles = normalizeAgentProfileBaseURLs(domain.NormalizeLLMAgentProfiles(settings.AgentProfiles))
	settings.ArbitrationProfile = normalizeOptionalLLMProfile(settings.ArbitrationProfile)
	return settings
}

func llmSettingsView(settings domain.LLMSettings) domain.LLMSettingsView {
	return domain.LLMSettingsView{
		Provider:           settings.Provider,
		BaseURL:            settings.BaseURL,
		Model:              settings.Model,
		AgentProfiles:      llmProfileViews(settings.AgentProfiles),
		ArbitrationProfile: llmProfileView(settings.ArbitrationProfile),
		APIKeyConfigured:   strings.TrimSpace(settings.APIKey) != "",
	}
}

func llmProfileView(profile *domain.LLMProfile) *domain.LLMProfileView {
	if profile == nil {
		return nil
	}
	normalized := domain.NormalizeLLMProfile(*profile)
	return &domain.LLMProfileView{
		Provider:         normalized.Provider,
		BaseURL:          normalized.BaseURL,
		Model:            normalized.Model,
		APIKeyConfigured: strings.TrimSpace(normalized.APIKey) != "",
	}
}

func llmProfileViews(profiles map[domain.SpecialistAgent]domain.LLMProfile) map[domain.SpecialistAgent]domain.LLMProfileView {
	normalized := normalizeAgentProfileBaseURLs(domain.NormalizeLLMAgentProfiles(profiles))
	if len(normalized) == 0 {
		return nil
	}

	views := make(map[domain.SpecialistAgent]domain.LLMProfileView, len(normalized))
	for agent, profile := range normalized {
		views[agent] = domain.LLMProfileView{
			Provider:         profile.Provider,
			BaseURL:          profile.BaseURL,
			Model:            profile.Model,
			APIKeyConfigured: strings.TrimSpace(profile.APIKey) != "",
		}
	}
	return views
}

func normalizeAgentProfileBaseURLs(profiles map[domain.SpecialistAgent]domain.LLMProfile) map[domain.SpecialistAgent]domain.LLMProfile {
	if len(profiles) == 0 {
		return nil
	}

	normalized := make(map[domain.SpecialistAgent]domain.LLMProfile, len(profiles))
	for agent, profile := range profiles {
		if strings.TrimSpace(profile.BaseURL) == "" {
			profile.BaseURL = domain.DefaultLLMBaseURLForProvider(profile.Provider)
		}
		normalized[agent] = profile
	}

	return normalized
}

func validateLLMSettings(settings domain.LLMSettings) error {
	if err := domain.ValidateLLMAgentProfiles(settings.AgentProfiles); err != nil {
		return err
	}

	defaultProfile := domain.LLMProfile{
		Provider: settings.Provider,
		BaseURL:  settings.BaseURL,
		APIKey:   settings.APIKey,
		Model:    settings.Model,
	}

	for _, agent := range domain.ConfigurableLLMAgents() {
		if err := validateEffectiveLLMProfile(domain.ResolveLLMProfile(defaultProfile, settings.AgentProfiles, agent), agent); err != nil {
			return err
		}
	}
	if settings.ArbitrationProfile != nil {
		if err := validateEffectiveLLMProfile(*settings.ArbitrationProfile, domain.SpecialistAgentSystem); err != nil {
			return err
		}
	}

	return nil
}

func validateEffectiveLLMProfile(profile domain.LLMProfile, agent domain.SpecialistAgent) error {
	switch domain.NormalizeLLMProvider(profile.Provider) {
	case domain.LLMProviderRulebased:
		return nil
	case domain.LLMProviderOpenAICompatible, domain.LLMProviderAnthropic, domain.LLMProviderGemini, domain.LLMProviderXAI:
		label := domain.PromptLabel(agent)
		if strings.TrimSpace(profile.BaseURL) == "" {
			return errors.New("请先补全" + label + "的模型服务地址。")
		}
		if strings.TrimSpace(profile.APIKey) == "" {
			return errors.New("请先补全" + label + "的访问密钥。")
		}
		if strings.TrimSpace(profile.Model) == "" {
			return errors.New("请先补全" + label + "的模型名称。")
		}
		return nil
	default:
		return errors.New("当前模型接入方式不受支持。")
	}
}

func resolveModelListProfile(settings domain.LLMSettings, targetAgent domain.SpecialistAgent, targetProfile string) (domain.LLMProfile, error) {
	if strings.TrimSpace(targetProfile) == "arbitration" {
		if settings.ArbitrationProfile == nil {
			return domain.LLMProfile{}, errors.New("请先启用仲裁独立模型配置，再读取模型列表。")
		}
		return *settings.ArbitrationProfile, nil
	}

	if strings.TrimSpace(string(targetAgent)) == "" {
		return domain.NormalizeLLMProfile(domain.LLMProfile{
			Provider: settings.Provider,
			BaseURL:  settings.BaseURL,
			APIKey:   settings.APIKey,
			Model:    settings.Model,
		}), nil
	}

	agentProfiles := domain.NormalizeLLMAgentProfiles(settings.AgentProfiles)
	profile, ok := agentProfiles[targetAgent]
	if !ok {
		return domain.LLMProfile{}, errors.New("请先启用该专家的独立模型配置，再读取模型列表。")
	}

	return profile, nil
}

func readLLMSettingsFile(path string) (domain.LLMSettings, bool, error) {
	if strings.TrimSpace(path) == "" {
		return domain.LLMSettings{}, false, nil
	}

	content, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return domain.LLMSettings{}, false, nil
		}
		return domain.LLMSettings{}, false, err
	}

	var stored persistedLLMSettings
	if err := json.Unmarshal(content, &stored); err != nil {
		return domain.LLMSettings{}, false, err
	}

	agentProfiles := persistedProfilesToDomain(stored.AgentProfiles)
	if len(agentProfiles) == 0 && len(stored.LegacyAgentModels) > 0 {
		agentProfiles = migrateLegacyAgentModels(stored.Provider, stored.BaseURL, stored.APIKey, stored.LegacyAgentModels)
	}

	var arbitrationProfile *domain.LLMProfile
	if stored.ArbitrationProfile != nil {
		arbitrationProfile = &domain.LLMProfile{
			Provider: stored.ArbitrationProfile.Provider,
			BaseURL:  stored.ArbitrationProfile.BaseURL,
			APIKey:   stored.ArbitrationProfile.APIKey,
			Model:    stored.ArbitrationProfile.Model,
		}
	}

	return domain.LLMSettings{
		Provider:           stored.Provider,
		BaseURL:            stored.BaseURL,
		APIKey:             stored.APIKey,
		Model:              stored.Model,
		AgentProfiles:      agentProfiles,
		ArbitrationProfile: arbitrationProfile,
	}, true, nil
}

func writeLLMSettingsFile(path string, settings domain.LLMSettings) error {
	if strings.TrimSpace(path) == "" {
		return nil
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}

	content, err := json.MarshalIndent(persistedLLMSettings{
		Provider:           settings.Provider,
		BaseURL:            settings.BaseURL,
		APIKey:             settings.APIKey,
		Model:              settings.Model,
		AgentProfiles:      domainProfilesToPersisted(settings.AgentProfiles),
		ArbitrationProfile: persistedProfilePointer(settings.ArbitrationProfile),
	}, "", "  ")
	if err != nil {
		return err
	}

	tempFile, err := os.CreateTemp(filepath.Dir(path), "llm-settings-*.json")
	if err != nil {
		return err
	}

	tempPath := tempFile.Name()
	if _, err := tempFile.Write(content); err != nil {
		_ = tempFile.Close()
		_ = os.Remove(tempPath)
		return err
	}
	if err := tempFile.Close(); err != nil {
		_ = os.Remove(tempPath)
		return err
	}
	if err := os.Chmod(tempPath, 0o600); err != nil {
		_ = os.Remove(tempPath)
		return err
	}
	if err := os.Rename(tempPath, path); err != nil {
		_ = os.Remove(tempPath)
		return err
	}

	return nil
}

func domainProfilesToPersisted(profiles map[domain.SpecialistAgent]domain.LLMProfile) map[domain.SpecialistAgent]persistedLLMProfile {
	normalized := domain.NormalizeLLMAgentProfiles(profiles)
	if len(normalized) == 0 {
		return nil
	}

	result := make(map[domain.SpecialistAgent]persistedLLMProfile, len(normalized))
	for agent, profile := range normalized {
		result[agent] = persistedLLMProfile{
			Provider: profile.Provider,
			BaseURL:  profile.BaseURL,
			APIKey:   profile.APIKey,
			Model:    profile.Model,
		}
	}
	return result
}

func persistedProfilesToDomain(profiles map[domain.SpecialistAgent]persistedLLMProfile) map[domain.SpecialistAgent]domain.LLMProfile {
	if len(profiles) == 0 {
		return nil
	}

	result := make(map[domain.SpecialistAgent]domain.LLMProfile, len(profiles))
	for agent, profile := range profiles {
		result[agent] = domain.LLMProfile{
			Provider: profile.Provider,
			BaseURL:  profile.BaseURL,
			APIKey:   profile.APIKey,
			Model:    profile.Model,
		}
	}
	return domain.NormalizeLLMAgentProfiles(result)
}

func normalizeOptionalLLMProfile(profile *domain.LLMProfile) *domain.LLMProfile {
	if profile == nil {
		return nil
	}

	normalized := domain.NormalizeLLMProfile(*profile)
	if strings.TrimSpace(normalized.BaseURL) == "" {
		normalized.BaseURL = domain.DefaultLLMBaseURLForProvider(normalized.Provider)
	}
	if !domain.UsesExternalLLMProfile(normalized) && normalized.Model == "" {
		return nil
	}

	return &normalized
}

func resolveOptionalLLMProfile(current *domain.LLMProfile, input *domain.LLMProfileInput) *domain.LLMProfile {
	if input == nil {
		return cloneLLMProfilePointer(current)
	}

	base := domain.LLMProfile{}
	if current != nil {
		base = *current
	}
	resolved := resolveLLMProfile(base, *input)
	if !domain.UsesExternalLLMProfile(resolved) && strings.TrimSpace(resolved.Model) == "" {
		return nil
	}
	return &resolved
}

func cloneLLMProfilePointer(profile *domain.LLMProfile) *domain.LLMProfile {
	if profile == nil {
		return nil
	}

	cloned := *profile
	return &cloned
}

func persistedProfilePointer(profile *domain.LLMProfile) *persistedLLMProfile {
	if profile == nil {
		return nil
	}

	normalized := domain.NormalizeLLMProfile(*profile)
	return &persistedLLMProfile{
		Provider: normalized.Provider,
		BaseURL:  normalized.BaseURL,
		APIKey:   normalized.APIKey,
		Model:    normalized.Model,
	}
}

func migrateLegacyAgentModels(defaultProvider string, defaultBaseURL string, defaultAPIKey string, agentModels map[domain.SpecialistAgent]string) map[domain.SpecialistAgent]domain.LLMProfile {
	if len(agentModels) == 0 {
		return nil
	}

	profiles := make(map[domain.SpecialistAgent]domain.LLMProfile, len(agentModels))
	for agent, model := range agentModels {
		if strings.TrimSpace(model) == "" {
			continue
		}

		profiles[agent] = domain.LLMProfile{
			Provider: defaultProvider,
			BaseURL:  defaultBaseURL,
			APIKey:   defaultAPIKey,
			Model:    model,
		}
	}

	return domain.NormalizeLLMAgentProfiles(profiles)
}
