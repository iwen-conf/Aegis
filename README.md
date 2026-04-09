# Aegis

合同审查服务。当前仓库已经具备可运行的后端和前端工作台，覆盖合同上传与解析、并行专家审查、人工复核、报告导出、后台管理、知识库管理、时间线审计、版本链、Webhook 通知，以及模型和检索后端切换。

## 当前能力

- 合同审查：`POST /v1/reviews`
- 文件上传：支持 `.txt`、`.docx`、文本型 `.pdf`，单个文件最大 `15 MB`
- 任务查询：详情、运行态、列表、时间线、版本链
- 报告交付：结构化报告、JSON 导出、Markdown 导出
- 人工复核：待复核队列、人工处理提交
- 后台接口：总览、知识库管理
- 专家提示词管理：运行时调整法务、财务、商务专家口径
- 访问控制：支持角色化口令和业务范围隔离
- 通知：本地回退或 Redis 幂等保护的 Webhook
- 模型：`rulebased`、`openai_compatible`、`anthropic`、`gemini`、`xai`
- 外部模型韧性：限流、指数退避重试、失败后降级为基础复核
- 检索：`embedded`、`file`、`postgres`、`vectorstore`，统一走关键词提炼、候选筛选和块级重排，并支持可切换的 embedding provider 与向量/混合召回

## 快速启动

最小运行方式：

```bash
export AEGIS_AUTH_DISABLED=true
make run
```

健康检查：

```bash
make health
```

运行测试：

```bash
make test
```

运行完整验证：

```bash
make verify
```

完整本地依赖：

```bash
make compose-up
```

## 常用文档

- [文档索引](./docs/README.md)
- [变更记录](./CHANGELOG.md)
- [快速开始](./docs/06-接入与部署/00-快速开始.md)
- [环境变量与后端选择](./docs/06-接入与部署/01-环境变量与后端选择.md)
- [HTTP 接口总览](./docs/06-接入与部署/02-HTTP接口总览.md)
- [本地部署基线](./docs/06-接入与部署/03-本地部署基线.md)
- [人工复核闭环演示](./docs/06-接入与部署/04-人工复核闭环演示.md)
- [演示与验收清单](./docs/06-接入与部署/05-演示与验收清单.md)
- [演示截图建议](./docs/06-接入与部署/06-演示截图建议.md)
- [演示产物归档规则](./docs/06-接入与部署/07-演示产物归档规则.md)
- [最终交付总览](./docs/06-接入与部署/08-最终交付总览.md)
- [提交前检查清单](./docs/06-接入与部署/09-提交前检查清单.md)

## 示例请求

- [HTTP 示例说明](./examples/http/README.md)
- [JSON 创建审查任务](./examples/http/02-create-review-json.sh)
- [文件上传审查任务](./examples/http/03-create-review-upload.sh)
- [任务运行态查询](./examples/http/08-get-runtime.sh)
- [高风险任务创建](./examples/http/09-create-high-risk-json.sh)
- [人工复核提交](./examples/http/10-resume-review.sh)
- [人工复核闭环脚本](./examples/http/11-human-review-roundtrip.sh)
- [运行态队列视图](./examples/http/12-runtime-dashboard-view.sh)
- [演示产物采集脚本](./examples/http/13-capture-demo-artifacts.sh)
- [演示 bundle 打包脚本](./examples/http/14-package-demo-bundle.sh)
- [v0.1.4 commit plan](./releases/v0.1.4-commit-plan.md)
- [v0.1.4 PR 摘要](./releases/v0.1.4-pr-summary.md)
- [后台总览请求](./examples/http/06-admin-overview.sh)
- [知识库列表请求](./examples/http/07-knowledge-list.sh)

## 关键说明

- 可以继续使用 `AEGIS_BEARER_TOKEN` 作为单一管理员口令；也可以改用 `AEGIS_AUTH_CONFIG_FILE` 配置多账号、多角色和业务范围隔离。
- 如果没有配置口令或账号文件，服务会拒绝启动；仅本地演示时，才应显式设置 `AEGIS_AUTH_DISABLED=true`。
- 开启访问保护后，审查接口 `/v1/reviews*` 和后台接口 `/v1/admin/*` 都需要 Bearer Token；多业务范围账号还可以通过 `X-Aegis-Scope-ID` 指定本次操作的业务范围。
- 写接口支持 `Idempotency-Key`。
- 任务对象带 `version`，存储层已启用乐观并发保护。
- 审查任务支持 `rerun` 创建新版本，并可按 `root_task_id` 查看版本链。
- 单任务类响应会同时返回 `data` 和顶层 `runtime`；列表、版本链、人工复核队列和后台总览中的摘要项也带 `runtime` 快照。
- 后台总览会同步返回自动完成数、人工升级数和当前自动完成率，便于核对实际过滤效果。
- 如果你要接入 `https://api-cliproxyapi.ezer.heiyu.space/v1` 上的 `gpt-5.4`，建议把 `AEGIS_LLM_TIMEOUT` 提高到 `120s`；这组配置已验证通过文本提交、文件上传、人工复核和新版本创建。
