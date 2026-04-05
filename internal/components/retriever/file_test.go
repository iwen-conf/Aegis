package retriever

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/domain"
)

func TestNewLibraryFromFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "knowledge.json")
	content := `{"clauses":[{"id":"c1","title":"条款","source":"标准条款库","summary":"摘要","content":"内容","tags":["payment"],"agent":"finance"}],"precedents":[{"id":"p1","title":"判例","source":"判例库","summary":"摘要","content":"内容","tags":["payment"],"agent":"finance"}]}`
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("WriteFile returned error: %v", err)
	}

	library, err := NewLibraryFromFile(path)
	if err != nil {
		t.Fatalf("NewLibraryFromFile returned error: %v", err)
	}

	task := &domain.ContractReviewTask{OriginalText: "付款方式为一次性全款。"}
	clauses, err := library.RetrieveClauses(context.Background(), task, domain.SpecialistAgentFinance)
	if err != nil {
		t.Fatalf("RetrieveClauses returned error: %v", err)
	}
	if len(clauses) != 1 {
		t.Fatalf("expected one clause snippet, got %d", len(clauses))
	}
}

func TestFileStorePersistsKnowledgeChanges(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "knowledge.json")
	content := `{"clauses":[],"precedents":[]}`
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("WriteFile returned error: %v", err)
	}

	store, err := NewFileStore(path)
	if err != nil {
		t.Fatalf("NewFileStore returned error: %v", err)
	}

	snippet := domain.KnowledgeSnippet{
		ID:      "clause_custom_001",
		Title:   "自定义条款",
		Source:  "运营后台",
		Summary: "摘要",
		Content: "内容",
		Tags:    []string{"payment"},
		Agent:   domain.SpecialistAgentFinance,
	}
	if err := store.UpsertKnowledge(context.Background(), domain.KnowledgeCategoryClause, snippet); err != nil {
		t.Fatalf("UpsertKnowledge returned error: %v", err)
	}

	summary, err := store.SummarizeKnowledge(context.Background())
	if err != nil {
		t.Fatalf("SummarizeKnowledge returned error: %v", err)
	}
	if summary.ClauseCount != 1 {
		t.Fatalf("expected one clause snippet, got %d", summary.ClauseCount)
	}

	items, err := store.ListKnowledge(context.Background(), domain.KnowledgeListFilter{
		Category: domain.KnowledgeCategoryClause,
		Query:    "自定义",
		Limit:    10,
	})
	if err != nil {
		t.Fatalf("ListKnowledge returned error: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("expected one listed snippet, got %d", len(items))
	}

	if err := store.DeleteKnowledge(context.Background(), domain.KnowledgeCategoryClause, snippet.ID); err != nil {
		t.Fatalf("DeleteKnowledge returned error: %v", err)
	}
	if err := store.ReplaceKnowledge(context.Background(), domain.KnowledgeCatalog{
		Clauses: []domain.KnowledgeSnippet{snippet},
	}); err != nil {
		t.Fatalf("ReplaceKnowledge returned error: %v", err)
	}

	task := &domain.ContractReviewTask{OriginalText: "付款方式为一次性全款。"}
	clauses, err := store.RetrieveClauses(context.Background(), task, domain.SpecialistAgentFinance)
	if err != nil {
		t.Fatalf("RetrieveClauses returned error: %v", err)
	}
	if len(clauses) != 1 {
		t.Fatalf("expected one retrieved clause, got %d", len(clauses))
	}
}
