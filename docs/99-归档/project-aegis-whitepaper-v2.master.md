# Project Aegis（神盾计划）多智能体合同审查系统全景架构与工程白皮书

> 归档说明：本文件为历史白皮书母本，仅用于保留早期设计背景，不作为当前仓库的交付承诺或运行时行为说明。当前对外交付口径以 `README.md`、`docs/06-接入与部署/` 与 `tasks/todo.md` 中的最新复审记录为准。

**文档版本**：v2.0.0（Master Release）

**核心定位**：基于 ByteDance Eino 框架编排的工业级、多智能体合同法务风险审查中枢，支持人机协同（Human-in-the-Loop）流程。

## 第一部分：业务需求与功能规格（FSD）

### 1.1 业务愿景与用户故事

**目标**：在法务人工介入前，由多智能体组成的“虚拟审查委员会”在 1 分钟内完成交叉审查，过滤 80% 的标准化低级风险，并精准高亮需要人工定夺的复杂争议点。

- **US01 正向审查流**：法务专员上传外包合同，系统并发调度法务、财务、商务智能体，在 1 分钟内输出按风险等级定级的红黄绿牌审查报告。
- **US02 高危拦截流**：若触发知识产权垄断等红线条款，系统立即触发熔断挂起，通过即时通讯工具发送高危审批卡片，强制要求人类法务介入确认。
- **US03 确定性校验**：系统管理员配置底层纯逻辑校验规则，例如信用代码格式校验，先拦截低级错误，减少大模型算力消耗。

### 1.2 系统执行边界约束

- **格式白名单**：仅支持可复制文本的 `.docx`、`.txt` 和非图片类 `.pdf`，单文件最大 15 MB。
- **业务类型白名单**：仅支持 `Software_Development_Agreement`（软件外包）与 `NDA`（保密协议）。
- **行为边界限制**：系统仅具有 **审查** 与 **预警** 权限，严禁执行源文件修改、新合同生成或盖章审批流发起。

### 1.3 智能体审查规则矩阵

| 节点 / 智能体 | 审查域 | 红牌规则（High Risk） | 黄牌 / 绿牌规则（Med / Low Risk） |
| :-- | :-- | :-- | :-- |
| **规则引擎** | 企业资质 / 金额 | 抬头文字缺失；大小写金额不一致。 | 无 |
| **Legal Agent** | 管辖与违约 | 乙方所在地诉讼；无违约金上限；源码归属乙方。 | 未明确日违约金比例（黄）；明确甲方所在地法院（绿）。 |
| **Finance Agent** | 账期与发票 | 一次性全款；无首付款开发；未约定发票。 | 尾款 < 10%（黄）；账期 < 15 天（黄）；增值税专票且定税率（绿）。 |
| **Biz Agent** | 交付与验收 | 未包含源码 / 文档；缺乏具体交付物清单。 | 验收期 < 5 天（黄）；单方面交付即视为验收（黄）。 |

### 1.4 跨域冲突与悲观仲裁机制

- **跨域逻辑冲突**：聚合器（Aggregator）比对时间节点。若 `Finance Agent` 提取的付款节点早于 `Biz Agent` 提取的交付完成节点，触发“资金与进度倒挂”红牌。
- **模糊语义悲观容错**：针对“按行业惯例”“另行协商”等无法量化的表述，严禁智能体自行猜测，一律判定为红牌，并调用 RAG 工具检索地方法院败诉判例作为驳回依据。

## 第二部分：高层架构与工具链设计（HLD）

### 2.1 技术栈选型

- **编程语言**：Go 1.22+
- **智能体编排**：ByteDance Eino，基于 DAG 图计算状态机
- **持久化层**：PostgreSQL（JSONB 存储图状态，实现挂起与唤醒） + Redis（分布式锁与幂等性控制）
- **外挂基建**：Qdrant / Milvus，用于判例 RAG

### 2.2 智能体工具链契约

工具必须具备 **无状态性** 与 **幂等性**。

1. **事实校验类**
   `Enterprise_Credit_Query_Tool`：根据企业名调用天眼查接口校验存续状态，超时降级为“需人工核实”。
2. **知识检索类**
   `Standard_Contract_Clause_Tool`：检索公司内部标准合同条款模板并计算偏离度。
   `Judicial_Precedent_Search_Tool`：检索历史败诉判例。
3. **协同通知类**
   `IM_Webhook_Alert_Tool`：触发飞书 / 企微告警，必须受 Redis `SETNX` 保护，避免重复调用造成消息轰炸。

## 第三部分：核心领域模型与底层工程实现（LLD）

### 3.1 核心领域模型（Domain Entities）

图流转中的全局状态采用严格数据结构表示。为防止并发写入导致数据竞争，`ContractState` 必须使用并发原语保护共享字段。

