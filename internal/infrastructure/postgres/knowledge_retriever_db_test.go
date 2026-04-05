package postgres

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/pashagolub/pgxmock/v4"

	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/domain"
)

func TestKnowledgeRetrieverQueryListAndSummaryWithMockPool(t *testing.T) {
	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("NewPool returned error: %v", err)
	}
	defer mock.Close()

	store := &KnowledgeRetriever{pool: mock}
	snippet := domain.KnowledgeSnippet{
		ID:      "clause_finance_payment",
		Title:   "付款条款",
		Source:  "标准条款库",
		Summary: "付款应与里程碑绑定。",
		Content: "付款安排建议设置首付款、里程碑付款和尾款。",
		Agent:   domain.SpecialistAgentFinance,
	}
	payload, err := json.Marshal(snippet)
	if err != nil {
		t.Fatalf("json.Marshal returned error: %v", err)
	}

	mock.ExpectQuery("SELECT payload").
		WithArgs(
			"clause",
			domain.SpecialistAgentFinance,
			pgxmock.AnyArg(),
			pgxmock.AnyArg(),
			pgxmock.AnyArg(),
			pgxmock.AnyArg(),
			pgxmock.AnyArg(),
			pgxmock.AnyArg(),
			80,
		).
		WillReturnRows(pgxmock.NewRows([]string{"payload"}).AddRow(payload))

	items, err := store.RetrieveClauses(context.Background(), &domain.ContractReviewTask{
		OriginalText: "一次性全款",
	}, domain.SpecialistAgentFinance)
	if err != nil {
		t.Fatalf("RetrieveClauses returned error: %v", err)
	}
	if len(items) != 1 || items[0].ID != snippet.ID {
		t.Fatalf("expected retrieved snippet, got %#v", items)
	}

	mock.ExpectQuery("SELECT payload\nFROM knowledge_snippets\nWHERE 1 = 1").
		WithArgs(string(domain.KnowledgeCategoryClause), string(domain.SpecialistAgentFinance), "%付款%", 5).
		WillReturnRows(pgxmock.NewRows([]string{"payload"}).AddRow(payload))

	listed, err := store.ListKnowledge(context.Background(), domain.KnowledgeListFilter{
		Category: domain.KnowledgeCategoryClause,
		Agent:    domain.SpecialistAgentFinance,
		Query:    "付款",
		Limit:    5,
	})
	if err != nil {
		t.Fatalf("ListKnowledge returned error: %v", err)
	}
	if len(listed) != 1 {
		t.Fatalf("expected one listed snippet, got %d", len(listed))
	}

	mock.ExpectQuery("SELECT category, COUNT\\(\\*\\) FROM knowledge_snippets GROUP BY category").
		WillReturnRows(
			pgxmock.NewRows([]string{"category", "count"}).
				AddRow(string(domain.KnowledgeCategoryClause), 2).
				AddRow(string(domain.KnowledgeCategoryPrecedent), 1),
		)

	summary, err := store.SummarizeKnowledge(context.Background())
	if err != nil {
		t.Fatalf("SummarizeKnowledge returned error: %v", err)
	}
	if summary.ClauseCount != 2 || summary.PrecedentCount != 1 || summary.UpdatedAt.IsZero() {
		t.Fatalf("unexpected summary: %#v", summary)
	}
}

