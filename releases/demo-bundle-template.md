# Aegis Demo Bundle Template

发布日期：2026-04-03

## 使用说明

这份模板用于整理 Aegis 的演示或提审材料。推荐在完成下面动作后再填充正文：

1. 运行 `make example-demo-artifacts`
2. 根据 [演示截图建议](../docs/06-接入与部署/06-演示截图建议.md) 补齐截图
3. 将 JSON / Markdown 产物与截图放入统一目录

## 推荐目录

```text
demo-bundle/
  screenshots/
  artifacts/
  notes.md
```

## 核心结论

- 服务已可完成从高风险任务创建到人工复核提交再到最终报告输出的完整闭环
- 单任务响应已统一提供 `runtime`
- 列表、人工复核队列和后台总览摘要已统一提供 `runtime` 快照
- 人工复核等待阶段已稳定呈现 `status=awaiting_human_review` 与 `current_stage=human_review`

## 建议附带截图

1. 健康检查成功结果
2. 高风险任务创建结果
3. 运行态查询结果
4. 队列或工作台视图
5. 人工复核提交结果
6. 最终结构化报告
7. 最终 Markdown 报告

## 建议附带产物

- `01-create.json`
- `02-runtime-before.json`
- `03-list-reviews.json`
- `04-dashboard.txt`
- `05-resume.json`
- `06-runtime-after.json`
- `07-report.json`
- `08-report.md`

## 讲解重点

### 1. 风险识别

- 系统能识别争议解决地点、付款安排、成果归属、模糊条款等高风险问题

### 2. 运行态可读

- 通过 `runtime` 可以直接判断当前任务是否等待人工处理，以及下一步动作是什么

### 3. 人工复核闭环

- 人工处理后，系统会把处理意见写入最终报告

### 4. 结果可交付

- 结构化 JSON 报告适合程序接入
- Markdown 报告适合人工阅读、归档和转发

## 可引用文档

- [人工复核闭环演示](../docs/06-接入与部署/04-人工复核闭环演示.md)
- [演示与验收清单](../docs/06-接入与部署/05-演示与验收清单.md)
- [演示截图建议](../docs/06-接入与部署/06-演示截图建议.md)
- [HTTP 示例说明](../examples/http/README.md)
