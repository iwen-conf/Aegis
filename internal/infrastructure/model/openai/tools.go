package openai

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/cloudwego/eino/components/tool"
	toolutils "github.com/cloudwego/eino/components/tool/utils"

	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/components/retriever"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/domain"
)

type knowledgeLookupInput struct {
	Topic string `json:"topic" jsonschema:"description=The contract issue or clause topic that needs evidence support"`
}

type knowledgeLookupOutput struct {
	Items []knowledgeLookupItem `json:"items"`
}

type knowledgeLookupItem struct {
	ID      string `json:"id"`
	Source  string `json:"source"`
	Title   string `json:"title"`
	Summary string `json:"summary"`
}

type externalLookupInput struct {
	Topic string `json:"topic" jsonschema:"description=The live external question that requires fresh supporting information"`
}

type externalLookupOutput struct {
	Summary string               `json:"summary"`
	Items   []externalLookupItem `json:"items,omitempty"`
}

type externalLookupItem struct {
	Source  string `json:"source"`
	Title   string `json:"title"`
	Summary string `json:"summary"`
	URL     string `json:"url,omitempty"`
}

type externalLookupResponse struct {
	Summary string               `json:"summary"`
	Items   []externalLookupItem `json:"items"`
}

type externalReferenceClient struct {
	baseURL string
	client  *http.Client
}

func newKnowledgeLookupTool(
	profile domain.PromptProfile,
	agent domain.SpecialistAgent,
	clauses []domain.KnowledgeSnippet,
	precedents []domain.KnowledgeSnippet,
) (tool.BaseTool, error) {
	return toolutils.InferTool(
		"knowledge_lookup",
		"Read the most relevant internal policy clauses and precedent snippets for the current contract question before reaching a conclusion.",
		func(_ context.Context, input knowledgeLookupInput) (knowledgeLookupOutput, error) {
			snippets := retriever.BuildKnowledgeContext(input.Topic, agent, append(append([]domain.KnowledgeSnippet(nil), clauses...), precedents...), profile.MaxKnowledgeSnippets, profile.MaxKnowledgeChars)
			items := make([]knowledgeLookupItem, 0, len(snippets))
			for _, snippet := range snippets {
				items = append(items, knowledgeLookupItem{
					ID:      snippet.ID,
					Source:  snippet.Source,
					Title:   snippet.Title,
					Summary: snippet.Summary,
				})
			}
			return knowledgeLookupOutput{Items: items}, nil
		},
	)
}

func newExternalLookupTool(client *externalReferenceClient) (tool.BaseTool, error) {
	return toolutils.InferTool(
		"external_lookup",
		"Read live external references such as regulations, market references, or public benchmarks relevant to the current contract question.",
		func(ctx context.Context, input externalLookupInput) (externalLookupOutput, error) {
			if client == nil {
				return externalLookupOutput{
					Summary: "当前没有接入外部参考源，请仅基于合同内容和内部知识给出判断，并明确标注未校验的部分。",
				}, nil
			}
			return client.Lookup(ctx, input.Topic)
		},
	)
}

func newExternalReferenceClient(baseURL string, timeout time.Duration) *externalReferenceClient {
	trimmed := strings.TrimSpace(baseURL)
	if trimmed == "" {
		return nil
	}

	if timeout <= 0 {
		timeout = 10 * time.Second
	}

	return &externalReferenceClient{
		baseURL: strings.TrimRight(trimmed, "/"),
		client: &http.Client{
			Timeout: timeout,
		},
	}
}

func (c *externalReferenceClient) Lookup(ctx context.Context, topic string) (externalLookupOutput, error) {
	if c == nil {
		return externalLookupOutput{
			Summary: "当前没有接入外部参考源，请仅基于合同内容和内部知识给出判断，并明确标注未校验的部分。",
		}, nil
	}

	requestURL, err := url.Parse(c.baseURL)
	if err != nil {
		return externalLookupOutput{}, err
	}
	query := requestURL.Query()
	query.Set("topic", strings.TrimSpace(topic))
	requestURL.RawQuery = query.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, requestURL.String(), nil)
	if err != nil {
		return externalLookupOutput{}, err
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return externalLookupOutput{}, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return externalLookupOutput{}, err
	}
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return externalLookupOutput{}, fmt.Errorf("external reference lookup failed with status %d: %s", resp.StatusCode, string(body))
	}

	var parsed externalLookupResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return externalLookupOutput{}, err
	}

	return externalLookupOutput{
		Summary: strings.TrimSpace(parsed.Summary),
		Items:   parsed.Items,
	}, nil
}
