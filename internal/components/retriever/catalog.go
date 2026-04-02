package retriever

import "gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/domain"

func DefaultCatalog() domain.KnowledgeCatalog {
	return domain.KnowledgeCatalog{
		Clauses: []domain.KnowledgeSnippet{
			{
				ID:      "clause_legal_jurisdiction",
				Title:   "争议解决条款范本",
				Source:  "标准条款库",
				Summary: "建议优先选择甲方所在地法院或双方认可的中立争议解决地。",
				Content: "争议解决条款应避免单方明显不利安排，优先采用甲方所在地法院或双方协商一致的仲裁机构。",
				Tags:    []string{"jurisdiction", "legal"},
				Agent:   domain.SpecialistAgentLegal,
			},
			{
				ID:      "clause_legal_ip",
				Title:   "开发成果与源代码归属范本",
				Source:  "标准条款库",
				Summary: "开发成果、源代码和相关知识产权应在合同中明确归属。",
				Content: "对定制开发项目，通常应明确开发成果、源代码、文档及衍生成果的归属和使用授权。",
				Tags:    []string{"ip", "source_code", "legal"},
				Agent:   domain.SpecialistAgentLegal,
			},
			{
				ID:      "clause_finance_payment",
				Title:   "分期付款条款范本",
				Source:  "标准条款库",
				Summary: "付款节点应与交付进度或验收里程碑相匹配。",
				Content: "付款安排建议设置首付款、阶段里程碑付款和尾款，避免一次性付款导致履约约束失衡。",
				Tags:    []string{"payment", "finance"},
				Agent:   domain.SpecialistAgentFinance,
			},
			{
				ID:      "clause_finance_invoice",
				Title:   "发票与税费条款范本",
				Source:  "标准条款库",
				Summary: "合同中应明确发票类型、开具时间和税费承担规则。",
				Content: "建议在合同中约定发票类型、开具时间、税率以及无法按期开票时的处理方式。",
				Tags:    []string{"invoice", "tax", "finance"},
				Agent:   domain.SpecialistAgentFinance,
			},
			{
				ID:      "clause_biz_delivery",
				Title:   "交付清单条款范本",
				Source:  "标准条款库",
				Summary: "合同应列明源码、文档、部署说明和交付时间表。",
				Content: "交付清单建议覆盖源码、文档、接口说明、部署手册和验收样例，并附交付时间表。",
				Tags:    []string{"delivery", "business"},
				Agent:   domain.SpecialistAgentBiz,
			},
			{
				ID:      "clause_biz_acceptance",
				Title:   "验收流程条款范本",
				Source:  "标准条款库",
				Summary: "合同应设置验收周期、整改流程和复验机制。",
				Content: "验收条款建议约定验收期限、验收标准、整改期限和复验流程，避免单方直接视为验收通过。",
				Tags:    []string{"acceptance", "business"},
				Agent:   domain.SpecialistAgentBiz,
			},
		},
		Precedents: []domain.KnowledgeSnippet{
			{
				ID:      "precedent_legal_jurisdiction",
				Title:   "争议解决地不利判例参考",
				Source:  "判例库",
				Summary: "争议解决地安排明显偏向一方时，可能显著抬高维权成本。",
				Content: "相关案件显示，争议解决地偏离项目履约和主要交易地点时，通常会放大诉讼与执行成本。",
				Tags:    []string{"jurisdiction", "precedent"},
				Agent:   domain.SpecialistAgentLegal,
			},
			{
				ID:      "precedent_legal_ip",
				Title:   "源代码归属争议判例参考",
				Source:  "判例库",
				Summary: "开发成果归属不清是软件项目纠纷的高发点。",
				Content: "多个软件开发争议案件表明，未明确约定源代码和成果归属时，后续维护和商业化使用很容易产生争议。",
				Tags:    []string{"ip", "source_code", "precedent"},
				Agent:   domain.SpecialistAgentLegal,
			},
			{
				ID:      "precedent_finance_prepay",
				Title:   "前置付款风险判例参考",
				Source:  "判例库",
				Summary: "付款节点明显早于交付节点时，常导致回款与履约纠纷失衡。",
				Content: "项目纠纷案例中，一次性全额付款或付款明显前置时，甲方在交付争议中的谈判空间通常明显下降。",
				Tags:    []string{"payment", "precedent"},
				Agent:   domain.SpecialistAgentFinance,
			},
			{
				ID:      "precedent_biz_acceptance",
				Title:   "验收标准不明判例参考",
				Source:  "判例库",
				Summary: "验收标准和流程不清容易导致交付争议久拖不决。",
				Content: "交付类争议案件中，验收标准、整改周期和双方确认流程不明确时，往往难以快速确认责任边界。",
				Tags:    []string{"acceptance", "precedent"},
				Agent:   domain.SpecialistAgentBiz,
			},
		},
	}
}
