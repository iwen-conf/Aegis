# Aegis

多智能体合同审查服务。当前仓库已经具备一套可运行的后端骨架，覆盖合同上传与解析、审查工作流、人工复核、报告导出、后台管理、知识库管理、时间线审计、版本链、Webhook 通知，以及模型和检索后端切换。

## 当前能力

- 合同审查：`POST /v1/reviews`
- 文件上传：支持 `.txt`、`.docx`、文本型 `.pdf`
- 任务查询：详情、列表、时间线、版本链
- 报告交付：结构化报告、JSON 导出、Markdown 导出
- 人工复核：待复核队列、人工处理提交
- 后台接口：总览、知识库管理
- 通知：本地回退或 Redis 幂等保护的 Webhook
- 模型：`rulebased` 或 `openai_compatible`
- 检索：`embedded`、`file`、`postgres`

## 快速启动

最小运行方式：

```bash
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

## 示例请求

- [HTTP 示例说明](./examples/http/README.md)
- [JSON 创建审查任务](./examples/http/02-create-review-json.sh)
- [文件上传审查任务](./examples/http/03-create-review-upload.sh)
- [后台总览请求](./examples/http/06-admin-overview.sh)
- [知识库列表请求](./examples/http/07-knowledge-list.sh)

## 关键说明

- 后台接口 `/v1/admin/*` 可通过 `AEGIS_ADMIN_BEARER_TOKEN` 启用 Bearer Token 鉴权。
- 写接口支持 `Idempotency-Key`。
- 任务对象带 `version`，存储层已启用乐观并发保护。
- 审查任务支持 `rerun` 创建新版本，并可按 `root_task_id` 查看版本链。
