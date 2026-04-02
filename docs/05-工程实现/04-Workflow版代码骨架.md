# Workflow版代码骨架

## 说明

这份代码骨架的目标不是替代当前的 Graph 参考实现，而是提供一版更贴近 Eino 官方 `Workflow` API 的设计草图，便于后续真正落代码时收敛到字段映射和显式分支。

下面的代码是 **结构性示意**：

- 使用了官方文档里已经公开的 Workflow API 形态，例如 `NewWorkflow`、`AddInput`、`AddBranch`、`MapFields`、`WithNoDirectDependency`。
- 节点注册方法需要根据实际组件类型替换成 `AddLambdaNode`、`AddChatModelNode`、`AddToolsNode` 或 `AddGraphNode` 等具体实现。
- 重点是表达 Aegis 的字段映射和分支关系，不是给出一份可直接编译的最终代码。

## 推荐输入输出结构

```go
package workflow

import "github.com/project-aegis/internal/domain"

type ReviewWorkflowInput struct {
    TaskID       string
    ContractType string
    FileName     string
    FileBytes    []byte
}

type SpecialistFinding struct {
    Items []domain.RiskItem
}

type ReviewWorkflowOutput struct {
    FinalReport       string
    RiskItems         []domain.RiskItem
    NeedsHumanReview  bool
}

type ParseOutput struct {
    OriginalText string
    Blocks       map[string]string
}

type RuleOutput struct {
    ValidationErrors []string
    RuleHits         []string
}

type AggregateInput struct {
    Legal   SpecialistFinding
    Finance SpecialistFinding
    Biz     SpecialistFinding
    Rules   RuleOutput
}
```

## Workflow 骨架

```go
package workflow

import (
    "context"

    "github.com/cloudwego/eino/compose"
)

func BuildAegisReviewWorkflowSketch(
    ingestNode any,
    parseNode any,
    rulesNode any,
    legalNode any,
    financeNode any,
    bizNode any,
    aggregateNode any,
    notifyNode any,
    reportNode any,
) (compose.Runnable, error) {
    wf := compose.NewWorkflow[ReviewWorkflowInput, ReviewWorkflowOutput]()

    // 这里的 AddXXXNode 需要按节点真实类型替换。
    wf.AddLambdaNode("ingest", ingestNode).
        AddInput(compose.START)

    wf.AddLambdaNode("parse", parseNode).
        AddInput("ingest")

    wf.AddLambdaNode("rules", rulesNode).
        AddInput("parse")

    wf.AddLambdaNode("legal", legalNode).
        AddInput("parse").
        AddInput("rules", compose.ToField("RuleContext"))

    wf.AddLambdaNode("finance", financeNode).
        AddInput("parse").
        AddInput("rules", compose.ToField("RuleContext"))

    wf.AddLambdaNode("biz", bizNode).
        AddInput("parse")

    wf.AddLambdaNode("aggregate", aggregateNode).
        AddInput("legal", compose.ToField("Legal")).
        AddInput("finance", compose.ToField("Finance")).
        AddInput("biz", compose.ToField("Biz")).
        AddInput("rules", compose.ToField("Rules"))

    wf.AddBranch("aggregate", compose.NewGraphBranch(
        func(ctx context.Context, in ReviewWorkflowOutput) (string, error) {
            if in.NeedsHumanReview {
                return "notify", nil
            }
            return "report", nil
        },
        map[string]bool{
            "notify": true,
            "report": true,
        },
    ))

    wf.AddLambdaNode("notify", notifyNode).
        AddDependency("aggregate").
        AddInputWithOptions("aggregate", nil, compose.WithNoDirectDependency()).
        AddInput(compose.START, compose.MapFields("TaskID", "TaskID"))

    wf.AddLambdaNode("report", reportNode).
        AddInput("aggregate")

    wf.End().
        AddInput("report")

    return wf.Compile(context.Background())
}
```

## 这份骨架的价值

- 用 `AddInput` 明确表达字段来源，而不是全部依赖共享大状态。
- 用 `AddDependency` 和 `WithNoDirectDependency` 把控制流与数据流拆开。
- 用 `AddBranch` 明确“转人工”还是“直接出报告”的分支语义。
- 用 `AddLambdaNode / AddChatModelNode / AddGraphNode` 这类节点注册方式，给后续工程落地留出替换空间。

## 落地时需要继续细化的地方

- 将 `compose.Runnable` 替换为更精确的节点类型。
- 为 `notify` 后的恢复路径补齐显式 Resume 设计。
- 为 `legal / finance / biz` 三个专家节点定义稳定输入输出结构。
- 把 `report` 节点改成可同时消费系统结论和人工补充意见。