```go
package domain

import (
    "sync"
    "time"
)

type RiskLevel int

const (
    RiskLevelLow    RiskLevel = 1
    RiskLevelMedium RiskLevel = 2
    RiskLevelHigh   RiskLevel = 3 // 强制触发挂起
)

type RiskItem struct {
    ID          string    `json:"id"`
    ClauseRef   string    `json:"clause_ref"`
    RiskLevel   RiskLevel `json:"risk_level"`
    Description string    `json:"description"`
    Suggestion  string    `json:"suggestion"`
    SourceAgent string    `json:"source_agent"`
    CreatedAt   time.Time `json:"created_at"`
}

type ContractState struct {
    TaskID           string            `json:"task_id"`
    OriginalText     string            `json:"original_text"`
    Blocks           map[string]string `json:"blocks"`
    mu               sync.Mutex
    RiskItems        []RiskItem `json:"risk_items"`
    Errors           []string   `json:"errors"`
    NeedsHumanReview bool       `json:"needs_human_review"`
}

func (s *ContractState) AppendRiskItem(item RiskItem) {
    s.mu.Lock()
    defer s.mu.Unlock()
    s.RiskItems = append(s.RiskItems, item)
}
```

### 3.2 依赖倒置端口契约（Port Interfaces）

```go
package ports

import (
    "context"

    "github.com/project-aegis/internal/domain"
)

type DocumentParser interface {
    Parse(ctx context.Context, fileData []byte, ext string) (map[string]string, error)
}

type LLMAgent interface {
    Analyze(ctx context.Context, prompt string, content string) ([]domain.RiskItem, error)
}

type StateStore interface {
    SaveState(ctx context.Context, taskID string, state *domain.ContractState) error
    LoadState(ctx context.Context, taskID string) (*domain.ContractState, error)
}
```

### 3.3 工具链防重与幂等实现（Idempotency Guarding）

```go
package infrastructure

import (
    "context"
    "fmt"
    "time"

    "github.com/cloudwego/eino/components/tool"
    "github.com/redis/go-redis/v9"
)

type IMWebhookToolParams struct {
    TaskID  string `json:"task_id"`
    Summary string `json:"summary"`
}

func NewIMWebhookAlertTool(rdb *redis.Client, webhookURL string) tool.BaseTool {
    return tool.NewTool(
        &tool.Config{Name: "send_im_alert", Description: "向人类法务发送高危告警"},
        func(ctx context.Context, params *IMWebhookToolParams) (string, error) {
            lockKey := fmt.Sprintf("lock:webhook:%s", params.TaskID)

            acquired, err := rdb.SetNX(ctx, lockKey, "locked", 12*time.Hour).Result()
            if err != nil {
                return "", fmt.Errorf("infrastructure error: lock validation failed")
            }
            if !acquired {
                return "Alert has already been sent successfully. Do not retry.", nil
            }

            if err := sendHTTPRequest(webhookURL, params); err != nil {
                rdb.Del(ctx, lockKey)
                return "", fmt.Errorf("dispatch failed, you may retry")
            }
            return "Alert sent successfully", nil
        },
    )
}
```

### 3.4 Eino DAG 图物理编排与容错（Graph Orchestration & Fallback）

```go
package workflow

import (
    "context"
    "time"

    "github.com/cloudwego/eino/compose"
    "github.com/project-aegis/internal/domain"
    "github.com/project-aegis/internal/ports"
)

func BuildAegisReviewGraph(
    parserNode compose.Runnable,
    legalNode compose.Runnable,
    financeNode compose.Runnable,
    bizNode compose.Runnable,
    aggregatorNode compose.Runnable,
    reporterNode compose.Runnable,
    suspendNode compose.Runnable,
) (compose.Runnable, error) {
    graph := compose.NewGraph[*domain.ContractState, *domain.ContractState]()

    _ = graph.AddNode("Parser", parserNode)
    _ = graph.AddNode("LegalAgent", legalNode)
    _ = graph.AddNode("FinanceAgent", financeNode)
    _ = graph.AddNode("BizAgent", bizNode)
    _ = graph.AddNode("Aggregator", aggregatorNode)
    _ = graph.AddNode("Reporter", reporterNode)
    _ = graph.AddNode("Suspend", suspendNode)

    _ = graph.AddEdge(compose.START, "Parser")
    _ = graph.AddEdge("Parser", "LegalAgent")
    _ = graph.AddEdge("Parser", "FinanceAgent")
    _ = graph.AddEdge("Parser", "BizAgent")

    _ = graph.AddEdge("LegalAgent", "Aggregator")
    _ = graph.AddEdge("FinanceAgent", "Aggregator")
    _ = graph.AddEdge("BizAgent", "Aggregator")

    _ = graph.AddBranch("Aggregator", func(ctx context.Context, state *domain.ContractState) (string, error) {
        state.mu.Lock()
        defer state.mu.Unlock()
        if state.NeedsHumanReview {
            return "route_suspend", nil
        }
        return "route_report", nil
    }, map[string]string{
        "route_suspend": "Suspend",
        "route_report":  "Reporter",
    })

    _ = graph.AddEdge("Reporter", compose.END)
    _ = graph.AddEdge("Suspend", compose.END)

    return graph.Compile()
}

func buildFinanceHandler(agent ports.LLMAgent) compose.Invokable {
    return func(ctx context.Context, state *domain.ContractState) (*domain.ContractState, error) {
        timeoutCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
        defer cancel()

        items, err := agent.Analyze(timeoutCtx, "...", state.OriginalText)
        if err != nil {
            state.AppendRiskItem(domain.RiskItem{
                RiskLevel:   domain.RiskLevelHigh,
                Description: "Finance Agent Timeout. Require manual verification on payment terms.",
                SourceAgent: "System_Fallback",
            })
            state.NeedsHumanReview = true
            return state, nil
        }

        for _, item := range items {
            state.AppendRiskItem(item)
        }
        return state, nil
    }
}
```
