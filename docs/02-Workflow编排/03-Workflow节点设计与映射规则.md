# Workflow节点设计与映射规则

## 官方能力要点

根据 Eino 官方 `Workflow 编排框架` 文档，Workflow 与 Graph 处于同一层级，但具备两个对 Aegis 很关键的特性：

- **字段级映射**：节点输入可以由任意前驱节点的任意输出字段组合而成。
- **控制流与数据流分离**：执行顺序和字段传递可以拆开表达。

这正好适合合同审查这种“节点很多、字段很多、并行很多、人工中断很多”的场景。

## Aegis 推荐节点设计

| 节点 | 主要职责 | 输入重点 | 输出重点 |
| :-- | :-- | :-- | :-- |
| `ingest` | 接入任务并初始化元信息 | 文件元信息、合同内容 | `task_id`、`contract_type` |
| `parse` | 解析合同文本并切块 | 原始文件 | `original_text`、`blocks` |
| `rules` | 执行确定性规则校验 | `blocks`、合同类型 | `rule_hits`、`validation_errors` |
| `legal` | 法务审查 | 条款块、标准条款、判例依据 | `legal_findings` |
| `finance` | 财务审查 | 条款块、支付节点、开票规则 | `finance_findings` |
| `biz` | 商务审查 | 条款块、交付与验收上下文 | `biz_findings` |
| `aggregate` | 跨域聚合与仲裁 | 三条专家结果、规则结果 | `risk_items`、`needs_human_review` |
| `notify` | 发送人工复核通知 | `task_id`、高风险摘要 | `alert_status` |
| `report` | 生成最终报告 | `risk_items`、依据和人工意见 | `final_report` |

## 推荐 Workflow API 使用方式

### 1. 创建 Workflow

```go
wf := compose.NewWorkflow[ReviewWorkflowInput, ReviewWorkflowOutput]()
```

### 2. 为节点添加字段输入

官方文档中，Workflow 节点通过 `AddInput` 添加字段映射。Aegis 里推荐这样使用：

- 用 `compose.MapFields("源字段", "目标字段")` 映射同层字段。
- 用 `compose.MapFieldPaths([]string{"A", "B"}, []string{"C"})` 映射嵌套字段。
- 用 `compose.ToField("字段名")` 把整段输出映射到目标字段。

### 3. 分离控制流和数据流

当某个节点只需要“执行顺序”而不需要前驱输出时，使用：

- `AddDependency(fromNodeKey)` 表达纯控制依赖。

当某个节点需要“引用某个前驱或 START 的字段”，但不希望形成直接控制依赖时，使用：

- `AddInputWithOptions(..., compose.WithNoDirectDependency())`

这对 Aegis 很重要，因为：

- `notify` 节点常常只依赖 `aggregate` 的控制结果；
- 某些节点可能需要复用 `START` 或 `parse` 的字段，但不想把执行关系绑死在这条数据线上。

## 分支设计建议

Eino 官方文档说明，Workflow 的 `Branch` 与 Graph 的 `AllPredecessor` 分支语义接近，但在 Workflow 中：

- Branch 负责控制流选择。
- Branch 下游节点的输入需要自行通过 `AddInput` 或 `AddInputWithOptions` 显式指定。

对 Aegis 来说，推荐的分支是：

- `aggregate -> branch`
- 分支结果进入 `report` 或 `notify`
- `notify` 后等待人工处理，再恢复到后续报告节点

## 静态值配置建议

Workflow 允许通过 `SetStaticValue` 给节点注入静态值。这在 Aegis 中适合用来注入：

- 风险阈值
- 审查模式
- 标准合同类型
- 固定的 Prompt 版本号

不要把频繁变化、需要审计的业务值伪装成静态值。那类信息应继续显式放进 Workflow 输入结构。

## 流式处理建议

官方文档也提供了 Workflow 的流式字段映射能力。Aegis 当前主审查流更适合非流式整体验证，但在两个场景下可以考虑引入流式：

- 长报告分段输出
- 人工会商场景中的中间推理展示

如果后续接入流式节点，需要特别注意：

- 流字段映射的校验约束和普通字段不同；
- 静态值在流中不保证总是第一帧到达；
- 需要在消费侧正确 `Close` 流，避免资源泄漏。
