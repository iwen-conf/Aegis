# Checkpoint与恢复机制

## 官方机制要点

根据 Eino 官方 `ADK: Agent Runner and Extension` 文档，Runner 支持显式中断、状态持久化和恢复，关键点包括：

- Agent 可以通过 `Interrupted Action` 主动中断运行。
- 如果 `RunnerConfig` 配置了 `CheckPointStore`，并且调用时提供 `WithCheckPointID`，Runner 会保存当前执行状态和中断信息。
- 后续可通过 `Runner.Resume` 使用同一个 `CheckPointID` 恢复运行。
- 被恢复的 Agent 需要实现 `ResumableAgent`。

## 与 Aegis 的关系

这套机制非常适合合同审查中的人工复核流程。因为高风险合同的人工介入本来就不是异常，而是业务闭环的一部分。

## 推荐中断时机

- 命中红线条款
- 检索依据不足，无法给出可信结论
- 多专家结论冲突且无法自动消解
- 外部依赖超时导致关键事实缺失

## 推荐 Checkpoint 内容

除了 Runner 自动保存的运行态，Aegis 还建议在业务状态中显式保留：

- `task_id`
- 当前阶段
- 待人工处理问题列表
- 已命中的高风险项
- 相关条款和依据引用
- 通知发送状态

这样即使后续 Runner 恢复成功，业务层也能继续给出完整上下文。

## 推荐设计

### CheckPointID 生成策略

- 使用稳定的合同审查任务标识，而不是临时随机串。
- 建议格式包含任务主键和流程版本，便于后续迁移。

### CheckPointStore 选择

- 如果当前系统已经使用 PostgreSQL 维护任务状态，可以优先封装数据库版本的 `CheckPointStore`。
- 如果追求低延迟，也可以先用 Redis，但要处理持久化和淘汰策略。

### 自定义类型注册

官方文档指出，ADK 使用 `gob` 序列化运行状态。因此自定义类型需要提前注册，推荐使用 `gob.RegisterName`，避免后续包路径和类型名变更导致恢复失败。

## Aegis 推荐恢复流程

1. 主 Workflow / Agent 运行到人工复核点。
2. 发出 `Interrupted Action`。
3. Runner 捕获中断并通过 `CheckPointStore` 保存状态。
4. 人工法务处理任务。
5. 业务系统调用 `Runner.Resume(checkPointID)` 恢复。
6. 恢复后的执行继续走报告生成和审计收口。

## 风险提示

- 不要把人工复核所需的关键字段只保存在内存里。
- 流程升级时要评估旧版本 Checkpoint 的兼容性。
- 恢复后的报告必须明确哪些结论来自系统，哪些来自人工裁决。
