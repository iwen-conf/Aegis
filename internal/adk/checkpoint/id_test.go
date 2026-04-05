package checkpoint

import (
	"testing"

	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/domain"
)

func TestReviewIDIsStable(t *testing.T) {
	task := &domain.ContractReviewTask{
		TaskID:   "review_abc123",
		ScopeID:  "north",
		Revision: 2,
	}

	first := ReviewID(task, domain.StageHumanReview)
	second := ReviewID(task, domain.StageHumanReview)

	if first != second {
		t.Fatalf("ReviewID() should be stable, got %s and %s", first, second)
	}
}

func TestParseReviewIDRoundTrip(t *testing.T) {
	id := BuildReviewID("north", "review_abc123", 3, domain.StageHumanReview)

	ref, err := ParseReviewID(id)
	if err != nil {
		t.Fatalf("ParseReviewID() returned error: %v", err)
	}

	if ref.Namespace != reviewCheckpointNamespace {
		t.Fatalf("expected namespace %s, got %s", reviewCheckpointNamespace, ref.Namespace)
	}
	if ref.Version != defaultWorkflowVersion {
		t.Fatalf("expected version %s, got %s", defaultWorkflowVersion, ref.Version)
	}
	if ref.ScopeID != "north" {
		t.Fatalf("expected scope id north, got %s", ref.ScopeID)
	}
	if ref.TaskID != "review_abc123" {
		t.Fatalf("expected task id review_abc123, got %s", ref.TaskID)
	}
	if ref.Revision != 3 {
		t.Fatalf("expected revision 3, got %d", ref.Revision)
	}
	if ref.Stage != domain.StageHumanReview {
		t.Fatalf("expected stage %s, got %s", domain.StageHumanReview, ref.Stage)
	}
}

func TestParseReviewIDRejectsInvalidValue(t *testing.T) {
	cases := []string{
		"",
		"review:v1",
		"review:v1:north",
		"other:v1:review_abc:r1:human_review",
		"review:v1:review_abc:not-revision:human_review",
		"review:v1:review_abc:r0:human_review",
		"review:v1:review_abc:r1:",
	}

	for _, value := range cases {
		t.Run(value, func(t *testing.T) {
			if _, err := ParseReviewID(value); err == nil {
				t.Fatalf("ParseReviewID(%q) expected error", value)
			}
		})
	}
}