func TestKnowledgeRetrieverUpsertReplaceDeleteAndSeedCatalog(t *testing.T) {
	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("NewPool returned error: %v", err)
	}
	defer mock.Close()

	store := &KnowledgeRetriever{pool: mock}
	snippet := domain.KnowledgeSnippet{
		ID:      "custom_clause",
		Title:   "自定义条款",
		Source:  "标准条款库",
		Summary: "摘要",
		Content: "内容",
		Agent:   domain.SpecialistAgentLegal,
	}

	mock.ExpectExec("INSERT INTO knowledge_snippets").
		WithArgs(snippet.ID, string(domain.KnowledgeCategoryClause), snippet.Agent, pgxmock.AnyArg()).
		WillReturnResult(pgxmock.NewResult("INSERT", 1))
	if err := store.UpsertKnowledge(context.Background(), domain.KnowledgeCategoryClause, snippet); err != nil {
		t.Fatalf("UpsertKnowledge returned error: %v", err)
	}

	mock.ExpectExec("DELETE FROM knowledge_snippets WHERE snippet_id = \\$1 AND category = \\$2").
		WithArgs(snippet.ID, string(domain.KnowledgeCategoryClause)).
		WillReturnResult(pgxmock.NewResult("DELETE", 1))
	if err := store.DeleteKnowledge(context.Background(), domain.KnowledgeCategoryClause, snippet.ID); err != nil {
		t.Fatalf("DeleteKnowledge returned error: %v", err)
	}

	mock.ExpectBegin()
	mock.ExpectExec("DELETE FROM knowledge_snippets").WillReturnResult(pgxmock.NewResult("DELETE", 1))
	mock.ExpectExec("INSERT INTO knowledge_snippets").
		WithArgs(snippet.ID, string(domain.KnowledgeCategoryClause), snippet.Agent, pgxmock.AnyArg()).
		WillReturnResult(pgxmock.NewResult("INSERT", 1))
	mock.ExpectExec("INSERT INTO knowledge_snippets").
		WithArgs("precedent_001", string(domain.KnowledgeCategoryPrecedent), domain.SpecialistAgentLegal, pgxmock.AnyArg()).
		WillReturnResult(pgxmock.NewResult("INSERT", 1))
	mock.ExpectCommit()
	if err := store.ReplaceKnowledge(context.Background(), domain.KnowledgeCatalog{
		Clauses: []domain.KnowledgeSnippet{snippet},
		Precedents: []domain.KnowledgeSnippet{
			{
				ID:      "precedent_001",
				Title:   "判例",
				Source:  "判例库",
				Summary: "摘要",
				Content: "内容",
				Agent:   domain.SpecialistAgentLegal,
			},
		},
	}); err != nil {
		t.Fatalf("ReplaceKnowledge returned error: %v", err)
	}

	mock.ExpectExec("CREATE TABLE IF NOT EXISTS knowledge_snippets").
		WillReturnResult(pgxmock.NewResult("CREATE", 0))
	if err := store.ensureSchema(context.Background()); err != nil {
		t.Fatalf("ensureSchema returned error: %v", err)
	}

	path := filepath.Join(t.TempDir(), "knowledge.json")
	if err := os.WriteFile(path, []byte(`{
		"clauses":[{"id":"seed_clause","title":"条款","source":"标准条款库","summary":"摘要","content":"内容","agent":"legal"}],
		"precedents":[{"id":"seed_precedent","title":"判例","source":"判例库","summary":"摘要","content":"内容","agent":"legal"}]
	}`), 0o644); err != nil {
		t.Fatalf("WriteFile returned error: %v", err)
	}

	mock.ExpectExec("INSERT INTO knowledge_snippets").
		WithArgs("seed_clause", "clause", domain.SpecialistAgentLegal, pgxmock.AnyArg()).
		WillReturnResult(pgxmock.NewResult("INSERT", 1))
	mock.ExpectExec("INSERT INTO knowledge_snippets").
		WithArgs("seed_precedent", "precedent", domain.SpecialistAgentLegal, pgxmock.AnyArg()).
		WillReturnResult(pgxmock.NewResult("INSERT", 1))
	if err := store.seedCatalog(context.Background(), path); err != nil {
		t.Fatalf("seedCatalog returned error: %v", err)
	}

	store.Close()
}

func TestKnowledgeRetrieverFallbackQueryAndHelpers(t *testing.T) {
	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("NewPool returned error: %v", err)
	}
	defer mock.Close()

	store := &KnowledgeRetriever{pool: mock}
	snippet := domain.KnowledgeSnippet{
		ID:      "precedent_001",
		Title:   "判例",
		Source:  "判例库",
		Summary: "摘要",
		Content: "内容",
		Agent:   domain.SpecialistAgentLegal,
	}
	payload, err := json.Marshal(snippet)
	if err != nil {
		t.Fatalf("json.Marshal returned error: %v", err)
	}

	mock.ExpectQuery("SELECT payload").
		WithArgs(
			"precedent",
			domain.SpecialistAgentLegal,
			pgxmock.AnyArg(),
			pgxmock.AnyArg(),
			pgxmock.AnyArg(),
			pgxmock.AnyArg(),
			pgxmock.AnyArg(),
			pgxmock.AnyArg(),
			80,
		).
		WillReturnRows(pgxmock.NewRows([]string{"payload"}).AddRow(payload))

	items, err := store.RetrievePrecedents(context.Background(), &domain.ContractReviewTask{
		OriginalText: "无结果",
	}, domain.SpecialistAgentLegal)
	if err != nil {
		t.Fatalf("RetrievePrecedents returned error: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("expected fallback snippet, got %d", len(items))
	}
	if itoa(3) != "3" {
		t.Fatalf("expected helper itoa to return 3, got %s", itoa(3))
	}
}
