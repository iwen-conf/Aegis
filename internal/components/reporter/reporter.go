package reporter

import (
	"context"
	"fmt"
	"strings"
	"time"

	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/domain"
)

type Builder struct{}

func NewBuilder() *Builder {
	return &Builder{}
}

func (b *Builder) Build(_ context.Context, task *domain.ContractReviewTask) (*domain.ReviewReport, error) {
	counts := domain.ReviewCounts{}
	for _, item := range task.RiskItems {
		switch item.RiskLevel {
		case domain.RiskLevelHigh:
			counts.High++
		case domain.RiskLevelMedium:
			counts.Medium++
		case domain.RiskLevelLow:
			counts.Low++
		}
	}

	summary := "系统已完成本次合同初审。"
	nextStep := "请查看风险项并决定是否继续推进。"

	if task.Status == domain.TaskStatusAwaitingHumanReview {
		summary = "系统已完成初步审查，当前任务正在等待人工复核。"
		nextStep = "请由法务负责人确认高风险条款和待确认问题。"
	}

	if task.HumanDecision != nil {
		summary = fmt.Sprintf("人工复核已完成，处理结论为：%s。", task.HumanDecision.Action)
		nextStep = "请结合人工复核意见确定最终签署策略。"
	}

	return &domain.ReviewReport{
		TaskID:              task.TaskID,
		Summary:             summary,
		RecommendedNextStep: nextStep,
		Counts:              counts,
		RiskItems:           append([]domain.RiskItem(nil), task.RiskItems...),
		HumanReviewApplied:  task.HumanDecision != nil,
		GeneratedAt:         time.Now(),
	}, nil
}

func (b *Builder) RenderMarkdown(_ context.Context, task *domain.ContractReviewTask) (string, error) {
	if task.Report == nil {
		return "", domain.ErrReportNotFound
	}

	var builder strings.Builder
	builder.WriteString("# 合同审查报告\n\n")
	builder.WriteString(fmt.Sprintf("- 任务编号：`%s`\n", task.TaskID))
	builder.WriteString(fmt.Sprintf("- 合同名称：%s\n", task.ContractName))
	builder.WriteString(fmt.Sprintf("- 合同类型：%s\n", task.ContractType))
	builder.WriteString(fmt.Sprintf("- 当前状态：%s\n", task.Status))
	builder.WriteString(fmt.Sprintf("- 生成时间：%s\n\n", task.Report.GeneratedAt.Format(time.RFC3339)))

	builder.WriteString("## 审查结论\n\n")
	builder.WriteString(task.Report.Summary + "\n\n")
	builder.WriteString("## 建议下一步\n\n")
	builder.WriteString(task.Report.RecommendedNextStep + "\n\n")

	builder.WriteString("## 风险统计\n\n")
	builder.WriteString(fmt.Sprintf("- 高风险：%d\n", task.Report.Counts.High))
	builder.WriteString(fmt.Sprintf("- 中风险：%d\n", task.Report.Counts.Medium))
	builder.WriteString(fmt.Sprintf("- 低风险：%d\n\n", task.Report.Counts.Low))

	builder.WriteString("## 风险项明细\n\n")
	if len(task.Report.RiskItems) == 0 {
		builder.WriteString("当前没有需要记录的风险项。\n")
		return builder.String(), nil
	}

	for index, item := range task.Report.RiskItems {
		builder.WriteString(fmt.Sprintf("### %d. %s\n\n", index+1, item.Title))
		builder.WriteString(fmt.Sprintf("- 风险等级：`%s`\n", item.RiskLevel))
		builder.WriteString(fmt.Sprintf("- 来源角色：`%s`\n", item.SourceAgent))
		builder.WriteString(fmt.Sprintf("- 问题说明：%s\n", item.Description))
		builder.WriteString(fmt.Sprintf("- 处理建议：%s\n", item.Recommendation))
		if len(item.EvidenceRefs) > 0 {
			builder.WriteString(fmt.Sprintf("- 依据引用：%s\n", strings.Join(item.EvidenceRefs, "；")))
		}
		builder.WriteString("\n")
	}

	if task.HumanDecision != nil {
		builder.WriteString("## 人工复核意见\n\n")
		builder.WriteString(fmt.Sprintf("- 处理人：%s\n", task.HumanDecision.Reviewer))
		builder.WriteString(fmt.Sprintf("- 处理结论：%s\n", task.HumanDecision.Action))
		if strings.TrimSpace(task.HumanDecision.Notes) != "" {
			builder.WriteString(fmt.Sprintf("- 备注：%s\n", task.HumanDecision.Notes))
		}
		builder.WriteString("\n")
	}

	return builder.String(), nil
}
