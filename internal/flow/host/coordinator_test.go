package host

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/components/tool"
	toolutils "github.com/cloudwego/eino/components/tool/utils"
	einoagent "github.com/cloudwego/eino/flow/agent/react"
	"github.com/cloudwego/eino/schema"

	flowreact "gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/flow/react"
)

type hostLookupInput struct {
	Topic string `json:"topic"`
}

type hostLookupOutput struct {
	Evidence string `json:"evidence"`
}

type hostSubmitInput struct {
	Summary string `json:"summary"`
}

type hostSubmitOutput struct {
	Summary string `json:"summary"`
}

type hostMessage struct {
	Role string `json:"role"`
}

func TestCoordinatorRoutesToChosenSpecialist(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/chat/completions" {
			http.NotFound(w, r)
			return
		}

		var request struct {
			Messages []hostMessage `json:"messages"`
			Tools    []struct {
				Function struct {
					Name string `json:"name"`
				} `json:"function"`
			} `json:"tools"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Fatalf("decode request: %v", err)
		}

		toolNames := make([]string, 0, len(request.Tools))
		for _, toolInfo := range request.Tools {
			toolNames = append(toolNames, toolInfo.Function.Name)
		}

		w.Header().Set("Content-Type", "application/json")
		switch {
		case contains(toolNames, "finance_specialist") && contains(toolNames, "legal_specialist"):
			_, _ = w.Write([]byte(`{
				"choices": [{
					"message": {
						"role": "assistant",
						"content": "",
						"tool_calls": [{
							"id": "handoff_1",
							"type": "function",
							"function": {
								"name": "finance_specialist",
								"arguments": "{\"reason\":\"付款条款需要财务专家处理\"}"
							}
						}]
					}
				}]
			}`))
		case contains(toolNames, "finance_lookup") && !hasToolMessage(request.Messages):
			_, _ = w.Write([]byte(`{
				"choices": [{
					"message": {
						"role": "assistant",
						"content": "",
						"tool_calls": [{
							"id": "finance_lookup_1",
							"type": "function",
							"function": {
								"name": "finance_lookup",
								"arguments": "{\"topic\":\"付款节点\"}"
							}
						}]
					}
				}]
			}`))
		case contains(toolNames, "finance_lookup") && hasToolMessage(request.Messages):
			_, _ = w.Write([]byte(`{
				"choices": [{
					"message": {
						"role": "assistant",
						"content": "",
						"tool_calls": [{
							"id": "finance_submit_1",
							"type": "function",
							"function": {
								"name": "finance_submit",
								"arguments": "{\"summary\":\"财务专家确认付款节点过于前置\"}"
							}
						}]
					}
				}]
			}`))
		case contains(toolNames, "legal_lookup") && !hasToolMessage(request.Messages):
			_, _ = w.Write([]byte(`{
				"choices": [{
					"message": {
						"role": "assistant",
						"content": "",
						"tool_calls": [{
							"id": "legal_lookup_1",
							"type": "function",
							"function": {
								"name": "legal_lookup",
								"arguments": "{\"topic\":\"争议解决\"}"
							}
						}]
					}
				}]
			}`))
		default:
			_, _ = w.Write([]byte(`{
				"choices": [{
					"message": {
						"role": "assistant",
						"content": "",
						"tool_calls": [{
							"id": "legal_submit_1",
							"type": "function",
							"function": {
								"name": "legal_submit",
								"arguments": "{\"summary\":\"法务专家确认争议解决地点不利\"}"
							}
						}]
					}
				}]
			}`))
		}
	}))
	defer server.Close()

	model, err := flowreact.NewOpenAICompatibleModel(context.Background(), flowreact.OpenAICompatibleConfig{
		BaseURL: server.URL,
		APIKey:  "test-key",
		Model:   "gpt-test",
	})
	if err != nil {
		t.Fatalf("NewOpenAICompatibleModel() returned error: %v", err)
	}

	financeAgent := newHostSpecialistAgent(t, model, "finance_specialist", "Handle payment and invoice questions", "finance_lookup", "finance_submit")
	legalAgent := newHostSpecialistAgent(t, model, "legal_specialist", "Handle legal ownership and dispute questions", "legal_lookup", "legal_submit")

	coordinator, err := NewCoordinator(context.Background(), Config{
		Name:             "contract_host",
		HostPrompt:       "Choose the single best specialist for the customer's request.",
		ToolCallingModel: model,
		Specialists: []Specialist{
			{
				Name:        financeAgent.Name(),
				IntendedUse: financeAgent.IntendedUse(),
				Invokable:   financeAgent.Generate,
				Streamable:  financeAgent.Stream,
			},
			{
				Name:        legalAgent.Name(),
				IntendedUse: legalAgent.IntendedUse(),
				Invokable:   legalAgent.Generate,
				Streamable:  legalAgent.Stream,
			},
		},
	})
	if err != nil {
		t.Fatalf("NewCoordinator() returned error: %v", err)
	}

	message, err := coordinator.Generate(context.Background(), []*schema.Message{
		schema.UserMessage("请重点审查这份合同里的付款条款"),
	})
	if err != nil {
		t.Fatalf("Generate() returned error: %v", err)
	}
	if message == nil || !strings.Contains(message.Content, "财务专家确认付款节点过于前置") {
		t.Fatalf("expected finance specialist answer, got %#v", message)
	}
}

func newHostSpecialistAgent(t *testing.T, model model.ToolCallingChatModel, name, intendedUse, lookupName, submitName string) *flowreact.Agent {
	t.Helper()

	lookupTool, err := toolutils.InferTool(lookupName, "Look up supporting evidence", func(_ context.Context, input hostLookupInput) (hostLookupOutput, error) {
		return hostLookupOutput{Evidence: "evidence for " + input.Topic}, nil
	})
	if err != nil {
		t.Fatalf("InferTool(%s) returned error: %v", lookupName, err)
	}
	submitTool, err := toolutils.InferTool(submitName, "Submit the final specialist answer", func(ctx context.Context, input hostSubmitInput) (hostSubmitOutput, error) {
		if err := einoagent.SetReturnDirectly(ctx); err != nil {
			return hostSubmitOutput{}, err
		}
		return hostSubmitOutput{Summary: input.Summary}, nil
	})
	if err != nil {
		t.Fatalf("InferTool(%s) returned error: %v", submitName, err)
	}

	agent, err := flowreact.NewAgent(context.Background(), flowreact.Config{
		Name:             name,
		IntendedUse:      intendedUse,
		Instructions:     "Use the evidence lookup tool before answering and submit the final result via the submit tool.",
		ToolCallingModel: model,
		Tools:            []tool.BaseTool{lookupTool, submitTool},
	})
	if err != nil {
		t.Fatalf("NewAgent(%s) returned error: %v", name, err)
	}
	return agent
}

func contains(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}

func hasToolMessage(messages []hostMessage) bool {
	for _, message := range messages {
		if message.Role == "tool" {
			return true
		}
	}
	return false
}
