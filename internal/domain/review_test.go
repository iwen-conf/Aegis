package domain

import "testing"

func TestNormalizeHelpersAndTaskSummary(t *testing.T) {
	if NormalizeContractType(string(ContractTypeNDA)) != ContractTypeNDA {
		t.Fatal("expected NDA contract type normalization")
	}
	if NormalizeKnowledgeCategory("clauses") != KnowledgeCategoryClause {
		t.Fatal("expected clause category normalization")
	}
	if NormalizeReportFormat("md") != ReportFormatMarkdown {
		t.Fatal("expected markdown format normalization")
	}

	task := &ContractReviewTask{
		TaskID:       "task_001",
		ContractName: "测试合同",
		Status:       TaskStatusAwaitingHumanReview,
		CheckpointID: "checkpoint_001",
		RiskItems: []RiskItem{
			{RiskLevel: RiskLevelHigh},
			{RiskLevel: RiskLevelMedium},
			{RiskLevel: RiskLevelLow},
		},
	}
	task.AddEvent(TaskEventCreated, StageIngest, "任务已创建。", map[string]string{"source": "api"})

	summary := task.Summary()
	if summary.HighRiskCount != 1 || summary.MediumRiskCount != 1 || summary.LowRiskCount != 1 {
		t.Fatalf("unexpected summary counts: %#v", summary)
	}
	runtime := ReviewRuntimeStateFromTask(task)
	if runtime.ResumeAction != ResumeActionSubmitHumanReview {
		t.Fatalf("expected resume action for human review, got %q", runtime.ResumeAction)
	}
	if len(task.Timeline) != 1 || task.Timeline[0].Metadata["source"] != "api" {
		t.Fatalf("expected timeline metadata to be preserved, got %#v", task.Timeline)
	}
}
