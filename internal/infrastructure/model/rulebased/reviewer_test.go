package rulebased

import (
	"context"
	"testing"

	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/components/retriever"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/domain"
)

func TestReviewerFlagsFinanceAndLegalRisks(t *testing.T) {
	library := retriever.NewLibrary()
	reviewer := NewReviewer(library, library)

	task := &domain.ContractReviewTask{
		OriginalText: "争议解决地为乙方所在地法院。付款方式为一次性全款。源代码归乙方所有。",
	}

	legalFinding, err := reviewer.Review(context.Background(), task, domain.SpecialistAgentLegal)
	if err != nil {
		t.Fatalf("legal Review returned error: %v", err)
	}
	if len(legalFinding.RiskItems) == 0 {
		t.Fatal("expected legal reviewer to flag risks")
	}

	financeFinding, err := reviewer.Review(context.Background(), task, domain.SpecialistAgentFinance)
	if err != nil {
		t.Fatalf("finance Review returned error: %v", err)
	}
	if len(financeFinding.RiskItems) == 0 {
		t.Fatal("expected finance reviewer to flag risks")
	}
}
