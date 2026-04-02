package openai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/domain"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/ports"
)

type Config struct {
	BaseURL    string
	APIKey     string
	Model      string
	Timeout    time.Duration
	Clauses    ports.ClauseRetriever
	Precedents ports.PrecedentRetriever
}

type Reviewer struct {
	baseURL    string
	apiKey     string
	model      string
	client     *http.Client
	clauses    ports.ClauseRetriever
	precedents ports.PrecedentRetriever
}

type chatRequest struct {
	Model          string         `json:"model"`
	Temperature    float64        `json:"temperature"`
	ResponseFormat responseFormat `json:"response_format"`
	Messages       []chatMessage  `json:"messages"`
}

type responseFormat struct {
	Type string `json:"type"`
}

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
}

type reviewJSON struct {
	Summary   string `json:"summary"`
	RiskItems []struct {
		Title          string   `json:"title"`
		RiskLevel      string   `json:"risk_level"`
		Description    string   `json:"description"`
		Recommendation string   `json:"recommendation"`
		EvidenceRefs   []string `json:"evidence_refs"`
	} `json:"risk_items"`
}

func NewReviewer(cfg Config) *Reviewer {
	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = 30 * time.Second
	}

	return &Reviewer{
		baseURL: strings.TrimRight(cfg.BaseURL, "/"),
		apiKey:  cfg.APIKey,
		model:   cfg.Model,
		client: &http.Client{
			Timeout: timeout,
		},
		clauses:    cfg.Clauses,
		precedents: cfg.Precedents,
	}
}

func (r *Reviewer) Review(ctx context.Context, task *domain.ContractReviewTask, agent domain.SpecialistAgent) (domain.SpecialistFinding, error) {
	clauseSnippets, err := r.clauses.RetrieveClauses(ctx, task, agent)
	if err != nil {
		return domain.SpecialistFinding{}, err
	}
	precedentSnippets, err := r.precedents.RetrievePrecedents(ctx, task, agent)
	if err != nil {
		return domain.SpecialistFinding{}, err
	}

	requestBody := chatRequest{
		Model:       r.model,
		Temperature: 0.1,
		ResponseFormat: responseFormat{
			Type: "json_object",
		},
		Messages: []chatMessage{
			{Role: "system", Content: systemPrompt(agent)},
			{Role: "user", Content: userPrompt(task, agent, clauseSnippets, precedentSnippets)},
		},
	}

	blob, err := json.Marshal(requestBody)
	if err != nil {
		return domain.SpecialistFinding{}, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, r.baseURL+"/chat/completions", bytes.NewReader(blob))
	if err != nil {
		return domain.SpecialistFinding{}, err
	}
	req.Header.Set("Authorization", "Bearer "+r.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := r.client.Do(req)
	if err != nil {
		return domain.SpecialistFinding{}, fmt.Errorf("llm review request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return domain.SpecialistFinding{}, err
	}
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return domain.SpecialistFinding{}, fmt.Errorf("llm review request failed with status %d: %s", resp.StatusCode, string(body))
	}

	var parsed chatResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return domain.SpecialistFinding{}, err
	}
	if len(parsed.Choices) == 0 || strings.TrimSpace(parsed.Choices[0].Message.Content) == "" {
		return domain.SpecialistFinding{}, fmt.Errorf("llm review response did not include content")
	}

	var output reviewJSON
	if err := json.Unmarshal([]byte(parsed.Choices[0].Message.Content), &output); err != nil {
		return domain.SpecialistFinding{}, err
	}

	finding := domain.SpecialistFinding{
		Agent:   agent,
		Summary: strings.TrimSpace(output.Summary),
	}
	for _, item := range output.RiskItems {
		finding.RiskItems = append(finding.RiskItems, domain.RiskItem{
			ID:             fmt.Sprintf("%s_%d", strings.ReplaceAll(strings.ToLower(item.Title), " ", "_"), time.Now().UnixNano()),
			RiskLevel:      domain.RiskLevel(strings.TrimSpace(strings.ToLower(item.RiskLevel))),
			Title:          strings.TrimSpace(item.Title),
			Description:    strings.TrimSpace(item.Description),
			Recommendation: strings.TrimSpace(item.Recommendation),
			SourceAgent:    agent,
			EvidenceRefs:   append([]string(nil), item.EvidenceRefs...),
			CreatedAt:      time.Now(),
		})
	}

	if finding.Summary == "" {
		finding.Summary = "已完成模型审查。"
	}

	return finding, nil
}
