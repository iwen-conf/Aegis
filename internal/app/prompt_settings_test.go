package app

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/domain"
)

func TestPromptSettingsManagerLoadsDefaultsAndPersistsOverrides(t *testing.T) {
	tempDir := t.TempDir()
	defaultsFile := filepath.Join(tempDir, "default-prompts.json")
	runtimeFile := filepath.Join(tempDir, "runtime-prompts.json")

	if err := os.WriteFile(defaultsFile, []byte(`{
		"profiles":[
			{"agent":"legal","label":"法务专家","system_prompt":"legal","review_instructions":"review legal","tool_requirements":"tools"},
			{"agent":"finance","label":"财务专家","system_prompt":"finance","review_instructions":"review finance","tool_requirements":"tools"},
			{"agent":"business","label":"商务专家","system_prompt":"business","review_instructions":"review business","tool_requirements":"tools"}
		],
		"arbitration":{"agent":"system","label":"仲裁专家","system_prompt":"arbiter","review_instructions":"review arbitration","tool_requirements":"tools"}
	}`), 0o644); err != nil {
		t.Fatalf("failed to write defaults file: %v", err)
	}

	manager, err := NewPromptSettingsManager(context.Background(), Config{
		PromptDefaultsFile: defaultsFile,
		PromptConfigFile:   runtimeFile,
	})
	if err != nil {
		t.Fatalf("NewPromptSettingsManager returned error: %v", err)
	}

	current, err := manager.Current(context.Background())
	if err != nil {
		t.Fatalf("Current returned error: %v", err)
	}
	if len(current.Profiles) != 3 {
		t.Fatalf("expected 3 prompt profiles, got %d", len(current.Profiles))
	}

	saved, err := manager.Save(context.Background(), domain.PromptSettingsInput{
		Profiles: []domain.PromptProfile{
			{
				Agent:              domain.SpecialistAgentLegal,
				Label:              "法务专家",
				SystemPrompt:       "新的法务口径",
				ReviewInstructions: "新的法务审查要求",
				ToolRequirements:   "优先查内部依据",
			},
			{
				Agent:              domain.SpecialistAgentFinance,
				Label:              "财务专家",
				SystemPrompt:       "新的财务口径",
				ReviewInstructions: "新的财务审查要求",
				ToolRequirements:   "优先查内部依据",
			},
			{
				Agent:              domain.SpecialistAgentBiz,
				Label:              "商务专家",
				SystemPrompt:       "新的商务口径",
				ReviewInstructions: "新的商务审查要求",
				ToolRequirements:   "优先查内部依据",
			},
		},
		Arbitration: &domain.PromptProfile{
			Agent:              domain.SpecialistAgentSystem,
			Label:              "仲裁专家",
			SystemPrompt:       "新的仲裁口径",
			ReviewInstructions: "新的仲裁审查要求",
			ToolRequirements:   "只基于现有结论做仲裁",
		},
	})
	if err != nil {
		t.Fatalf("Save returned error: %v", err)
	}
	if saved.UpdatedAt.IsZero() {
		t.Fatal("expected updated_at to be set")
	}

	content, err := os.ReadFile(runtimeFile)
	if err != nil {
		t.Fatalf("failed to read runtime prompt file: %v", err)
	}
	if !strings.Contains(string(content), "新的法务口径") {
		t.Fatal("expected runtime file to persist saved prompt content")
	}
	if !strings.Contains(string(content), "新的仲裁口径") {
		t.Fatal("expected runtime file to persist arbitration prompt content")
	}
}

func TestPromptSettingsManagerRejectsMissingRequiredAgent(t *testing.T) {
	tempDir := t.TempDir()
	defaultsFile := filepath.Join(tempDir, "default-prompts.json")
	if err := os.WriteFile(defaultsFile, []byte(`{
		"profiles":[
			{"agent":"legal","label":"法务专家","system_prompt":"legal","review_instructions":"review legal","tool_requirements":"tools"},
			{"agent":"finance","label":"财务专家","system_prompt":"finance","review_instructions":"review finance","tool_requirements":"tools"},
			{"agent":"business","label":"商务专家","system_prompt":"business","review_instructions":"review business","tool_requirements":"tools"}
		],
		"arbitration":{"agent":"system","label":"仲裁专家","system_prompt":"arbiter","review_instructions":"review arbitration","tool_requirements":"tools"}
	}`), 0o644); err != nil {
		t.Fatalf("failed to write defaults file: %v", err)
	}

	manager, err := NewPromptSettingsManager(context.Background(), Config{
		PromptDefaultsFile: defaultsFile,
		PromptConfigFile:   filepath.Join(tempDir, "runtime-prompts.json"),
	})
	if err != nil {
		t.Fatalf("NewPromptSettingsManager returned error: %v", err)
	}

	_, err = manager.Save(context.Background(), domain.PromptSettingsInput{
		Profiles: []domain.PromptProfile{
			{
				Agent:              domain.SpecialistAgentLegal,
				Label:              "法务专家",
				SystemPrompt:       "新的法务口径",
				ReviewInstructions: "新的法务审查要求",
				ToolRequirements:   "优先查内部依据",
			},
		},
	})
	if err == nil {
		t.Fatal("expected validation error for missing expert profiles")
	}
}

func TestLoadAndWritePromptSettingsFileHelpers(t *testing.T) {
	path := filepath.Join(t.TempDir(), "prompt-settings.json")

	if _, ok, err := readPromptSettingsFile(path); err != nil || ok {
		t.Fatalf("expected missing file to return ok=false, got ok=%t err=%v", ok, err)
	}

	settings := domain.PromptSettings{
		Profiles: []domain.PromptProfile{
			{
				Agent:              domain.SpecialistAgentLegal,
				Label:              "法务专家",
				SystemPrompt:       "法务口径",
				ReviewInstructions: "审查法务风险",
				ToolRequirements:   "先查内部依据",
			},
			{
				Agent:              domain.SpecialistAgentFinance,
				Label:              "财务专家",
				SystemPrompt:       "财务口径",
				ReviewInstructions: "审查财务风险",
				ToolRequirements:   "先查内部依据",
			},
			{
				Agent:              domain.SpecialistAgentBiz,
				Label:              "商务专家",
				SystemPrompt:       "商务口径",
				ReviewInstructions: "审查商务风险",
				ToolRequirements:   "先查内部依据",
			},
		},
		Arbitration: &domain.PromptProfile{
			Agent:              domain.SpecialistAgentSystem,
			Label:              "仲裁专家",
			SystemPrompt:       "仲裁口径",
			ReviewInstructions: "审查跨域冲突",
			ToolRequirements:   "只基于现有结论做仲裁",
		},
	}
	if err := writePromptSettingsFile(path, settings); err != nil {
		t.Fatalf("writePromptSettingsFile returned error: %v", err)
	}

	loaded, ok, err := readPromptSettingsFile(path)
	if err != nil || !ok {
		t.Fatalf("expected prompt settings to load, got ok=%t err=%v", ok, err)
	}
	if len(loaded.Profiles) != 3 {
		t.Fatalf("expected 3 loaded profiles, got %d", len(loaded.Profiles))
	}
	if loaded.Arbitration == nil || loaded.Arbitration.SystemPrompt != "仲裁口径" {
		t.Fatalf("expected arbitration prompt to load, got %#v", loaded.Arbitration)
	}
}
