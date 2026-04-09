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

func TestBuilderBuildIncludesArbitrationSummary(t *testing.T) {
	builder := NewBuilder()

	report, err := builder.Build(context.Background(), &domain.ContractReviewTask{
		TaskID: "task_arbiter",
		Status: domain.TaskStatusCompleted,
		Findings: []domain.SpecialistFinding{
			{
				Agent:   domain.SpecialistAgentLegal,
				Kind:    "specialist",
				Summary: "法务认为需要复核成果归属。",
			},
			{
				Agent:   domain.SpecialistAgentSystem,
				Kind:    "arbitration",
				Summary: "仲裁复核认为交付清单与成果归属必须联合确认。",
			},
		},
		PendingQuestions: []string{"请确认交付成果与知识产权归属是否一致。"},
	})
	if err != nil {
		t.Fatalf("Build returned error: %v", err)
	}
	if !report.ArbitrationApplied {
		t.Fatal("expected arbitration to be marked as applied")
	}
	if report.ArbitrationSummary != "仲裁复核认为交付清单与成果归属必须联合确认。" {
		t.Fatalf("unexpected arbitration summary %q", report.ArbitrationSummary)
	}
	if len(report.ArbitrationReasons) == 0 || report.ArbitrationReasons[0] != "成果归属冲突" {
		t.Fatalf("expected arbitration reasons to be derived, got %#v", report.ArbitrationReasons)
	}
	if !strings.Contains(report.Summary, "仲裁复核意见") {
		t.Fatalf("expected report summary to mention arbitration, got %q", report.Summary)
	}
	if len(report.PendingQuestions) != 1 {
		t.Fatalf("expected pending questions to be preserved, got %#v", report.PendingQuestions)
	}
}

func TestBuilderBuildIncludesArbitrationFeedback(t *testing.T) {
	builder := NewBuilder()

	report, err := builder.Build(context.Background(), &domain.ContractReviewTask{
		TaskID: "task_feedback",
		Status: domain.TaskStatusCompleted,
		HumanDecision: &domain.HumanReviewDecision{
			Action:              "needs_changes",
			Reviewer:            "法务负责人",
			Notes:               "请重新核对付款和验收条款。",
			ArbitrationFeedback: domain.ArbitrationFeedbackInsufficient,
		},
		Findings: []domain.SpecialistFinding{
			{
				Agent:   domain.SpecialistAgentSystem,
				Kind:    "arbitration",
				Summary: "仲裁复核认为付款节点仍需进一步确认。",
			},
		},
	})
	if err != nil {
		t.Fatalf("Build returned error: %v", err)
	}
	if report.ArbitrationFeedback != domain.ArbitrationFeedbackInsufficient {
		t.Fatalf("expected arbitration feedback to be preserved, got %q", report.ArbitrationFeedback)
	}
	if !strings.Contains(report.Summary, "还需要补充") {
		t.Fatalf("expected report summary to mention arbitration feedback, got %q", report.Summary)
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
			ArbitrationSummary:  "仲裁复核认为付款节点与验收节点需要联合确认。",
			ArbitrationReasons:  []string{"付款与交付冲突"},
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
			PendingQuestions:   []string{"请确认付款节点是否与验收节点一致。"},
			GeneratedAt:        time.Now(),
			ArbitrationApplied: true,
		},
		HumanDecision: &domain.HumanReviewDecision{
			Reviewer:            "法务负责人",
			Action:              "approved",
			Notes:               "已确认风险可接受。",
			ArbitrationFeedback: domain.ArbitrationFeedbackCorrect,
		},
	}

	markdown, err := builder.RenderMarkdown(context.Background(), task)
	if err != nil {
		t.Fatalf("RenderMarkdown returned error: %v", err)
	}
	for _, fragment := range []string{"合同审查报告", "付款安排过于前置", "法务负责人", "仲裁意见", "仲裁原因", "待确认问题", "仲裁判断"} {
		if !strings.Contains(markdown, fragment) {
			t.Fatalf("expected markdown to contain %q", fragment)
		}
	}
}
