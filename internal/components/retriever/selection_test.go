package retriever

import (
	"testing"

	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/domain"
)

func TestSelectRelevantSnippetsPrefersScoredMatches(t *testing.T) {
	source := []domain.KnowledgeSnippet{
		{
			ID:      "legal_001",
			Title:   "争议解决条款",
			Summary: "法院和仲裁安排",
			Content: "应优先选择甲方所在地法院。",
			Tags:    []string{"jurisdiction"},
			Agent:   domain.SpecialistAgentLegal,
		},
		{
			ID:      "finance_001",
			Title:   "付款条款",
			Summary: "分期付款",
			Content: "付款应与里程碑绑定。",
			Tags:    []string{"payment"},
			Agent:   domain.SpecialistAgentFinance,
		},
	}

	items := SelectRelevantSnippets("争议解决地约定法院", domain.SpecialistAgentLegal, source, 3)
	if len(items) != 1 || items[0].ID != "legal_001" {
		t.Fatalf("expected legal jurisdiction snippet, got %#v", items)
	}
}

func TestBuildKnowledgeContextChunksLargeSnippet(t *testing.T) {
	content := ""
	for i := 0; i < 100; i++ {
		content += "付款应与里程碑绑定，避免一次性全款导致履约失衡。"
	}

	items := BuildKnowledgeContext("付款节点", domain.SpecialistAgentFinance, []domain.KnowledgeSnippet{
		{
			ID:      "finance_001",
			Title:   "付款条款",
			Summary: "分期付款",
			Content: content,
			Tags:    []string{"payment"},
			Agent:   domain.SpecialistAgentFinance,
		},
	}, 3, 900)

	if len(items) == 0 {
		t.Fatal("expected chunked knowledge context")
	}
	if items[0].ID != "finance_001" {
		t.Fatalf("expected original snippet id to be preserved, got %q", items[0].ID)
	}
	if len([]rune(items[0].Content)) > 600 {
		t.Fatalf("expected chunked content length <= 600, got %d", len([]rune(items[0].Content)))
	}
}
