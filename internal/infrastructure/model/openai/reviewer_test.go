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

func TestUserPromptIncludesKnowledgeReferences(t *testing.T) {
	task := &domain.ContractReviewTask{
		TaskID:       "task_001",
		ContractName: "测试合同",
		ContractType: domain.ContractTypeSoftwareDevelopment,
		OriginalText: "甲方：甲公司\n乙方：乙公司\n\n付款方式为一次性全款。",
	}

	library := retriever.NewLibrary()
	clauses, _ := library.RetrieveClauses(context.Background(), task, domain.SpecialistAgentFinance)
	precedents, _ := library.RetrievePrecedents(context.Background(), task, domain.SpecialistAgentFinance)
	prompt := userPrompt(task, domain.SpecialistAgentFinance, clauses, precedents)

	if !strings.Contains(prompt, "标准条款参考") {
		t.Fatal("expected prompt to include clause references")
	}
	if !strings.Contains(prompt, "判例参考") {
		t.Fatal("expected prompt to include precedent references")
	}
}

func TestOpenAIReviewerParsesResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{
				{
					"message": map[string]any{
						"content": `{"summary":"已完成模型审查。","risk_items":[{"title":"付款安排过于前置","risk_level":"high","description":"付款明显早于交付。","recommendation":"建议拆分付款节点。","evidence_refs":["标准条款库:clause_finance_payment"]}]}`,
					},
				},
			},
		})
	}))
	defer server.Close()

	library := retriever.NewLibrary()
	reviewer := NewReviewer(Config{
		BaseURL:    server.URL,
		APIKey:     "test-key",
		Model:      "test-model",
		Timeout:    5 * time.Second,
		Clauses:    library,
		Precedents: library,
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
