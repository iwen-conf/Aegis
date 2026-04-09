package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	adkcheckpoint "gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/adk/checkpoint"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/components/alert"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/components/parser"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/components/reporter"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/components/retriever"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/components/rules"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/domain"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/infrastructure/memory"
	rulebasedmodel "gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/infrastructure/model/rulebased"
	reviewworkflow "gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/workflow/review"
)

func TestKnowledgeServiceCRUD(t *testing.T) {
	store := retriever.NewLibrary()
	service := NewKnowledgeService(store)

	snippet := domain.KnowledgeSnippet{
		ID:      "custom_clause_001",
		Title:   "自定义付款条款",
		Source:  "运营后台",
		Summary: "自定义付款节点评审要点。",
		Content: "付款应与项目里程碑绑定。",
		Tags:    []string{"payment"},
		Agent:   domain.SpecialistAgentFinance,
	}

	if err := service.UpsertKnowledge(context.Background(), domain.KnowledgeCategoryClause, snippet); err != nil {
		t.Fatalf("UpsertKnowledge returned error: %v", err)
	}

	items, err := service.ListKnowledge(context.Background(), domain.KnowledgeListFilter{
		Category: domain.KnowledgeCategoryClause,
		Agent:    domain.SpecialistAgentFinance,
		Query:    "自定义",
		Limit:    20,
	})
	if err != nil {
		t.Fatalf("ListKnowledge returned error: %v", err)
	}
	if len(items) == 0 {
		t.Fatal("expected custom knowledge snippet to appear in list")
	}

	if err := service.DeleteKnowledge(context.Background(), domain.KnowledgeCategoryClause, snippet.ID); err != nil {
		t.Fatalf("DeleteKnowledge returned error: %v", err)
	}

	items, err = service.ListKnowledge(context.Background(), domain.KnowledgeListFilter{
		Category: domain.KnowledgeCategoryClause,
		Query:    "自定义",
		Limit:    20,
	})
	if err != nil {
		t.Fatalf("ListKnowledge returned error: %v", err)
	}
	for _, item := range items {
		if item.ID == snippet.ID {
			t.Fatal("expected snippet to be deleted")
		}
	}
}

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

func TestCreateReviewUsesIdempotencyKey(t *testing.T) {
	service := newTestReviewService()

	first, err := service.CreateReview(context.Background(), domain.CreateReviewRequest{
		ContractName:   "幂等创建合同",
		ContractType:   domain.ContractTypeNDA,
		Content:        "甲方：某科技公司\n乙方：某软件公司\n\n保密协议。",
		IdempotencyKey: "create-key-001",
	})
	if err != nil {
		t.Fatalf("first CreateReview returned error: %v", err)
	}

	second, err := service.CreateReview(context.Background(), domain.CreateReviewRequest{
		ContractName:   "幂等创建合同",
		ContractType:   domain.ContractTypeNDA,
		Content:        "甲方：某科技公司\n乙方：某软件公司\n\n保密协议。",
		IdempotencyKey: "create-key-001",
	})
	if err != nil {
		t.Fatalf("second CreateReview returned error: %v", err)
	}

	if first.TaskID != second.TaskID {
		t.Fatalf("expected same task id for idempotent create, got %s and %s", first.TaskID, second.TaskID)
	}
}

