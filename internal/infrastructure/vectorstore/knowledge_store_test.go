package vectorstore

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/components/retriever"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/domain"
)

type stubEmbeddingProvider struct{}

func (stubEmbeddingProvider) EmbedTexts(context.Context, []string) ([][]float64, error) {
	return [][]float64{{1, 0, 0}}, nil
}

func (stubEmbeddingProvider) Dimensions() int {
	return 3
}

type stubVectorIndex struct {
	replaced bool
}

func (s *stubVectorIndex) ReplaceCatalog(context.Context, domain.KnowledgeCatalog) error {
	s.replaced = true
	return nil
}

func (s *stubVectorIndex) Upsert(context.Context, domain.KnowledgeCategory, domain.KnowledgeSnippet) error {
	return nil
}

func (s *stubVectorIndex) Delete(context.Context, domain.KnowledgeCategory, string) error {
	return nil
}

func (s *stubVectorIndex) Search(context.Context, SearchRequest) ([]domain.KnowledgeSnippet, error) {
	return []domain.KnowledgeSnippet{{ID: "stub"}}, nil
}

func (s *stubVectorIndex) List(context.Context, domain.KnowledgeListFilter) ([]domain.KnowledgeSnippet, error) {
	return []domain.KnowledgeSnippet{{ID: "stub"}}, nil
}

func (s *stubVectorIndex) Summary(context.Context) (domain.KnowledgeSummary, error) {
	return domain.KnowledgeSummary{ClauseCount: 1}, nil
}

func TestKnowledgeStoreSupportsHybridVectorAndCRUDFlows(t *testing.T) {
	store, err := NewKnowledgeStore(retriever.Options{
		Strategy:       retriever.StrategyHybrid,
		ResultLimit:    3,
		CandidateLimit: 20,
	}, "")
	if err != nil {
		t.Fatalf("NewKnowledgeStore returned error: %v", err)
	}

	clauses, err := store.RetrieveClauses(context.Background(), &domain.ContractReviewTask{
		OriginalText: "付款方式为一次性全款，要求先付款后交付。",
	}, domain.SpecialistAgentFinance)
	if err != nil {
		t.Fatalf("RetrieveClauses returned error: %v", err)
	}
	if len(clauses) == 0 {
		t.Fatal("expected finance clauses from vector store")
	}

	if err := store.UpsertKnowledge(context.Background(), domain.KnowledgeCategoryClause, domain.KnowledgeSnippet{
		ID:      "custom_vector_clause",
		Title:   "自定义付款条款",
		Source:  "运营后台",
		Summary: "付款应与交付同步。",
		Content: "付款应分阶段与里程碑交付同步。",
		Tags:    []string{"payment"},
		Agent:   domain.SpecialistAgentFinance,
	}); err != nil {
		t.Fatalf("UpsertKnowledge returned error: %v", err)
	}

	listed, err := store.ListKnowledge(context.Background(), domain.KnowledgeListFilter{
		Category: domain.KnowledgeCategoryClause,
		Agent:    domain.SpecialistAgentFinance,
		Query:    "分阶段付款",
		Limit:    5,
	})
	if err != nil {
		t.Fatalf("ListKnowledge returned error: %v", err)
	}
	if len(listed) == 0 {
		t.Fatal("expected listed vector knowledge")
	}

	if err := store.DeleteKnowledge(context.Background(), domain.KnowledgeCategoryClause, "custom_vector_clause"); err != nil {
		t.Fatalf("DeleteKnowledge returned error: %v", err)
	}
}

func TestKnowledgeStoreLoadsCatalogFromFileAndSupportsStrategySwitch(t *testing.T) {
	path := filepath.Join(t.TempDir(), "knowledge.json")
	if err := os.WriteFile(path, []byte(`{
		"clauses":[{"id":"biz_clause","title":"交付条款","source":"标准条款库","summary":"交付应包含源码和文档。","content":"交付应包含源码、文档和部署说明。","tags":["delivery"],"agent":"business"}],
		"precedents":[{"id":"biz_precedent","title":"验收判例","source":"判例库","summary":"验收标准不明确会放大争议。","content":"验收标准不明确会放大争议。","tags":["acceptance"],"agent":"business"}]
	}`), 0o644); err != nil {
		t.Fatalf("WriteFile returned error: %v", err)
	}

	store, err := NewKnowledgeStore(retriever.Options{
		Strategy: retriever.StrategyVector,
	}, path)
	if err != nil {
		t.Fatalf("NewKnowledgeStore returned error: %v", err)
	}

	precedents, err := store.RetrievePrecedents(context.Background(), &domain.ContractReviewTask{
		OriginalText: "验收标准需要明确",
	}, domain.SpecialistAgentBiz)
	if err != nil {
		t.Fatalf("RetrievePrecedents returned error: %v", err)
	}
	if len(precedents) != 1 || precedents[0].ID != "biz_precedent" {
		t.Fatalf("expected business precedent from vector strategy, got %#v", precedents)
	}

	summary, err := store.SummarizeKnowledge(context.Background())
	if err != nil {
		t.Fatalf("SummarizeKnowledge returned error: %v", err)
	}
	if summary.ClauseCount != 1 || summary.PrecedentCount != 1 {
		t.Fatalf("unexpected summary: %#v", summary)
	}
}

func TestKnowledgeStoreWithConfigUsesInjectedProviderAndIndex(t *testing.T) {
	index := &stubVectorIndex{}
	store, err := NewKnowledgeStoreWithConfig(Config{
		Options:       retriever.Options{Strategy: retriever.StrategyHybrid},
		Provider:      stubEmbeddingProvider{},
		Index:         index,
		KnowledgeFile: "",
	})
	if err != nil {
		t.Fatalf("NewKnowledgeStoreWithConfig returned error: %v", err)
	}
	if !index.replaced {
		t.Fatal("expected injected index to receive initial catalog")
	}

	items, err := store.ListKnowledge(context.Background(), domain.KnowledgeListFilter{Query: "anything"})
	if err != nil {
		t.Fatalf("ListKnowledge returned error: %v", err)
	}
	if len(items) != 1 || items[0].ID != "stub" {
		t.Fatalf("expected stub index response, got %#v", items)
	}
}
