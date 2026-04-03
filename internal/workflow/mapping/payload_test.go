package mapping

import (
	"testing"

	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/domain"
)

func TestStartPayloadRoundTrip(t *testing.T) {
	task := &domain.ContractReviewTask{TaskID: "task_001"}
	payload := StartPayload(task, "sample.txt", []byte("contract"))

	gotTask, err := Task(payload)
	if err != nil {
		t.Fatalf("Task() returned error: %v", err)
	}
	if gotTask != task {
		t.Fatal("Task() did not return original task pointer")
	}

	gotSource, err := SourceName(payload)
	if err != nil {
		t.Fatalf("SourceName() returned error: %v", err)
	}
	if gotSource != "sample.txt" {
		t.Fatalf("SourceName() = %s, want sample.txt", gotSource)
	}

	gotContent, err := Content(payload)
	if err != nil {
		t.Fatalf("Content() returned error: %v", err)
	}
	if string(gotContent) != "contract" {
		t.Fatalf("Content() = %s, want contract", string(gotContent))
	}
}

func TestSpecialistFindingsReturnsDeterministicOrder(t *testing.T) {
	payload := map[string]any{
		"business": domain.SpecialistFinding{Agent: domain.SpecialistAgentBiz},
		"legal":    domain.SpecialistFinding{Agent: domain.SpecialistAgentLegal},
		"finance":  domain.SpecialistFinding{Agent: domain.SpecialistAgentFinance},
	}

	findings, err := SpecialistFindings(payload)
	if err != nil {
		t.Fatalf("SpecialistFindings() returned error: %v", err)
	}
	if len(findings) != 3 {
		t.Fatalf("SpecialistFindings() returned %d items, want 3", len(findings))
	}

	expected := []domain.SpecialistAgent{
		domain.SpecialistAgentLegal,
		domain.SpecialistAgentFinance,
		domain.SpecialistAgentBiz,
	}
	for index, agent := range expected {
		if findings[index].Agent != agent {
			t.Fatalf("SpecialistFindings()[%d] = %s, want %s", index, findings[index].Agent, agent)
		}
	}
}

func TestSpecialistFindingsRejectsInvalidPayload(t *testing.T) {
	_, err := SpecialistFindings(map[string]any{
		"legal": "invalid",
	})
	if err == nil {
		t.Fatal("SpecialistFindings() expected error for invalid payload value")
	}
}
