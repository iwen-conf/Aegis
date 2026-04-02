package rulebased

import (
	"context"
	"strings"
	"time"

	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/domain"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/ports"
)

type Reviewer struct {
	clauses    ports.ClauseRetriever
	precedents ports.PrecedentRetriever
}

func NewReviewer(clauses ports.ClauseRetriever, precedents ports.PrecedentRetriever) *Reviewer {
	return &Reviewer{
		clauses:    clauses,
		precedents: precedents,
	}
}

func (r *Reviewer) Review(ctx context.Context, task *domain.ContractReviewTask, agent domain.SpecialistAgent) (domain.SpecialistFinding, error) {
	clauseSnippets, err := r.clauses.RetrieveClauses(ctx, task, agent)
	if err != nil {
		return domain.SpecialistFinding{}, err
	}
	precedentSnippets, err := r.precedents.RetrievePrecedents(ctx, task, agent)
	if err != nil {
		return domain.SpecialistFinding{}, err
	}

	finding := domain.SpecialistFinding{
		Agent: agent,
	}

	switch agent {
	case domain.SpecialistAgentLegal:
		finding.Summary = "已完成法务条款初审，并结合标准条款与历史争议要点进行了交叉比对。"
		if containsAny(task.OriginalText, "乙方所在地法院") {
			finding.RiskItems = append(finding.RiskItems, buildRiskItem(
				domain.RiskLevelHigh,
				"争议解决地点对甲方不利",
				"合同将争议解决地点约定为乙方所在地法院，可能增加维权成本。",
				"建议调整为甲方所在地法院或双方认可的中立争议解决地。",
				domain.SpecialistAgentLegal,
				evidenceRefs(clauseSnippets, precedentSnippets),
			))
		}
		if containsAny(task.OriginalText, "源码归乙方", "源代码归乙方") {
			finding.RiskItems = append(finding.RiskItems, buildRiskItem(
				domain.RiskLevelHigh,
				"源代码归属存在重大风险",
				"合同显示源代码归乙方所有，可能影响后续系统维护和商业使用。",
				"建议明确开发成果、源代码和相关知识产权归甲方或按项目成果约定归属。",
				domain.SpecialistAgentLegal,
				evidenceRefs(clauseSnippets, precedentSnippets),
			))
		}
		if containsAny(task.OriginalText, "无违约金上限") {
			finding.RiskItems = append(finding.RiskItems, buildRiskItem(
				domain.RiskLevelMedium,
				"违约责任边界不清晰",
				"违约责任没有设置合理上限，可能造成不可预期的赔付风险。",
				"建议约定违约责任上限，并明确赔付范围。",
				domain.SpecialistAgentLegal,
				evidenceRefs(clauseSnippets, nil),
			))
		}
	case domain.SpecialistAgentFinance:
		finding.Summary = "已完成财务条款初审，并结合付款与开票规则进行了核对。"
		if containsAny(task.OriginalText, "一次性全款", "一次付清") {
			finding.RiskItems = append(finding.RiskItems, buildRiskItem(
				domain.RiskLevelHigh,
				"付款安排过于前置",
				"合同要求一次性全额付款，缺少与交付进度匹配的付款节点。",
				"建议拆分为首付款、里程碑付款和尾款，以降低履约风险。",
				domain.SpecialistAgentFinance,
				evidenceRefs(clauseSnippets, precedentSnippets),
			))
		}
		if !strings.Contains(task.OriginalText, "发票") {
			finding.RiskItems = append(finding.RiskItems, buildRiskItem(
				domain.RiskLevelMedium,
				"未明确发票安排",
				"合同中没有看到发票类型、开具时间或税率约定。",
				"建议补充发票类型、开票时间和税费承担规则。",
				domain.SpecialistAgentFinance,
				evidenceRefs(clauseSnippets, nil),
			))
		}
	case domain.SpecialistAgentBiz:
		finding.Summary = "已完成商务条款初审，并结合交付与验收范本进行了核对。"
		if containsAny(task.OriginalText, "单方面交付即视为验收", "交付即视为验收") {
			finding.RiskItems = append(finding.RiskItems, buildRiskItem(
				domain.RiskLevelMedium,
				"验收规则偏向单方",
				"合同将交付直接视为验收完成，可能削弱甲方的验收权利。",
				"建议增加验收周期、验收标准和整改流程。",
				domain.SpecialistAgentBiz,
				evidenceRefs(clauseSnippets, precedentSnippets),
			))
		}
		if !containsAny(task.OriginalText, "源码", "文档", "交付物") {
			finding.RiskItems = append(finding.RiskItems, buildRiskItem(
				domain.RiskLevelMedium,
				"交付范围不够完整",
				"合同未清晰列出源码、文档或明确交付物清单。",
				"建议补充交付清单、交付格式和交付时间表。",
				domain.SpecialistAgentBiz,
				evidenceRefs(clauseSnippets, nil),
			))
		}
	default:
		finding.Summary = "已完成系统初审。"
	}

	if len(finding.RiskItems) == 0 {
		finding.Summary = "当前没有发现需要立即升级处理的明显问题。"
	}

	return finding, nil
}

func buildRiskItem(level domain.RiskLevel, title, description, recommendation string, source domain.SpecialistAgent, refs []string) domain.RiskItem {
	return domain.RiskItem{
		ID:             strings.ReplaceAll(strings.ToLower(title), " ", "_") + "_" + time.Now().Format("150405.000000"),
		RiskLevel:      level,
		Title:          title,
		Description:    description,
		Recommendation: recommendation,
		SourceAgent:    source,
		EvidenceRefs:   refs,
		CreatedAt:      time.Now(),
	}
}

func evidenceRefs(groups ...[]domain.KnowledgeSnippet) []string {
	refs := make([]string, 0, 4)
	for _, group := range groups {
		for _, snippet := range group {
			refs = append(refs, snippet.Source+":"+snippet.ID)
		}
	}
	return refs
}

func containsAny(text string, values ...string) bool {
	for _, value := range values {
		if strings.Contains(text, value) {
			return true
		}
	}
	return false
}
