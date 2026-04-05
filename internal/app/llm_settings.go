package app

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/domain"
	openaireviewer "gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/infrastructure/model/openai"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/observability"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/ports"
)

type LLMSettingsManager struct {
	mu         sync.RWMutex
	logger     *observability.Logger
	store      ports.KnowledgeStore
	prompts    openaireviewer.PromptSettingsReader
	timeout    time.Duration
	configFile string
	settings   domain.LLMSettings
	reviewer   ports.SpecialistReviewer
}

type persistedLLMSettings struct {
	Provider string `json:"provider"`
	BaseURL  string `json:"base_url"`
	APIKey   string `json:"api_key"`
	Model    string `json:"model"`
}

func NewLLMSettingsManager(ctx context.Context, cfg Config, logger *observability.Logger, store ports.KnowledgeStore, prompts openaireviewer.PromptSettingsReader) (*LLMSettingsManager, error) {
	initialSettings := normalizeLLMSettings(domain.LLMSettings{
		Provider: cfg.LLMProvider,
		BaseURL:  cfg.LLMBaseURL,
		APIKey:   cfg.LLMAPIKey,
		Model:    cfg.LLMModel,
	})

	if persistedSettings, ok, err := readLLMSettingsFile(cfg.LLMConfigFile); err != nil {
		return nil, err
	} else if ok {
		initialSettings = normalizeLLMSettings(persistedSettings)
	}

	reviewer, err := buildSpecialistReviewer(ctx, configWithLLMSettings(cfg, initialSettings), logger, store, prompts)
	if err != nil {
		return nil, err
	}

	return &LLMSettingsManager{
		logger:     logger,
		store:      store,
		prompts:    prompts,
		timeout:    cfg.LLMTimeout,
		configFile: cfg.LLMConfigFile,
		settings:   initialSettings,
		reviewer:   reviewer,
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

func (m *LLMSettingsManager) Current(_ context.Context) (domain.LLMSettingsView, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	return llmSettingsView(m.settings), nil
}

func (m *LLMSettingsManager) Save(ctx context.Context, input domain.LLMSettingsInput) (domain.LLMSettingsView, error) {
	m.mu.RLock()
	current := m.settings
	m.mu.RUnlock()

	nextSettings := resolveLLMSettings(current, input)
	reviewer, err := buildSpecialistReviewer(ctx, configWithLLMSettings(Config{
		LLMTimeout: m.timeout,
	}, nextSettings), m.logger, m.store, m.prompts)
	if err != nil {
		return domain.LLMSettingsView{}, err
	}

	if err := writeLLMSettingsFile(m.configFile, nextSettings); err != nil {
		return domain.LLMSettingsView{}, err
	}

	m.mu.Lock()
	m.settings = nextSettings
	m.reviewer = reviewer
	m.mu.Unlock()

	m.logger.Info("settings.llm_updated", "provider", nextSettings.Provider, "model", nextSettings.Model)
	return llmSettingsView(nextSettings), nil
}

func (m *LLMSettingsManager) ListModels(ctx context.Context, input domain.LLMSettingsInput) ([]domain.LLMModelOption, error) {
	m.mu.RLock()
	current := m.settings
	timeout := m.timeout
	m.mu.RUnlock()

	settings := resolveLLMSettings(current, input)
	if settings.Provider != domain.LLMProviderOpenAICompatible {
		return nil, errors.New("当前内置审查模式不需要读取外部模型列表。")
	}
	if strings.TrimSpace(settings.APIKey) == "" {
		return nil, errors.New("请先填写访问密钥，再读取模型列表。")
	}

	return openaireviewer.ListModels(ctx, settings.BaseURL, settings.APIKey, timeout)
}

func configWithLLMSettings(cfg Config, settings domain.LLMSettings) Config {
	next := cfg
	next.LLMProvider = settings.Provider
	next.LLMBaseURL = settings.BaseURL
	next.LLMAPIKey = settings.APIKey
	next.LLMModel = settings.Model
	return next
}

func resolveLLMSettings(current domain.LLMSettings, input domain.LLMSettingsInput) domain.LLMSettings {
	next := domain.LLMSettings{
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

	return normalizeLLMSettings(next)
}

func normalizeLLMSettings(settings domain.LLMSettings) domain.LLMSettings {
	settings.Provider = domain.NormalizeLLMProvider(settings.Provider)
	settings.BaseURL = strings.TrimRight(strings.TrimSpace(settings.BaseURL), "/")
	if settings.BaseURL == "" {
		settings.BaseURL = defaultLLMBaseURL
	}
	settings.APIKey = strings.TrimSpace(settings.APIKey)
	settings.Model = strings.TrimSpace(settings.Model)
	return settings
}

func llmSettingsView(settings domain.LLMSettings) domain.LLMSettingsView {
	return domain.LLMSettingsView{
		Provider:         settings.Provider,
		BaseURL:          settings.BaseURL,
		Model:            settings.Model,
		APIKeyConfigured: strings.TrimSpace(settings.APIKey) != "",
	}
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

	return domain.LLMSettings{
		Provider: stored.Provider,
		BaseURL:  stored.BaseURL,
		APIKey:   stored.APIKey,
		Model:    stored.Model,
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
		Provider: settings.Provider,
		BaseURL:  settings.BaseURL,
		APIKey:   settings.APIKey,
		Model:    settings.Model,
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
