package retriever

import (
	"context"
	"testing"

	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/domain"
)

func TestLibraryKnowledgeCRUDAndSummary(t *testing.T) {
	library := NewLibrary()

	if catalog := DefaultCatalog(); len(catalog.Clauses) == 0 || len(catalog.Precedents) == 0 {
		t.Fatal("expected default catalog to include seeded snippets")
	}

	snippet := domain.KnowledgeSnippet{
		ID:      "custom_clause_001",
		Title:   "自定义交付条款",
		Source:  "运营后台",
		Summary: "交付应包含源码和文档。",
		Content: "交付应包含源码、文档和部署说明。",
		Tags:    []string{"delivery"},
		Agent:   domain.SpecialistAgentBiz,
	}
	if err := library.UpsertKnowledge(context.Background(), domain.KnowledgeCategoryClause, snippet); err != nil {
		t.Fatalf("UpsertKnowledge returned error: %v", err)
	}

	items, err := library.ListKnowledge(context.Background(), domain.KnowledgeListFilter{
		Category: domain.KnowledgeCategoryClause,
		Agent:    domain.SpecialistAgentBiz,
		Query:    "自定义",
		Limit:    10,
	})
	if err != nil {
		t.Fatalf("ListKnowledge returned error: %v", err)
	}
	if len(items) == 0 || items[0].ID != snippet.ID {
		t.Fatalf("expected custom snippet in list, got %#v", items)
	}

	summary, err := library.SummarizeKnowledge(context.Background())
	if err != nil {
		t.Fatalf("SummarizeKnowledge returned error: %v", err)
	}
	if summary.ClauseCount == 0 {
		t.Fatal("expected clause count to be populated")
	}

	if err := library.DeleteKnowledge(context.Background(), domain.KnowledgeCategoryClause, snippet.ID); err != nil {
		t.Fatalf("DeleteKnowledge returned error: %v", err)
	}

	if err := library.ReplaceKnowledge(context.Background(), domain.KnowledgeCatalog{
		Clauses: []domain.KnowledgeSnippet{snippet},
		Precedents: []domain.KnowledgeSnippet{
			{
				ID:      "precedent_custom_001",
				Title:   "自定义判例",
				Source:  "判例库",
				Summary: "摘要",
				Content: "内容",
				Agent:   domain.SpecialistAgentBiz,
			},
		},
	}); err != nil {
		t.Fatalf("ReplaceKnowledge returned error: %v", err)
	}

	task := &domain.ContractReviewTask{OriginalText: "交付与验收"}
	precedents, err := library.RetrievePrecedents(context.Background(), task, domain.SpecialistAgentBiz)
	if err != nil {
		t.Fatalf("RetrievePrecedents returned error: %v", err)
	}
	if len(precedents) != 1 {
		t.Fatalf("expected one precedent after replace, got %d", len(precedents))
	}

	exported := library.ExportCatalog()
	if len(exported.Clauses) != 1 || len(exported.Precedents) != 1 {
		t.Fatalf("expected exported catalog sizes 1/1, got %d/%d", len(exported.Clauses), len(exported.Precedents))
	}
}
