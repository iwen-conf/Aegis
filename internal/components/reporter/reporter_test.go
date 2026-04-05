package reporter

import (
	"context"
	"strings"
	"testing"
	"time"

	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/domain"
)

func TestBuilderBuildCountsAndHumanReviewSummary(t *testing.T) {
	builder := NewBuilder()

	report, err := builder.Build(context.Background(), &domain.ContractReviewTask{
		TaskID: "task_001",
		Status: domain.TaskStatusAwaitingHumanReview,
		RiskItems: []domain.RiskItem{
			{RiskLevel: domain.RiskLevelHigh},
			{RiskLevel: domain.RiskLevelMedium},
			{RiskLevel: domain.RiskLevelLow},
		},
	})
	if err != nil {
		t.Fatalf("Build returned error: %v", err)
	}
	if report.Counts.High != 1 || report.Counts.Medium != 1 || report.Counts.Low != 1 {
		t.Fatalf("unexpected counts: %#v", report.Counts)
	}
	if !strings.Contains(report.Summary, "等待人工复核") {
		t.Fatalf("expected human review summary, got %q", report.Summary)
	}
}

func TestBuilderRenderMarkdownIncludesHumanDecision(t *testing.T) {
	builder := NewBuilder()
	task := &domain.ContractReviewTask{
		TaskID:       "task_001",
		ContractName: "测试合同",
		ContractType: domain.ContractTypeSoftwareDevelopment,
		Status:       domain.TaskStatusCompleted,
		Report: &domain.ReviewReport{
			Summary:             "已完成审查。",
			RecommendedNextStep: "请确认是否签署。",
			Counts: domain.ReviewCounts{
				High: 1,
			},
			RiskItems: []domain.RiskItem{
				{
					Title:          "付款安排过于前置",
					RiskLevel:      domain.RiskLevelHigh,
					Description:    "付款明显早于交付。",
					Recommendation: "建议拆分付款节点。",
					SourceAgent:    domain.SpecialistAgentFinance,
					EvidenceRefs:   []string{"标准条款库:clause_finance_payment"},
				},
			},
			GeneratedAt: time.Now(),
		},
		HumanDecision: &domain.HumanReviewDecision{
			Reviewer: "法务负责人",
			Action:   "approved",
			Notes:    "已确认风险可接受。",
		},
	}

	markdown, err := builder.RenderMarkdown(context.Background(), task)
	if err != nil {
		t.Fatalf("RenderMarkdown returned error: %v", err)
	}
	for _, fragment := range []string{"合同审查报告", "付款安排过于前置", "法务负责人"} {
		if !strings.Contains(markdown, fragment) {
			t.Fatalf("expected markdown to contain %q", fragment)
		}
	}
}
