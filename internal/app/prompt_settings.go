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
)

type PromptSettingsManager struct {
	mu           sync.RWMutex
	defaultsFile string
	configFile   string
	settings     domain.PromptSettings
}

func NewPromptSettingsManager(_ context.Context, cfg Config) (*PromptSettingsManager, error) {
	settings, err := loadPromptSettings(cfg.PromptDefaultsFile, cfg.PromptConfigFile)
	if err != nil {
		return nil, err
	}

	return &PromptSettingsManager{
		defaultsFile: cfg.PromptDefaultsFile,
		configFile:   cfg.PromptConfigFile,
		settings:     settings,
	}, nil
}

func (m *PromptSettingsManager) Current(_ context.Context) (domain.PromptSettings, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	return clonePromptSettings(m.settings), nil
}

func (m *PromptSettingsManager) Save(_ context.Context, input domain.PromptSettingsInput) (domain.PromptSettings, error) {
	settings, err := normalizeAndValidatePromptSettings(input)
	if err != nil {
		return domain.PromptSettings{}, err
	}
	settings.UpdatedAt = time.Now()

	if err := writePromptSettingsFile(m.configFile, settings); err != nil {
		return domain.PromptSettings{}, err
	}

	m.mu.Lock()
	m.settings = settings
	m.mu.Unlock()

	return clonePromptSettings(settings), nil
}

func loadPromptSettings(defaultsPath, runtimePath string) (domain.PromptSettings, error) {
	if settings, ok, err := readPromptSettingsFile(runtimePath); err != nil {
		return domain.PromptSettings{}, err
	} else if ok {
		return settings, nil
	}

	if settings, ok, err := readPromptSettingsFile(defaultsPath); err != nil {
		return domain.PromptSettings{}, err
	} else if ok {
		return settings, nil
	}

	return domain.PromptSettings{}, errors.New("prompt settings file is not configured")
}

func readPromptSettingsFile(path string) (domain.PromptSettings, bool, error) {
	if strings.TrimSpace(path) == "" {
		return domain.PromptSettings{}, false, nil
	}

	content, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return domain.PromptSettings{}, false, nil
		}
		return domain.PromptSettings{}, false, err
	}

	var settings domain.PromptSettings
	if err := json.Unmarshal(content, &settings); err != nil {
		return domain.PromptSettings{}, false, err
	}

	normalized, err := normalizeAndValidatePromptSettings(domain.PromptSettingsInput{
		Profiles:    settings.Profiles,
		Arbitration: settings.Arbitration,
	})
	if err != nil {
		return domain.PromptSettings{}, false, err
	}
	normalized.UpdatedAt = settings.UpdatedAt
	if normalized.UpdatedAt.IsZero() {
		normalized.UpdatedAt = time.Now()
	}

	return normalized, true, nil
}

func writePromptSettingsFile(path string, settings domain.PromptSettings) error {
	if strings.TrimSpace(path) == "" {
		return nil
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}

	content, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return err
	}

	tempFile, err := os.CreateTemp(filepath.Dir(path), "prompt-settings-*.json")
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

func normalizeAndValidatePromptSettings(input domain.PromptSettingsInput) (domain.PromptSettings, error) {
	normalized := domain.NormalizePromptSettings(input)
	required := map[domain.SpecialistAgent]bool{
		domain.SpecialistAgentLegal:   false,
		domain.SpecialistAgentFinance: false,
		domain.SpecialistAgentBiz:     false,
	}
	seen := make(map[domain.SpecialistAgent]struct{}, len(normalized.Profiles))

	for _, profile := range normalized.Profiles {
		if _, ok := required[profile.Agent]; !ok {
			return domain.PromptSettings{}, errors.New("存在不受支持的专家类型，请仅保留法务、财务和商务专家配置。")
		}
		if _, exists := seen[profile.Agent]; exists {
			return domain.PromptSettings{}, errors.New("专家提示词配置存在重复，请确保每位专家只保留一份配置。")
		}
		if profile.SystemPrompt == "" {
			return domain.PromptSettings{}, errors.New("每位专家都必须填写系统提示词。")
		}
		if profile.ReviewInstructions == "" {
			return domain.PromptSettings{}, errors.New("每位专家都必须填写审查要求。")
		}
		seen[profile.Agent] = struct{}{}
		required[profile.Agent] = true
	}

	for agent, ok := range required {
		if !ok {
			return domain.PromptSettings{}, errors.New("提示词配置缺少 " + domain.PromptLabel(agent) + "。")
		}
	}

	if normalized.Arbitration == nil {
		return domain.PromptSettings{}, errors.New("提示词配置缺少仲裁专家。")
	}
	if normalized.Arbitration.SystemPrompt == "" {
		return domain.PromptSettings{}, errors.New("仲裁专家必须填写系统提示词。")
	}
	if normalized.Arbitration.ReviewInstructions == "" {
		return domain.PromptSettings{}, errors.New("仲裁专家必须填写审查要求。")
	}

	return domain.PromptSettings{
		Profiles:    normalized.Profiles,
		Arbitration: normalized.Arbitration,
	}, nil
}

func clonePromptSettings(settings domain.PromptSettings) domain.PromptSettings {
	cloned := domain.PromptSettings{
		UpdatedAt: settings.UpdatedAt,
	}
	if len(settings.Profiles) == 0 {
		return cloned
	}

	cloned.Profiles = make([]domain.PromptProfile, len(settings.Profiles))
	copy(cloned.Profiles, settings.Profiles)
	if settings.Arbitration != nil {
		profile := *settings.Arbitration
		cloned.Arbitration = &profile
	}
	return cloned
}
