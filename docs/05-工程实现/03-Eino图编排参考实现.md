# Eino图编排参考实现

## 说明

当前白皮书已经给出一版基于 Eino `Graph` 的参考实现。它仍然有价值，因为节点职责、并行关系、分支逻辑和失败降级策略都已经比较清晰。

在后续代码落地时，可以采用以下策略：

- 先保留该 Graph 版本作为可运行参考
- 再把字段映射和人工恢复能力逐步迁移到 Workflow 设计

## Graph 参考实现

```go
package workflow

import (
    "context"
    "time"

    "github.com/cloudwego/eino/compose"
    "github.com/project-aegis/internal/domain"
    "github.com/project-aegis/internal/ports"
)

// BuildAegisReviewGraph 编译包含人机协同分支的 Eino 计算图。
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

    // Fan-out: 并发调度三类专业 Agent。
    _ = graph.AddEdge("Parser", "LegalAgent")
    _ = graph.AddEdge("Parser", "FinanceAgent")
    _ = graph.AddEdge("Parser", "BizAgent")

    // Fan-in: 聚合结果进行冲突检测。
    _ = graph.AddEdge("LegalAgent", "Aggregator")
    _ = graph.AddEdge("FinanceAgent", "Aggregator")
    _ = graph.AddEdge("BizAgent", "Aggregator")

    // 条件分支：决定图的终点是生成报告还是挂起。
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

// buildFinanceHandler 展示如何封装 LLM 节点并实现硬性超时降级兜底。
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

## 这份参考实现说明了什么

- `Parser -> LegalAgent / FinanceAgent / BizAgent` 表达了标准审查流的并行分支。
- `Aggregator` 是跨域仲裁的中心，而不是简单的结果拼接器。
- `NeedsHumanReview` 是控制流的关键字段，决定流程是继续自动生成报告还是转入人工复核。
- 节点失败时写入系统降级风险项，而不是直接 `panic`，体现了生产级容错思路。

## 下一步演进建议

- 把字段级输入输出定义从共享大状态逐步收敛到更明确的 Workflow 映射。
- 为挂起恢复补齐显式检查点设计。
- 用回调把节点级执行轨迹纳入统一审计。
