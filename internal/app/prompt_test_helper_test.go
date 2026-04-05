package app

import (
	"context"

	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/domain"
)

type stubPromptSettingsReader struct {
	settings domain.PromptSettings
}

func (s *stubPromptSettingsReader) Current(context.Context) (domain.PromptSettings, error) {
	if len(s.settings.Profiles) == 0 {
		s.settings = domain.PromptSettings{
			Profiles: []domain.PromptProfile{
				{
					Agent:              domain.SpecialistAgentLegal,
					Label:              domain.PromptLabel(domain.SpecialistAgentLegal),
					SystemPrompt:       "法务专家",
					ReviewInstructions: "检查法务风险",
					ToolRequirements:   "先查内部依据，再视情况查外部参考。",
				},
				{
					Agent:              domain.SpecialistAgentFinance,
					Label:              domain.PromptLabel(domain.SpecialistAgentFinance),
					SystemPrompt:       "财务专家",
					ReviewInstructions: "检查财务风险",
					ToolRequirements:   "先查内部依据，再视情况查外部参考。",
				},
				{
					Agent:              domain.SpecialistAgentBiz,
					Label:              domain.PromptLabel(domain.SpecialistAgentBiz),
					SystemPrompt:       "商务专家",
					ReviewInstructions: "检查商务风险",
					ToolRequirements:   "先查内部依据，再视情况查外部参考。",
				},
			},
		}
	}

	return s.settings, nil
}
