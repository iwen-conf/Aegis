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
	arbitrationSummary, arbitrationApplied := buildArbitrationSummary(task.Findings)
	arbitrationReasons := buildArbitrationReasons(task, arbitrationApplied)

	if task.Status == domain.TaskStatusAwaitingHumanReview {
		summary = "系统已完成初步审查，当前任务正在等待人工复核。"
		nextStep = "请由法务负责人确认高风险条款和待确认问题。"
	}

	if task.HumanDecision != nil {
		summary = fmt.Sprintf("人工复核已完成，处理结论为：%s。", humanActionLabel(task.HumanDecision.Action))
		nextStep = "请结合人工复核意见确定最终签署策略。"
		if feedback := arbitrationFeedbackSummary(task.HumanDecision.ArbitrationFeedback); feedback != "" {
			summary = strings.TrimSpace(summary + " " + feedback)
		}
	}
	if arbitrationApplied {
		summary = strings.TrimSpace(summary + " 仲裁复核意见：" + arbitrationSummary)
		if len(task.PendingQuestions) > 0 && task.HumanDecision == nil {
			nextStep = "请优先核对仲裁结论和待确认问题，再决定是否继续推进。"
		}
	}

	return &domain.ReviewReport{
		TaskID:              task.TaskID,
		Summary:             summary,
		ArbitrationSummary:  arbitrationSummary,
		ArbitrationReasons:  arbitrationReasons,
		ArbitrationFeedback: task.ArbitrationFeedback(),
		RecommendedNextStep: nextStep,
		Counts:              counts,
		RiskItems:           append([]domain.RiskItem(nil), task.RiskItems...),
		PendingQuestions:    append([]string(nil), task.PendingQuestions...),
		HumanReviewApplied:  task.HumanDecision != nil,
		ArbitrationApplied:  arbitrationApplied,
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

	if task.Report.ArbitrationApplied && strings.TrimSpace(task.Report.ArbitrationSummary) != "" {
		builder.WriteString("## 仲裁意见\n\n")
		builder.WriteString(task.Report.ArbitrationSummary + "\n\n")
	}

	if len(task.Report.ArbitrationReasons) > 0 {
		builder.WriteString("## 仲裁原因\n\n")
		for _, reason := range task.Report.ArbitrationReasons {
			builder.WriteString(fmt.Sprintf("- %s\n", reason))
		}
		builder.WriteString("\n")
	}

	if len(task.Report.PendingQuestions) > 0 {
		builder.WriteString("## 待确认问题\n\n")
		for _, question := range task.Report.PendingQuestions {
			builder.WriteString(fmt.Sprintf("- %s\n", question))
		}
		builder.WriteString("\n")
	}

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
		builder.WriteString(fmt.Sprintf("- 处理结论：%s\n", humanActionLabel(task.HumanDecision.Action)))
		if feedback := arbitrationFeedbackLabel(task.HumanDecision.ArbitrationFeedback); feedback != "" {
			builder.WriteString(fmt.Sprintf("- 仲裁判断：%s\n", feedback))
		}
		if strings.TrimSpace(task.HumanDecision.Notes) != "" {
			builder.WriteString(fmt.Sprintf("- 备注：%s\n", task.HumanDecision.Notes))
		}
		builder.WriteString("\n")
	}

	return builder.String(), nil
}

func buildArbitrationSummary(findings []domain.SpecialistFinding) (string, bool) {
	for _, finding := range findings {
		if finding.Kind == "arbitration" && strings.TrimSpace(finding.Summary) != "" {
			return strings.TrimSpace(finding.Summary), true
		}
	}
	return "", false
}

func buildArbitrationReasons(task *domain.ContractReviewTask, arbitrationApplied bool) []string {
	reasons := make([]string, 0, 3)
	for _, finding := range task.Findings {
		if finding.Kind != "arbitration" {
			continue
		}
		for _, item := range finding.RiskItems {
			reasons = appendUniqueReason(reasons, classifyArbitrationReason(strings.Join([]string{
				item.Title,
				item.Description,
				item.Recommendation,
			}, " ")))
		}
		reasons = appendUniqueReason(reasons, classifyArbitrationReason(finding.Summary))
	}
	for _, question := range task.PendingQuestions {
		reasons = appendUniqueReason(reasons, classifyArbitrationReason(question))
	}
	if len(reasons) == 0 && arbitrationApplied {
		reasons = append(reasons, "其他仲裁问题")
	}
	return reasons
}

func classifyArbitrationReason(text string) string {
	normalized := strings.TrimSpace(text)
	switch {
	case containsAny(normalized, "付款", "尾款", "首付款") && containsAny(normalized, "交付", "验收", "里程碑"):
		return "付款与交付冲突"
	case containsAny(normalized, "知识产权", "归属", "源码", "成果") && containsAny(normalized, "交付", "文档", "成果"):
		return "成果归属冲突"
	case containsAny(normalized, "责任", "违约", "赔付", "退款", "上限"):
		return "责任边界冲突"
	default:
		return ""
	}
}

func appendUniqueReason(current []string, next string) []string {
	trimmed := strings.TrimSpace(next)
	if trimmed == "" {
		return current
	}
	for _, item := range current {
		if item == trimmed {
			return current
		}
	}
	return append(current, trimmed)
}

func containsAny(text string, keywords ...string) bool {
	for _, keyword := range keywords {
		if strings.Contains(text, keyword) {
			return true
		}
	}
	return false
}

func arbitrationFeedbackSummary(value domain.ArbitrationFeedback) string {
	switch value {
	case domain.ArbitrationFeedbackCorrect:
		return "人工确认仲裁判断基本准确。"
	case domain.ArbitrationFeedbackInsufficient:
		return "人工认为仲裁结论还需要补充。"
	case domain.ArbitrationFeedbackWrong:
		return "人工认为仲裁结论需要纠正。"
	default:
		return ""
	}
}

func arbitrationFeedbackLabel(value domain.ArbitrationFeedback) string {
	switch value {
	case domain.ArbitrationFeedbackCorrect:
		return "基本准确"
	case domain.ArbitrationFeedbackInsufficient:
		return "信息不足"
	case domain.ArbitrationFeedbackWrong:
		return "判断有误"
	default:
		return ""
	}
}

func humanActionLabel(value string) string {
	switch strings.TrimSpace(strings.ToLower(value)) {
	case "approved":
		return "通过"
	case "needs_changes":
		return "需调整"
	case "rejected":
		return "不通过"
	default:
		return "已处理"
	}
}
