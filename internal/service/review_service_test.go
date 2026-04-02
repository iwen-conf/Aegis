package service

import (
	"context"
	"testing"

	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/components/alert"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/components/parser"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/components/reporter"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/components/rules"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/domain"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/infrastructure/memory"
	reviewworkflow "gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/workflow/review"
)

func TestCreateReviewCompletesForStandardContract(t *testing.T) {
	service := newTestReviewService()

	task, err := service.CreateReview(context.Background(), domain.CreateReviewRequest{
		ContractName: "标准开发合同",
		ContractType: domain.ContractTypeSoftwareDevelopment,
		Content: `
甲方：某科技公司
乙方：某软件公司

项目交付包括源码、文档和部署说明。
验收期为10个工作日。
付款安排为首付款、里程碑付款和尾款。
开具增值税专用发票。
`,
	})
	if err != nil {
		t.Fatalf("CreateReview returned error: %v", err)
	}

	if task.Status != domain.TaskStatusCompleted {
		t.Fatalf("expected completed status, got %s", task.Status)
	}
	if task.Report == nil {
		t.Fatal("expected report to be generated")
	}
}

func TestCreateReviewWaitsForHumanReviewWhenHighRiskDetected(t *testing.T) {
	service := newTestReviewService()

	task, err := service.CreateReview(context.Background(), domain.CreateReviewRequest{
		ContractName: "高风险合同",
		ContractType: domain.ContractTypeSoftwareDevelopment,
		Content: `
甲方：某科技公司
乙方：某软件公司

争议由乙方所在地法院管辖。
付款方式为一次性全款。
按行业惯例处理验收事项。
源码归乙方所有。
`,
	})
	if err != nil {
		t.Fatalf("CreateReview returned error: %v", err)
	}

	if task.Status != domain.TaskStatusAwaitingHumanReview {
		t.Fatalf("expected awaiting_human_review status, got %s", task.Status)
	}
	if task.CheckpointID == "" {
		t.Fatal("expected checkpoint id to be created")
	}
	if task.Alert == nil {
		t.Fatal("expected alert result to be created")
	}
	if len(task.Findings) != 3 {
		t.Fatalf("expected three specialist findings after fan-out/fan-in, got %d", len(task.Findings))
	}
}

func TestResumeReviewCompletesTask(t *testing.T) {
	service := newTestReviewService()

	task, err := service.CreateReview(context.Background(), domain.CreateReviewRequest{
		ContractName: "待复核合同",
		ContractType: domain.ContractTypeSoftwareDevelopment,
		Content: `
甲方：某科技公司
乙方：某软件公司

付款方式为一次性全款。
按行业惯例处理交付验收。
`,
	})
	if err != nil {
		t.Fatalf("CreateReview returned error: %v", err)
	}

	resumed, err := service.ResumeReview(context.Background(), task.TaskID, domain.ResumeReviewRequest{
		Reviewer: "法务负责人",
		Action:   "needs_changes",
		Notes:    "请补充分期付款和明确验收标准。",
	})
	if err != nil {
		t.Fatalf("ResumeReview returned error: %v", err)
	}

	if resumed.Status != domain.TaskStatusCompleted {
		t.Fatalf("expected completed status after resume, got %s", resumed.Status)
	}
	if resumed.HumanDecision == nil {
		t.Fatal("expected human decision to be stored")
	}
	if resumed.Report == nil || !resumed.Report.HumanReviewApplied {
		t.Fatal("expected report to reflect human review")
	}
}

func newTestReviewService() *ReviewService {
	taskStore := memory.NewTaskStore()
	checkpointStore := memory.NewCheckpointStore()

	engine, err := reviewworkflow.NewEngine(
		parser.NewTextParser(),
		rules.NewEvaluator(),
		rules.NewSpecialistReviewer(),
		alert.NewDispatcher(),
		reporter.NewBuilder(),
		taskStore,
		checkpointStore,
	)
	if err != nil {
		panic(err)
	}

	return NewReviewService(engine, taskStore)
}
