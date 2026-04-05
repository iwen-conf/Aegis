package react

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/cloudwego/eino/components/tool"
	toolutils "github.com/cloudwego/eino/components/tool/utils"
	einoagent "github.com/cloudwego/eino/flow/agent/react"
	"github.com/cloudwego/eino/schema"
)

type lookupEvidenceInput struct {
	Topic string `json:"topic" jsonschema:"description=The review topic that needs evidence support"`
}

type lookupEvidenceOutput struct {
	Evidence string `json:"evidence"`
}

type submitAnswerInput struct {
	Summary  string   `json:"summary" jsonschema:"description=The final specialist conclusion"`
	Evidence []string `json:"evidence" jsonschema:"description=The supporting evidence list"`
}

type submitAnswerOutput struct {
	Summary  string   `json:"summary"`
	Evidence []string `json:"evidence"`
}

func TestAgentGenerateRunsReActLoop(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/chat/completions" {
			http.NotFound(w, r)
			return
		}

		var request struct {
			Messages []struct {
				Role       string `json:"role"`
				Content    string `json:"content"`
				ToolCallID string `json:"tool_call_id"`
			} `json:"messages"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Fatalf("decode request: %v", err)
		}

		hasToolMessage := false
		for _, message := range request.Messages {
			if message.Role == "tool" {
				hasToolMessage = true
				break
			}
		}

		w.Header().Set("Content-Type", "application/json")
		if !hasToolMessage {
			_, _ = w.Write([]byte(`{
				"choices": [{
					"message": {
						"role": "assistant",
						"content": "",
						"tool_calls": [{
							"id": "lookup_1",
							"type": "function",
							"function": {
								"name": "lookup_evidence",
								"arguments": "{\"topic\":\"付款节点\"}"
							}
						}]
					}
				}]
			}`))
			return
		}

		_, _ = w.Write([]byte(`{
			"choices": [{
				"message": {
					"role": "assistant",
					"content": "",
					"tool_calls": [{
						"id": "submit_1",
						"type": "function",
						"function": {
							"name": "submit_answer",
							"arguments": "{\"summary\":\"付款节点存在明显前置风险\",\"evidence\":[\"付款应与里程碑交付绑定\"]}"
						}
					}]
				}
			}]
		}`))
	}))
	defer server.Close()

	model, err := NewOpenAICompatibleModel(context.Background(), OpenAICompatibleConfig{
		BaseURL: server.URL,
		APIKey:  "test-key",
		Model:   "gpt-test",
	})
	if err != nil {
		t.Fatalf("NewOpenAICompatibleModel() returned error: %v", err)
	}

	lookupTool, err := toolutils.InferTool("lookup_evidence", "Look up supporting evidence", func(_ context.Context, input lookupEvidenceInput) (lookupEvidenceOutput, error) {
		if input.Topic == "" {
			t.Fatal("expected lookup topic to be passed into tool")
		}
		return lookupEvidenceOutput{Evidence: "付款应与里程碑交付绑定"}, nil
	})
	if err != nil {
		t.Fatalf("InferTool(lookup_evidence) returned error: %v", err)
	}
	submitTool, err := toolutils.InferTool("submit_answer", "Submit the final structured answer", func(ctx context.Context, input submitAnswerInput) (submitAnswerOutput, error) {
		if err := einoagent.SetReturnDirectly(ctx); err != nil {
			return submitAnswerOutput{}, err
		}
		return submitAnswerOutput{
			Summary:  input.Summary,
			Evidence: append([]string(nil), input.Evidence...),
		}, nil
	})
	if err != nil {
		t.Fatalf("InferTool(submit_answer) returned error: %v", err)
	}

	agent, err := NewAgent(context.Background(), Config{
		Name:             "finance_specialist",
		IntendedUse:      "Review finance-related contract questions",
		Instructions:     "You are a finance specialist. Use tools before answering and submit the final answer via submit_answer.",
		ToolCallingModel: model,
		Tools:            []tool.BaseTool{lookupTool, submitTool},
	})
	if err != nil {
		t.Fatalf("NewAgent() returned error: %v", err)
	}

	message, err := agent.Generate(context.Background(), []*schema.Message{
		schema.UserMessage("请检查这份合同里的付款条款是否合理"),
	})
	if err != nil {
		t.Fatalf("Generate() returned error: %v", err)
	}

	if message == nil || !strings.Contains(message.Content, "付款节点存在明显前置风险") {
		t.Fatalf("expected structured specialist answer, got %#v", message)
	}
}
