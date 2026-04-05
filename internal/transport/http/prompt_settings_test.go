package http

import (
	"encoding/json"
	stdhttp "net/http"
	"testing"

	"github.com/cloudwego/hertz/pkg/common/ut"

	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/domain"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/observability"
)

func TestHandleGetPromptSettingsReturnsCurrentSettings(t *testing.T) {
	handler := NewHandler(observability.NewLogger(), nil, nil, nil, nil, &stubPromptSettingsService{
		current: domain.PromptSettings{
			Profiles: []domain.PromptProfile{
				{
					Agent:              domain.SpecialistAgentLegal,
					Label:              "法务专家",
					SystemPrompt:       "法务口径",
					ReviewInstructions: "审查法务风险",
					ToolRequirements:   "先查内部依据",
				},
			},
		},
	}, nil, AuthConfig{})

	resp := performRequest(t, handler.Routes(), stdhttp.MethodGet, "/v1/admin/settings/prompts", "")
	if resp.StatusCode() != stdhttp.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode())
	}

	var response struct {
		Message string                `json:"message"`
		Data    domain.PromptSettings `json:"data"`
	}
	if err := json.Unmarshal(resp.Body(), &response); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if len(response.Data.Profiles) != 1 {
		t.Fatalf("expected one prompt profile, got %d", len(response.Data.Profiles))
	}
}

func TestHandleSavePromptSettingsPassesProfiles(t *testing.T) {
	service := &stubPromptSettingsService{
		saved: domain.PromptSettings{
			Profiles: []domain.PromptProfile{
				{
					Agent:              domain.SpecialistAgentFinance,
					Label:              "财务专家",
					SystemPrompt:       "新的财务口径",
					ReviewInstructions: "新的财务审查要求",
					ToolRequirements:   "优先查内部依据",
				},
			},
		},
	}

	handler := NewHandler(observability.NewLogger(), nil, nil, nil, nil, service, nil, AuthConfig{})
	resp := performRequest(t, handler.Routes(), stdhttp.MethodPut, "/v1/admin/settings/prompts", `{
		"profiles":[
			{
				"agent":"finance",
				"label":"财务专家",
				"system_prompt":"新的财务口径",
				"review_instructions":"新的财务审查要求",
				"tool_requirements":"优先查内部依据",
				"max_context_chars":4000,
				"max_knowledge_snippets":4,
				"max_knowledge_chars":1600,
				"require_external_lookup":true
			}
		]
	}`, ut.Header{Key: "Content-Type", Value: "application/json"})
	if resp.StatusCode() != stdhttp.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode())
	}
	if len(service.lastInput.Profiles) != 1 {
		t.Fatalf("expected one profile to be forwarded, got %d", len(service.lastInput.Profiles))
	}
	if service.lastInput.Profiles[0].Agent != domain.SpecialistAgentFinance {
		t.Fatalf("expected finance prompt profile, got %q", service.lastInput.Profiles[0].Agent)
	}
}
