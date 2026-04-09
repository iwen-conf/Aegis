package arbitration

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/cloudwego/eino/schema"

	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/domain"
	flowreact "gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/flow/react"
)

type Config struct {
	Profile domain.LLMProfile
	Timeout time.Duration
	Prompts PromptSettingsReader
}

type Arbiter struct {
	profile domain.LLMProfile
	timeout time.Duration
	prompts PromptSettingsReader
}

type PromptSettingsReader interface {
	Current(ctx context.Context) (domain.PromptSettings, error)
}

type arbitrationJSON struct {
	Summary          string   `json:"summary"`
	NeedsHumanReview bool     `json:"needs_human_review"`
	PendingQuestions []string `json:"pending_questions"`
	RiskItems        []struct {
		Title          string   `json:"title"`
		RiskLevel      string   `json:"risk_level"`
		Description    string   `json:"description"`
		Recommendation string   `json:"recommendation"`
		EvidenceRefs   []string `json:"evidence_refs"`
	} `json:"risk_items"`
}

func NewArbiter(cfg Config) *Arbiter {
	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	return &Arbiter{
		profile: domain.NormalizeLLMProfile(cfg.Profile),
		timeout: timeout,
		prompts: cfg.Prompts,
	}
}

func (a *Arbiter) Arbitrate(ctx context.Context, task *domain.ContractReviewTask, findings []domain.SpecialistFinding) (domain.ArbitrationResult, error) {
	if !domain.UsesExternalLLMProfile(a.profile) {
		return domain.ArbitrationResult{}, nil
	}
	if strings.TrimSpace(a.profile.Model) == "" {
		return domain.ArbitrationResult{}, errors.New("当前仲裁模型尚未配置。")
	}

	model, err := flowreact.NewToolCallingModel(ctx, a.profile, a.timeout)
	if err != nil {
		return domain.ArbitrationResult{}, err
	}

	prompt, err := a.loadPromptProfile(ctx)
	if err != nil {
		return domain.ArbitrationResult{}, err
	}

	message, err := model.Generate(ctx, []*schema.Message{
		schema.SystemMessage(buildArbitrationInstructions(prompt)),
		schema.UserMessage(buildArbitrationRequest(task, findings, prompt)),
	})
	if err != nil {
		return domain.ArbitrationResult{}, err
	}
	if message == nil || strings.TrimSpace(message.Content) == "" {
		return domain.ArbitrationResult{}, errors.New("仲裁模型没有返回可用内容。")
	}

	return parseArbitrationMessage(message.Content)
}

func buildArbitrationRequest(task *domain.ContractReviewTask, findings []domain.SpecialistFinding, profile domain.PromptProfile) string {
	type arbitrationFinding struct {
		Agent     domain.SpecialistAgent `json:"agent"`
		Summary   string                 `json:"summary"`
		Degraded  bool                   `json:"degraded,omitempty"`
		RiskItems []domain.RiskItem      `json:"risk_items"`
	}

	payload := struct {
		ContractName       string               `json:"contract_name"`
		ContractType       domain.ContractType  `json:"contract_type"`
		ReviewInstructions string               `json:"review_instructions"`
		PendingQuestions   []string             `json:"pending_questions,omitempty"`
		Findings           []arbitrationFinding `json:"findings"`
	}{
		ContractName:       task.ContractName,
		ContractType:       task.ContractType,
		ReviewInstructions: profile.ReviewInstructions,
		PendingQuestions:   append([]string(nil), task.PendingQuestions...),
		Findings:           make([]arbitrationFinding, 0, len(findings)),
	}

	for _, finding := range findings {
		payload.Findings = append(payload.Findings, arbitrationFinding{
			Agent:     finding.Agent,
			Summary:   finding.Summary,
			Degraded:  finding.Degraded,
			RiskItems: append([]domain.RiskItem(nil), finding.RiskItems...),
		})
	}

	data, err := json.Marshal(payload)
	if err != nil {
		return `{"findings":[]}`
	}
	return string(data)
}

func (a *Arbiter) loadPromptProfile(ctx context.Context) (domain.PromptProfile, error) {
	if a.prompts == nil {
		return domain.PromptProfile{}, errors.New("arbitration prompt settings reader is not configured")
	}

	settings, err := a.prompts.Current(ctx)
	if err != nil {
		return domain.PromptProfile{}, err
	}

	profile, ok := settings.ArbitrationProfile()
	if !ok {
		return domain.PromptProfile{}, errors.New("prompt settings for arbitration not found")
	}
	return profile, nil
}

func buildArbitrationInstructions(profile domain.PromptProfile) string {
	var builder strings.Builder
	builder.WriteString(profile.SystemPrompt)
	builder.WriteString("\n\n仲裁要求：\n")
	builder.WriteString(profile.ReviewInstructions)
	builder.WriteString("\n\n输出要求：\n")
	builder.WriteString("1. 你的任务不是重复专家结论，而是识别冲突、耦合风险和需要人工确认的问题。\n")
	builder.WriteString("2. 只根据提供的专家结论和风险项做仲裁，不要虚构新事实。\n")
	builder.WriteString("3. 如果没有新增仲裁意见，risk_items 返回空数组。\n")
	builder.WriteString("4. 最终只能输出严格 JSON，不要附加解释。\n")
	builder.WriteString(`5. 输出格式必须为：{"summary":"...","needs_human_review":true,"pending_questions":["..."],"risk_items":[{"title":"...","risk_level":"high|medium|low","description":"...","recommendation":"...","evidence_refs":["..."]}]}`)
	return builder.String()
}

func parseArbitrationMessage(content string) (domain.ArbitrationResult, error) {
	trimmed := strings.TrimSpace(content)
	trimmed = strings.TrimPrefix(trimmed, "```json")
	trimmed = strings.TrimPrefix(trimmed, "```")
	trimmed = strings.TrimSuffix(trimmed, "```")
	trimmed = strings.TrimSpace(trimmed)

	start := strings.Index(trimmed, "{")
	end := strings.LastIndex(trimmed, "}")
	if start >= 0 && end >= start {
		trimmed = trimmed[start : end+1]
	}

	var parsed arbitrationJSON
	if err := json.Unmarshal([]byte(trimmed), &parsed); err != nil {
		return domain.ArbitrationResult{}, err
	}

	result := domain.ArbitrationResult{
		Summary:          strings.TrimSpace(parsed.Summary),
		NeedsHumanReview: parsed.NeedsHumanReview,
		PendingQuestions: append([]string(nil), parsed.PendingQuestions...),
	}
	for _, item := range parsed.RiskItems {
		result.RiskItems = append(result.RiskItems, domain.RiskItem{
			ID:             fmt.Sprintf("arbiter_%d", time.Now().UnixNano()),
			RiskLevel:      domain.RiskLevel(strings.TrimSpace(strings.ToLower(item.RiskLevel))),
			Title:          strings.TrimSpace(item.Title),
			Description:    strings.TrimSpace(item.Description),
			Recommendation: strings.TrimSpace(item.Recommendation),
			SourceAgent:    domain.SpecialistAgentSystem,
			EvidenceRefs:   append([]string(nil), item.EvidenceRefs...),
			CreatedAt:      time.Now(),
		})
	}

	return result, nil
}
