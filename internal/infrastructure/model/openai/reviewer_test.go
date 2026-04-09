package openai

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/components/retriever"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/domain"
)

type stubPromptSettingsReader struct{}

func (s stubPromptSettingsReader) Current(context.Context) (domain.PromptSettings, error) {
	return domain.PromptSettings{
		Profiles: []domain.PromptProfile{
			{
				Agent:                 domain.SpecialistAgentLegal,
				Label:                 "法务专家",
				SystemPrompt:          "你是法务专家。",
				ReviewInstructions:    "重点检查法务风险。",
				ToolRequirements:      "先查内部依据，再视情况查外部参考。",
				MaxContextChars:       4000,
				MaxKnowledgeSnippets:  4,
				MaxKnowledgeChars:     1600,
				RequireExternalLookup: true,
			},
			{
				Agent:                 domain.SpecialistAgentFinance,
				Label:                 "财务专家",
				SystemPrompt:          "你是财务专家。",
				ReviewInstructions:    "重点检查付款、发票和账期风险。",
				ToolRequirements:      "先查内部依据，再视情况查外部参考。",
				MaxContextChars:       4000,
				MaxKnowledgeSnippets:  4,
				MaxKnowledgeChars:     1600,
				RequireExternalLookup: true,
			},
			{
				Agent:                 domain.SpecialistAgentBiz,
				Label:                 "商务专家",
				SystemPrompt:          "你是商务专家。",
				ReviewInstructions:    "重点检查交付与验收风险。",
				ToolRequirements:      "先查内部依据，再视情况查外部参考。",
				MaxContextChars:       4000,
				MaxKnowledgeSnippets:  4,
				MaxKnowledgeChars:     1600,
				RequireExternalLookup: false,
			},
		},
	}, nil
}

func TestBuildReviewRequestUsesContractContextBudget(t *testing.T) {
	profile, err := loadPromptProfile(context.Background(), stubPromptSettingsReader{}, domain.SpecialistAgentFinance)
	if err != nil {
		t.Fatalf("loadPromptProfile returned error: %v", err)
	}

	task := &domain.ContractReviewTask{
		TaskID:       "task_001",
		ContractID:   "contract_001",
		ContractName: "测试合同",
		ContractType: domain.ContractTypeSoftwareDevelopment,
		Blocks: map[string]string{
			"clause_01": "付款方式为一次性全款，甲方需在签约后立即支付全部费用。",
			"clause_02": "乙方需在项目结束后提供源代码和部署文档。",
			"clause_03": "双方如有争议，可向甲方所在地法院起诉。",
		},
	}

	request := buildReviewRequest(task, domain.SpecialistAgentFinance, profile)
	if !strings.Contains(request, "clause_01") {
		t.Fatal("expected finance-related block to be retained in the review request")
	}
	if !strings.Contains(buildAgentInstructions(profile), "先使用工具补充依据") {
		t.Fatal("expected agent instructions to require tool usage")
	}
}

func TestBuildReviewRequestIncludesSiblingProjectContracts(t *testing.T) {
	profile, err := loadPromptProfile(context.Background(), stubPromptSettingsReader{}, domain.SpecialistAgentFinance)
	if err != nil {
		t.Fatalf("loadPromptProfile returned error: %v", err)
	}

	task := &domain.ContractReviewTask{
		TaskID:       "task_001",
		ContractID:   "contract_001",
		ProjectID:    "project_001",
		ProjectName:  "滨江改造工程",
		ContractName: "总包合同",
		ContractType: domain.ContractTypeSoftwareDevelopment,
		OriginalText: "付款安排为首付款、里程碑付款和尾款。",
		ProjectContext: &domain.ProjectContext{
			ProjectID:   "project_001",
			ProjectName: "滨江改造工程",
			Contracts: []domain.ProjectContractLink{
				{
					ContractID:     "contract_001",
					TaskID:         "task_001",
					ContractName:   "总包合同",
					ContractType:   domain.ContractTypeSoftwareDevelopment,
					ContentExcerpt: "当前合同正文",
					UpdatedAt:      time.Now(),
				},
				{
					ContractID:     "contract_002",
					TaskID:         "task_002",
					ContractName:   "保密补充协议",
					ContractType:   domain.ContractTypeNDA,
					ReportSummary:  "涉及项目资料保密和披露边界。",
					ContentExcerpt: "双方应对项目资料承担保密义务。",
					UpdatedAt:      time.Now().Add(time.Minute),
				},
			},
		},
	}

	request := buildReviewRequest(task, domain.SpecialistAgentFinance, profile)
	if !strings.Contains(request, "保密补充协议") {
		t.Fatal("expected sibling contract context to appear in the review request")
	}
	if strings.Count(request, "总包合同") > 1 {
		t.Fatal("expected current contract to be excluded from sibling project context section")
	}
}