func TestCreateReviewRejectsOversizedFile(t *testing.T) {
	service := newTestReviewService()

	_, err := service.CreateReview(context.Background(), domain.CreateReviewRequest{
		ContractName: "超限合同",
		ContractType: domain.ContractTypeSoftwareDevelopment,
		FileName:     "oversized.txt",
		FileData:     make([]byte, domain.MaxReviewUploadFileBytes+1),
	})
	if !errors.Is(err, domain.ErrReviewUploadTooLarge) {
		t.Fatalf("expected oversized file error, got %v", err)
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
	if task.CurrentStage != domain.StageHumanReview {
		t.Fatalf("expected current stage %s, got %s", domain.StageHumanReview, task.CurrentStage)
	}
	if task.CheckpointID == "" {
		t.Fatal("expected checkpoint id to be created")
	}
	ref, err := adkcheckpoint.ParseReviewID(task.CheckpointID)
	if err != nil {
		t.Fatalf("expected checkpoint id to be parseable, got error: %v", err)
	}
	if ref.TaskID != task.TaskID {
		t.Fatalf("expected checkpoint task id %s, got %s", task.TaskID, ref.TaskID)
	}
	if ref.Revision != task.Revision {
		t.Fatalf("expected checkpoint revision %d, got %d", task.Revision, ref.Revision)
	}
	if ref.Stage != domain.StageHumanReview {
		t.Fatalf("expected checkpoint stage %s, got %s", domain.StageHumanReview, ref.Stage)
	}
	if task.Alert == nil {
		t.Fatal("expected alert result to be created")
	}
	if len(task.Findings) != 3 {
		t.Fatalf("expected three specialist findings after fan-out/fan-in, got %d", len(task.Findings))
	}
	if len(task.RiskItems) == 0 || len(task.RiskItems[1].EvidenceRefs) == 0 {
		t.Fatal("expected specialist findings to include evidence references")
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

func TestResumeReviewRequiresArbitrationFeedbackForArbitratedTask(t *testing.T) {
	service := newTestReviewService()

	now := time.Now()
	task := &domain.ContractReviewTask{
		TaskID:       "review_arbitrated_feedback",
		RootTaskID:   "review_arbitrated_feedback",
		ContractID:   uuid.NewString(),
		Revision:     1,
		ContractName: "仲裁待确认合同",
		ContractType: domain.ContractTypeSoftwareDevelopment,
		Status:       domain.TaskStatusAwaitingHumanReview,
		CurrentStage: domain.StageHumanReview,
		CheckpointID: "review:v1:review_arbitrated_feedback:r1:human_review",
		Report: &domain.ReviewReport{
			ArbitrationApplied: true,
		},
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := service.tasks.Save(context.Background(), task); err != nil {
		t.Fatalf("tasks.Save returned error: %v", err)
	}

	_, err := service.ResumeReview(context.Background(), task.TaskID, domain.ResumeReviewRequest{
		Reviewer: "法务负责人",
		Action:   "needs_changes",
		Notes:    "请重新确认付款与交付条款。",
	})
	if !errors.Is(err, domain.ErrArbitrationFeedbackRequired) {
		t.Fatalf("expected arbitration feedback required error, got %v", err)
	}
}

func TestListReviewsFiltersAndSorts(t *testing.T) {
	service := newTestReviewService()

	_, err := service.CreateReview(context.Background(), domain.CreateReviewRequest{
		ContractName: "第一份合同",
		ContractType: domain.ContractTypeSoftwareDevelopment,
		Content: `
甲方：某科技公司
乙方：某软件公司

付款方式为一次性全款。
源码归乙方所有。
`,
	})
	if err != nil {
		t.Fatalf("CreateReview returned error: %v", err)
	}

	second, err := service.CreateReview(context.Background(), domain.CreateReviewRequest{
		ContractName: "第二份 NDA",
		ContractType: domain.ContractTypeNDA,
		Content: `
甲方：某科技公司
乙方：某软件公司

保密协议
双方应对项目信息承担保密义务。
`,
	})
	if err != nil {
		t.Fatalf("CreateReview returned error: %v", err)
	}

	items, err := service.ListReviews(context.Background(), domain.ReviewListFilter{
		ContractType: domain.ContractTypeNDA,
		Query:        "NDA",
		Limit:        10,
	})
	if err != nil {
		t.Fatalf("ListReviews returned error: %v", err)
	}

	if len(items) != 1 {
		t.Fatalf("expected one filtered item, got %d", len(items))
	}
	if items[0].TaskID != second.TaskID {
		t.Fatalf("expected newest filtered task %s, got %s", second.TaskID, items[0].TaskID)
	}
	if items[0].Runtime.TaskID != second.TaskID {
		t.Fatalf("expected runtime task id %s, got %s", second.TaskID, items[0].Runtime.TaskID)
	}
	if items[0].Runtime.ResumeAction != "" {
		t.Fatalf("expected empty resume action for completed task, got %s", items[0].Runtime.ResumeAction)
	}
}

func TestListReviewsFiltersByScope(t *testing.T) {
	service := newTestReviewService()

	_, err := service.CreateReview(context.Background(), domain.CreateReviewRequest{
		ContractName: "北区合同",
		ContractType: domain.ContractTypeNDA,
		ScopeID:      "north",
		Content:      "甲方：某科技公司\n乙方：某软件公司\n\n保密协议。",
	})
	if err != nil {
		t.Fatalf("CreateReview returned error: %v", err)
	}

	south, err := service.CreateReview(context.Background(), domain.CreateReviewRequest{
		ContractName: "南区合同",
		ContractType: domain.ContractTypeNDA,
		ScopeID:      "south",
		Content:      "甲方：某科技公司\n乙方：某软件公司\n\n保密协议。",
	})
	if err != nil {
		t.Fatalf("CreateReview returned error: %v", err)
	}

	items, err := service.ListReviews(context.Background(), domain.ReviewListFilter{
		ScopeIDs: []string{"south"},
		Limit:    10,
	})
	if err != nil {
		t.Fatalf("ListReviews returned error: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("expected one scoped item, got %d", len(items))
	}
	if items[0].TaskID != south.TaskID {
		t.Fatalf("expected south task %s, got %s", south.TaskID, items[0].TaskID)
	}
}

func TestCreateReviewBuildsProjectContextAcrossContracts(t *testing.T) {
	service := newTestReviewService()

	first, err := service.CreateReview(context.Background(), domain.CreateReviewRequest{
		ContractName: "总包合同",
		ContractType: domain.ContractTypeSoftwareDevelopment,
		ProjectName:  "星河园区一期",
		Content:      "甲方：某科技公司\n乙方：某软件公司\n\n项目交付包括源码、文档和部署说明。",
	})
	if err != nil {
		t.Fatalf("CreateReview returned error: %v", err)
	}

	if _, err := uuid.Parse(first.ContractID); err != nil {
		t.Fatalf("expected contract id to be uuid, got %q (%v)", first.ContractID, err)
	}
	if _, err := uuid.Parse(first.ProjectID); err != nil {
		t.Fatalf("expected project id to be uuid, got %q (%v)", first.ProjectID, err)
	}
	if first.ProjectName != "星河园区一期" {
		t.Fatalf("expected project name to be persisted, got %q", first.ProjectName)
	}
	if first.ProjectContext == nil || len(first.ProjectContext.Contracts) != 1 {
		t.Fatalf("expected first task to expose one linked contract, got %+v", first.ProjectContext)
	}

	second, err := service.CreateReview(context.Background(), domain.CreateReviewRequest{
		ContractName: "保密补充协议",
		ContractType: domain.ContractTypeNDA,
		ProjectID:    first.ProjectID,
		Content:      "甲方：某科技公司\n乙方：某软件公司\n\n双方应对项目资料承担保密义务。",
	})
	if err != nil {
		t.Fatalf("CreateReview returned error: %v", err)
	}

	if second.ProjectID != first.ProjectID {
		t.Fatalf("expected second task to reuse project id %s, got %s", first.ProjectID, second.ProjectID)
	}
	if second.ProjectContext == nil || len(second.ProjectContext.Contracts) != 2 {
		t.Fatalf("expected second task to expose two linked contracts, got %+v", second.ProjectContext)
	}

	refreshedFirst, err := service.GetReview(context.Background(), first.TaskID)
	if err != nil {
		t.Fatalf("GetReview returned error: %v", err)
	}
	if refreshedFirst.ProjectContext == nil || len(refreshedFirst.ProjectContext.Contracts) != 2 {
		t.Fatalf("expected refreshed first task to expose two linked contracts, got %+v", refreshedFirst.ProjectContext)
	}
}

func TestRerunReviewKeepsContractIdentityAndProjectContext(t *testing.T) {
	service := newTestReviewService()

	original, err := service.CreateReview(context.Background(), domain.CreateReviewRequest{
		ContractName: "采购主合同",
		ContractType: domain.ContractTypeSoftwareDevelopment,
		ProjectName:  "海港改造项目",
		Content:      "甲方：某科技公司\n乙方：某软件公司\n\n付款安排为首付款、里程碑付款和尾款。",
	})
	if err != nil {
		t.Fatalf("CreateReview returned error: %v", err)
	}

	rerun, err := service.RerunReview(context.Background(), original.TaskID, "")
	if err != nil {
		t.Fatalf("RerunReview returned error: %v", err)
	}

	if rerun.ContractID != original.ContractID {
		t.Fatalf("expected rerun contract id %s, got %s", original.ContractID, rerun.ContractID)
	}
	if rerun.ProjectID != original.ProjectID {
		t.Fatalf("expected rerun project id %s, got %s", original.ProjectID, rerun.ProjectID)
	}

	projectContext, err := service.GetProjectContext(context.Background(), original.ProjectID, nil)
	if err != nil {
		t.Fatalf("GetProjectContext returned error: %v", err)
	}
	if len(projectContext.Contracts) != 1 {
		t.Fatalf("expected one logical contract in project context after rerun, got %d", len(projectContext.Contracts))
	}
	if projectContext.Contracts[0].TaskID != rerun.TaskID {
		t.Fatalf("expected latest rerun task %s to represent the contract, got %s", rerun.TaskID, projectContext.Contracts[0].TaskID)
	}
}

func TestExportReportMarkdown(t *testing.T) {
	service := newTestReviewService()

	task, err := service.CreateReview(context.Background(), domain.CreateReviewRequest{
		ContractName: "报告导出测试合同",
		ContractType: domain.ContractTypeSoftwareDevelopment,
		Content: `
甲方：某科技公司
乙方：某软件公司

付款方式为一次性全款。
源码归乙方所有。
`,
	})
	if err != nil {
		t.Fatalf("CreateReview returned error: %v", err)
	}

	exported, err := service.ExportReport(context.Background(), task.TaskID, domain.ReportFormatMarkdown)
	if err != nil {
		t.Fatalf("ExportReport returned error: %v", err)
	}

	if exported.Format != domain.ReportFormatMarkdown {
		t.Fatalf("expected markdown format, got %s", exported.Format)
	}
	if exported.Content == "" || exported.ContentType == "" {
		t.Fatal("expected exported markdown content")
	}
}

func TestGetReportReturnsReport(t *testing.T) {
	service := newTestReviewService()

	task, err := service.CreateReview(context.Background(), domain.CreateReviewRequest{
		ContractName: "报告查询测试合同",
		ContractType: domain.ContractTypeNDA,
		Content: `
甲方：某科技公司
乙方：某软件公司

保密协议
双方应承担保密义务。
`,
	})
	if err != nil {
		t.Fatalf("CreateReview returned error: %v", err)
	}

	report, err := service.GetReport(context.Background(), task.TaskID)
	if err != nil {
		t.Fatalf("GetReport returned error: %v", err)
	}

	if report.TaskID != task.TaskID {
		t.Fatalf("expected report task id %s, got %s", task.TaskID, report.TaskID)
	}
}

func TestGetTimelineReturnsWorkflowEvents(t *testing.T) {
	service := newTestReviewService()

	task, err := service.CreateReview(context.Background(), domain.CreateReviewRequest{
		ContractName: "时间线测试合同",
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

	events, err := service.GetTimeline(context.Background(), task.TaskID)
	if err != nil {
		t.Fatalf("GetTimeline returned error: %v", err)
	}
	if len(events) == 0 {
		t.Fatal("expected timeline events")
	}

	foundReport := false
	specialistAgents := make([]string, 0, 3)
	for _, event := range events {
		if event.Type == domain.TaskEventReportGenerated {
			foundReport = true
		}
		if event.Type == domain.TaskEventSpecialistCompleted {
			specialistAgents = append(specialistAgents, event.Metadata["agent"])
		}
	}
	if !foundReport {
		t.Fatal("expected report generated event in timeline")
	}
	if len(specialistAgents) != 3 {
		t.Fatalf("expected three specialist completion events, got %d", len(specialistAgents))
	}
	expectedAgents := []string{
		string(domain.SpecialistAgentLegal),
		string(domain.SpecialistAgentFinance),
		string(domain.SpecialistAgentBiz),
	}
	for index, agent := range expectedAgents {
		if specialistAgents[index] != agent {
			t.Fatalf("expected specialist event %d to be %s, got %s", index, agent, specialistAgents[index])
		}
	}
}

func TestTimelineIncludesHumanReviewEvent(t *testing.T) {
	service := newTestReviewService()

	task, err := service.CreateReview(context.Background(), domain.CreateReviewRequest{
		ContractName: "人工复核时间线合同",
		ContractType: domain.ContractTypeSoftwareDevelopment,
		Content: `
甲方：某科技公司
乙方：某软件公司

付款方式为一次性全款。
按行业惯例处理验收事项。
源码归乙方所有。
`,
	})
	if err != nil {
		t.Fatalf("CreateReview returned error: %v", err)
	}

	events, err := service.GetTimeline(context.Background(), task.TaskID)
	if err != nil {
		t.Fatalf("GetTimeline returned error: %v", err)
	}

	foundHumanQueue := false
	for _, event := range events {
		if event.Type == domain.TaskEventHumanReviewQueued {
			foundHumanQueue = true
			break
		}
	}
	if !foundHumanQueue {
		t.Fatal("expected human review queued event in timeline")
	}
}

func TestRerunReviewCreatesNewVersion(t *testing.T) {
	service := newTestReviewService()

	original, err := service.CreateReview(context.Background(), domain.CreateReviewRequest{
		ContractName: "重跑测试合同",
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

	rerun, err := service.RerunReview(context.Background(), original.TaskID, "")
	if err != nil {
		t.Fatalf("RerunReview returned error: %v", err)
	}

	if rerun.TaskID == original.TaskID {
		t.Fatal("expected rerun to create a new task id")
	}
	if rerun.RootTaskID != original.RootTaskID {
		t.Fatalf("expected same root task id, got %s and %s", rerun.RootTaskID, original.RootTaskID)
	}
	if rerun.ParentTaskID != original.TaskID {
		t.Fatalf("expected parent task id %s, got %s", original.TaskID, rerun.ParentTaskID)
	}
	if rerun.Revision != original.Revision+1 {
		t.Fatalf("expected revision %d, got %d", original.Revision+1, rerun.Revision)
	}
}

func TestListReviewVersionsReturnsLineage(t *testing.T) {
	service := newTestReviewService()

	original, err := service.CreateReview(context.Background(), domain.CreateReviewRequest{
		ContractName: "版本链测试合同",
		ContractType: domain.ContractTypeNDA,
		Content: `
甲方：某科技公司
乙方：某软件公司

保密协议。
`,
	})
	if err != nil {
		t.Fatalf("CreateReview returned error: %v", err)
	}

	_, err = service.RerunReview(context.Background(), original.TaskID, "")
	if err != nil {
		t.Fatalf("RerunReview returned error: %v", err)
	}

	items, err := service.ListReviewVersions(context.Background(), original.TaskID)
	if err != nil {
		t.Fatalf("ListReviewVersions returned error: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("expected two versions, got %d", len(items))
	}
	if items[0].Revision != 1 || items[1].Revision != 2 {
		t.Fatalf("expected revisions [1 2], got [%d %d]", items[0].Revision, items[1].Revision)
	}
}

func TestRerunReviewBlockedWhileHumanReviewPending(t *testing.T) {
	service := newTestReviewService()

	task, err := service.CreateReview(context.Background(), domain.CreateReviewRequest{
		ContractName: "待复核阻断合同",
		ContractType: domain.ContractTypeSoftwareDevelopment,
		Content: `
甲方：某科技公司
乙方：某软件公司

付款方式为一次性全款。
源码归乙方所有。
`,
	})
	if err != nil {
		t.Fatalf("CreateReview returned error: %v", err)
	}

	if _, err := service.RerunReview(context.Background(), task.TaskID, ""); err != domain.ErrRerunBlocked {
		t.Fatalf("expected ErrRerunBlocked, got %v", err)
	}
}

func TestRerunReviewUsesIdempotencyKey(t *testing.T) {
	service := newTestReviewService()

	original, err := service.CreateReview(context.Background(), domain.CreateReviewRequest{
		ContractName: "可重跑完成合同",
		ContractType: domain.ContractTypeNDA,
		Content: `
甲方：某科技公司
乙方：某软件公司

保密协议。
`,
	})
	if err != nil {
		t.Fatalf("CreateReview returned error: %v", err)
	}

	first, err := service.RerunReview(context.Background(), original.TaskID, "rerun-key-001")
	if err != nil {
		t.Fatalf("first RerunReview returned error: %v", err)
	}

	second, err := service.RerunReview(context.Background(), original.TaskID, "rerun-key-001")
	if err != nil {
		t.Fatalf("second RerunReview returned error: %v", err)
	}

	if first.TaskID != second.TaskID {
		t.Fatalf("expected same rerun task id for idempotent rerun, got %s and %s", first.TaskID, second.TaskID)
	}
}

func TestResumeReviewBlockedAfterCompletion(t *testing.T) {
	service := newTestReviewService()

	task, err := service.CreateReview(context.Background(), domain.CreateReviewRequest{
		ContractName: "已完成阻断合同",
		ContractType: domain.ContractTypeNDA,
		Content: `
甲方：某科技公司
乙方：某软件公司

保密协议。
`,
	})
	if err != nil {
		t.Fatalf("CreateReview returned error: %v", err)
	}

	if task.Status != domain.TaskStatusCompleted {
		t.Fatalf("expected completed task, got %s", task.Status)
	}

	if _, err := service.ResumeReview(context.Background(), task.TaskID, domain.ResumeReviewRequest{
		Reviewer: "法务负责人",
		Action:   "approved",
		Notes:    "重复提交",
	}); err != domain.ErrTaskAlreadyFinalized {
		t.Fatalf("expected ErrTaskAlreadyFinalized, got %v", err)
	}
}

func TestGetAdminOverviewReturnsStats(t *testing.T) {
	service := newTestReviewService()

	_, err := service.CreateReview(context.Background(), domain.CreateReviewRequest{
		ContractName: "总览统计开发合同",
		ContractType: domain.ContractTypeSoftwareDevelopment,
		Content: `
甲方：某科技公司
乙方：某软件公司

付款方式为一次性全款。
源码归乙方所有。
`,
	})
	if err != nil {
		t.Fatalf("CreateReview returned error: %v", err)
	}

	_, err = service.CreateReview(context.Background(), domain.CreateReviewRequest{
		ContractName: "总览统计 NDA",
		ContractType: domain.ContractTypeNDA,
		Content: `
甲方：某科技公司
乙方：某软件公司

保密协议
双方应承担保密义务。
`,
	})
	if err != nil {
		t.Fatalf("CreateReview returned error: %v", err)
	}

	overview, err := service.GetAdminOverview(context.Background(), 10, nil)
	if err != nil {
		t.Fatalf("GetAdminOverview returned error: %v", err)
	}

	if overview.StatusCounts.Total < 2 {
		t.Fatalf("expected at least two tasks in overview, got %d", overview.StatusCounts.Total)
	}
	if overview.ContractTypeCounts.SoftwareDevelopment == 0 {
		t.Fatal("expected software development task count")
	}
	if overview.ContractTypeCounts.NDA == 0 {
		t.Fatal("expected nda task count")
	}
	if len(overview.RecentItems) == 0 {
		t.Fatal("expected recent items in overview")
	}
	if overview.RecentItems[0].Runtime.TaskID == "" {
		t.Fatal("expected overview recent item runtime snapshot")
	}
	if len(overview.HumanReviewQueue) == 0 {
		t.Fatal("expected human review queue in overview")
	}
	if overview.HumanReviewQueue[0].Runtime.ResumeAction != domain.ResumeActionSubmitHumanReview {
		t.Fatalf("expected human review queue resume action %s, got %s", domain.ResumeActionSubmitHumanReview, overview.HumanReviewQueue[0].Runtime.ResumeAction)
	}
}

func TestListHumanReviewQueueReturnsOnlyPendingHumanTasks(t *testing.T) {
	service := newTestReviewService()

	pending, err := service.CreateReview(context.Background(), domain.CreateReviewRequest{
		ContractName: "待复核队列合同",
		ContractType: domain.ContractTypeSoftwareDevelopment,
		Content: `
甲方：某科技公司
乙方：某软件公司

付款方式为一次性全款。
源码归乙方所有。
`,
	})
	if err != nil {
		t.Fatalf("CreateReview returned error: %v", err)
	}

	_, err = service.CreateReview(context.Background(), domain.CreateReviewRequest{
		ContractName: "已完成队列合同",
		ContractType: domain.ContractTypeNDA,
		Content: `
甲方：某科技公司
乙方：某软件公司

保密协议
双方应承担保密义务。
`,
	})
	if err != nil {
		t.Fatalf("CreateReview returned error: %v", err)
	}

	queue, err := service.ListHumanReviewQueue(context.Background(), 10, nil)
	if err != nil {
		t.Fatalf("ListHumanReviewQueue returned error: %v", err)
	}

	if len(queue) == 0 {
		t.Fatal("expected at least one human review queue item")
	}
	if queue[0].TaskID != pending.TaskID {
		t.Fatalf("expected pending task %s to appear in queue, got %s", pending.TaskID, queue[0].TaskID)
	}
	if queue[0].Runtime.CurrentStage != domain.StageHumanReview {
		t.Fatalf("expected queue runtime stage %s, got %s", domain.StageHumanReview, queue[0].Runtime.CurrentStage)
	}
	for _, item := range queue {
		if item.Status != domain.TaskStatusAwaitingHumanReview {
			t.Fatalf("expected only awaiting_human_review items, got %s", item.Status)
		}
		if item.Runtime.ResumeAction != domain.ResumeActionSubmitHumanReview {
			t.Fatalf("expected resume action %s, got %s", domain.ResumeActionSubmitHumanReview, item.Runtime.ResumeAction)
		}
	}
}

func TestGetAdminOverviewFiltersByScope(t *testing.T) {
	service := newTestReviewService()

	_, err := service.CreateReview(context.Background(), domain.CreateReviewRequest{
		ContractName: "北区高风险合同",
		ContractType: domain.ContractTypeSoftwareDevelopment,
		ScopeID:      "north",
		Content:      "甲方：某科技公司\n乙方：某软件公司\n\n付款方式为一次性全款。\n源码归乙方所有。",
	})
	if err != nil {
		t.Fatalf("CreateReview returned error: %v", err)
	}

	_, err = service.CreateReview(context.Background(), domain.CreateReviewRequest{
		ContractName: "南区 NDA",
		ContractType: domain.ContractTypeNDA,
		ScopeID:      "south",
		Content:      "甲方：某科技公司\n乙方：某软件公司\n\n保密协议。",
	})
	if err != nil {
		t.Fatalf("CreateReview returned error: %v", err)
	}

	overview, err := service.GetAdminOverview(context.Background(), 10, []string{"north"})
	if err != nil {
		t.Fatalf("GetAdminOverview returned error: %v", err)
	}
	if overview.StatusCounts.Total != 1 {
		t.Fatalf("expected one scoped task in overview, got %d", overview.StatusCounts.Total)
	}
	if len(overview.RecentItems) != 1 || overview.RecentItems[0].ScopeID != "north" {
		t.Fatalf("expected only north-scoped overview items, got %#v", overview.RecentItems)
	}
}

func TestGetAdminOverviewIncludesAutomationCounts(t *testing.T) {
	service := newTestReviewService()

	_, err := service.CreateReview(context.Background(), domain.CreateReviewRequest{
		ContractName: "自动通过合同",
		ContractType: domain.ContractTypeSoftwareDevelopment,
		Content:      "甲方：某科技公司\n乙方：某软件公司\n\n项目交付包括源码、文档和部署说明。\n验收期为10个工作日。\n付款安排为首付款、里程碑付款和尾款。",
	})
	if err != nil {
		t.Fatalf("CreateReview returned error: %v", err)
	}

	manual, err := service.CreateReview(context.Background(), domain.CreateReviewRequest{
		ContractName: "待人工确认合同",
		ContractType: domain.ContractTypeSoftwareDevelopment,
		Content:      "甲方：某科技公司\n乙方：某软件公司\n\n付款方式为一次性全款。\n源码归乙方所有。",
	})
	if err != nil {
		t.Fatalf("CreateReview returned error: %v", err)
	}

	if _, err := service.ResumeReview(context.Background(), manual.TaskID, domain.ResumeReviewRequest{
		Reviewer: "法务负责人",
		Action:   "needs_changes",
		Notes:    "请改为分期付款并明确成果归属。",
	}); err != nil {
		t.Fatalf("ResumeReview returned error: %v", err)
	}

	arbitratedTask, err := service.tasks.Get(context.Background(), manual.TaskID)
	if err != nil {
		t.Fatalf("tasks.Get returned error: %v", err)
	}
	if arbitratedTask.Report == nil {
		t.Fatal("expected resumed task report to exist")
	}
	arbitratedTask.Report.ArbitrationApplied = true
	arbitratedTask.Report.ArbitrationSummary = "仲裁复核认为付款与成果归属需要联合确认。"
	if arbitratedTask.HumanDecision == nil {
		t.Fatal("expected resumed task to keep human decision")
	}
	arbitratedTask.HumanDecision.ArbitrationFeedback = domain.ArbitrationFeedbackCorrect
	arbitratedTask.Report.ArbitrationFeedback = domain.ArbitrationFeedbackCorrect
	if err := service.tasks.Save(context.Background(), arbitratedTask); err != nil {
		t.Fatalf("tasks.Save returned error: %v", err)
	}

	overview, err := service.GetAdminOverview(context.Background(), 10, nil)
	if err != nil {
		t.Fatalf("GetAdminOverview returned error: %v", err)
	}
	if overview.AutomationCounts.AutoCompleted != 1 {
		t.Fatalf("expected one auto-completed task, got %d", overview.AutomationCounts.AutoCompleted)
	}
	if overview.AutomationCounts.EscalatedToHumanReview != 1 {
		t.Fatalf("expected one escalated task, got %d", overview.AutomationCounts.EscalatedToHumanReview)
	}
	if overview.AutomationCounts.ArbitrationApplied == 0 {
		t.Fatalf("expected arbitrated task count to be tracked, got %d", overview.AutomationCounts.ArbitrationApplied)
	}
	if overview.AutomationCounts.ArbitrationCorrect != 1 {
		t.Fatalf("expected one correct arbitration feedback, got %d", overview.AutomationCounts.ArbitrationCorrect)
	}
	if overview.AutomationCounts.ArbitrationRate == 0 {
		t.Fatalf("expected arbitration rate to be tracked, got %v", overview.AutomationCounts.ArbitrationRate)
	}
	if overview.AutomationCounts.ArbitratedEscalated == 0 {
		t.Fatalf("expected arbitrated escalated count to be tracked, got %d", overview.AutomationCounts.ArbitratedEscalated)
	}
	if overview.AutomationCounts.ArbitratedEscalationRate == 0 {
		t.Fatalf("expected arbitrated escalation rate to be tracked, got %v", overview.AutomationCounts.ArbitratedEscalationRate)
	}
	if overview.AutomationCounts.MeasuredTotal != 2 {
		t.Fatalf("expected measured total 2, got %d", overview.AutomationCounts.MeasuredTotal)
	}
	if overview.AutomationCounts.AutoCompletionRate != 0.5 {
		t.Fatalf("expected auto completion rate 0.5, got %v", overview.AutomationCounts.AutoCompletionRate)
	}
}

func newTestReviewService() *ReviewService {
	taskStore := memory.NewTaskStore()
	checkpointStore := memory.NewCheckpointStore()
	idempotencyStore := memory.NewIdempotencyStore()
	knowledgeLibrary := retriever.NewLibrary()
	specialistReviewer := rulebasedmodel.NewReviewer(knowledgeLibrary, knowledgeLibrary)

	engine, err := reviewworkflow.NewEngine(
		parser.NewTextParser(),
		rules.NewEvaluator(),
		specialistReviewer,
		nil,
		alert.NewDispatcher(),
		reporter.NewBuilder(),
		taskStore,
		checkpointStore,
	)
	if err != nil {
		panic(err)
	}

	return NewReviewService(engine, taskStore, idempotencyStore, reporter.NewBuilder())
}
