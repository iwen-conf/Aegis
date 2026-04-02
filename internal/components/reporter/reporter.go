package reporter

import (
	"context"
	"fmt"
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