func TestOpenAIReviewerRunsToolCapableAgentAndParsesJSON(t *testing.T) {
	externalServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.Query().Get("topic"); got == "" {
			t.Fatal("expected topic query for external lookup")
		}
		_ = json.NewEncoder(w).Encode(externalLookupResponse{
			Summary: "已返回付款基准信息。",
			Items: []externalLookupItem{
				{Source: "外部参考", Title: "账期基准", Summary: "账期应与里程碑交付绑定。", URL: "https://example.com/finance"},
			},
		})
	}))
	defer externalServer.Close()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/chat/completions" {
			http.NotFound(w, r)
			return
		}

		var request struct {
			Messages []struct {
				Role    string `json:"role"`
				Content string `json:"content"`
			} `json:"messages"`
			Tools []struct {
				Function struct {
					Name string `json:"name"`
				} `json:"function"`
			} `json:"tools"`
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
								"name": "knowledge_lookup",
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
					"content": "{\"summary\":\"已完成财务审查。\",\"risk_items\":[{\"title\":\"付款安排过于前置\",\"risk_level\":\"high\",\"description\":\"付款明显早于交付。\",\"recommendation\":\"建议拆分付款节点。\",\"evidence_refs\":[\"标准条款库:clause_finance_payment\"]}]}"
				}
			}]
		}`))
	}))
	defer server.Close()

	library := retriever.NewLibrary()
	reviewer := NewReviewer(Config{
		DefaultProfile: domain.LLMProfile{
			Provider: domain.LLMProviderOpenAICompatible,
			BaseURL:  server.URL,
			APIKey:   "test-key",
			Model:    "test-model",
		},
		Timeout:                  5 * time.Second,
		Clauses:                  library,
		Precedents:               library,
		Prompts:                  stubPromptSettingsReader{},
		Fallback:                 nil,
		RetryMaxAttempts:         2,
		RetryBaseDelay:           10 * time.Millisecond,
		RetryMaxDelay:            20 * time.Millisecond,
		RequestsPerSecond:        100,
		ExternalReferenceBaseURL: externalServer.URL,
		ExternalReferenceTimeout: 2 * time.Second,
	})

	task := &domain.ContractReviewTask{
		TaskID:       "task_001",
		ContractName: "测试合同",
		ContractType: domain.ContractTypeSoftwareDevelopment,
		OriginalText: "甲方：甲公司\n乙方：乙公司\n\n付款方式为一次性全款。",
	}

	finding, err := reviewer.Review(context.Background(), task, domain.SpecialistAgentFinance)
	if err != nil {
		t.Fatalf("Review returned error: %v", err)
	}
	if finding.Degraded {
		t.Fatal("expected normal agent run, got degraded result")
	}
	if finding.Summary == "" {
		t.Fatal("expected summary")
	}
	if len(finding.RiskItems) != 1 {
		t.Fatalf("expected one risk item, got %d", len(finding.RiskItems))
	}
	if finding.RiskItems[0].EvidenceRefs[0] != "标准条款库:clause_finance_payment" {
		t.Fatal("expected evidence refs to be preserved")
	}
}

func TestOpenAIReviewerUsesAgentSpecificModelOverrides(t *testing.T) {
	modelCalls := make(map[string]int)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/chat/completions" {
			http.NotFound(w, r)
			return
		}

		var request struct {
			Model    string `json:"model"`
			Messages []struct {
				Role string `json:"role"`
			} `json:"messages"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Fatalf("decode request: %v", err)
		}

		modelCalls[request.Model]++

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
								"name": "knowledge_lookup",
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
					"content": "{\"summary\":\"已完成审查。\",\"risk_items\":[]}"
				}
			}]
		}`))
	}))
	defer server.Close()

	library := retriever.NewLibrary()
	reviewer := NewReviewer(Config{
		DefaultProfile: domain.LLMProfile{
			Provider: domain.LLMProviderOpenAICompatible,
			BaseURL:  server.URL,
			APIKey:   "test-key",
			Model:    "gpt-default",
		},
		AgentProfiles: map[domain.SpecialistAgent]domain.LLMProfile{
			domain.SpecialistAgentFinance: {
				Provider: domain.LLMProviderOpenAICompatible,
				BaseURL:  server.URL,
				APIKey:   "test-key",
				Model:    "grok-finance",
			},
		},
		Timeout:           5 * time.Second,
		Clauses:           library,
		Precedents:        library,
		Prompts:           stubPromptSettingsReader{},
		RetryMaxAttempts:  1,
		RequestsPerSecond: 100,
	})

	task := &domain.ContractReviewTask{
		TaskID:       "task_001",
		ContractName: "测试合同",
		ContractType: domain.ContractTypeSoftwareDevelopment,
		OriginalText: "付款安排按里程碑执行。",
	}

	if _, err := reviewer.Review(context.Background(), task, domain.SpecialistAgentFinance); err != nil {
		t.Fatalf("finance review returned error: %v", err)
	}
	if _, err := reviewer.Review(context.Background(), task, domain.SpecialistAgentLegal); err != nil {
		t.Fatalf("legal review returned error: %v", err)
	}

	if modelCalls["grok-finance"] == 0 {
		t.Fatal("expected finance review to use the finance-specific model")
	}
	if modelCalls["gpt-default"] == 0 {
		t.Fatal("expected legal review to fall back to the default model")
	}
}

func TestOpenAIReviewerFallsBackInsteadOfFailingTask(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "temporary failure", http.StatusServiceUnavailable)
	}))
	defer server.Close()

	library := retriever.NewLibrary()
	reviewer := NewReviewer(Config{
		DefaultProfile: domain.LLMProfile{
			Provider: domain.LLMProviderOpenAICompatible,
			BaseURL:  server.URL,
			APIKey:   "test-key",
			Model:    "test-model",
		},
		Timeout:           5 * time.Second,
		Clauses:           library,
		Precedents:        library,
		Prompts:           stubPromptSettingsReader{},
		Fallback:          nil,
		RetryMaxAttempts:  2,
		RetryBaseDelay:    5 * time.Millisecond,
		RetryMaxDelay:     10 * time.Millisecond,
		RequestsPerSecond: 100,
	})

	task := &domain.ContractReviewTask{
		TaskID:       "task_001",
		ContractName: "测试合同",
		ContractType: domain.ContractTypeSoftwareDevelopment,
		OriginalText: "甲方：甲公司\n乙方：乙公司\n\n付款方式为一次性全款。",
	}

	finding, err := reviewer.Review(context.Background(), task, domain.SpecialistAgentFinance)
	if err != nil {
		t.Fatalf("Review returned error: %v", err)
	}
	if !finding.Degraded {
		t.Fatal("expected degraded result instead of hard failure")
	}
	if len(finding.RiskItems) == 0 {
		t.Fatal("expected degraded finding to include review risk item")
	}
}
