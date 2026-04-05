package rules

import (
	"context"
	"strings"
	"testing"

	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/domain"
)

func TestEvaluatorFlagsUnsupportedAndAmbiguousContent(t *testing.T) {
	evaluator := NewEvaluator()

	result, err := evaluator.Evaluate(context.Background(), &domain.ContractReviewTask{
		ContractType: domain.ContractTypeUnknown,
		OriginalText: "按行业惯例执行，双方另行协商。",
	})
	if err != nil {
		t.Fatalf("Evaluate returned error: %v", err)
	}
	if !result.NeedsHumanReview {
		t.Fatal("expected human review to be required")
	}
	if len(result.PendingQuestions) == 0 {
		t.Fatal("expected pending questions for ambiguous terms")
	}
	if !strings.Contains(strings.Join(result.RuleHits, ","), "unsupported_contract_type") {
		t.Fatalf("expected unsupported contract type hit, got %#v", result.RuleHits)
	}
}

func TestEvaluatorWarnsWhenPartiesAreMissing(t *testing.T) {
	evaluator := NewEvaluator()

	result, err := evaluator.Evaluate(context.Background(), &domain.ContractReviewTask{
		ContractType: domain.ContractTypeSoftwareDevelopment,
		OriginalText: "付款方式为一次性全款。",
	})
	if err != nil {
		t.Fatalf("Evaluate returned error: %v", err)
	}
	if len(result.ValidationErrors) == 0 {
		t.Fatal("expected validation error for missing parties")
	}
}
