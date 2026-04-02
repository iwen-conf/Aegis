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
