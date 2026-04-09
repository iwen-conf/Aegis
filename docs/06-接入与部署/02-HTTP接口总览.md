# HTTP 接口总览

## 公共接口

### `GET /healthz`

说明：健康检查  
鉴权：不需要

## 响应约定

任务相关接口默认遵循以下返回结构：

```json
{
  "message": "已返回当前审查结果。",
  "data": {},
  "runtime": {
    "task_id": "review_xxx",
    "status": "awaiting_human_review",
    "current_stage": "human_review",
    "needs_human_review": true,
    "resume_action": "submit_human_review"
  }
}
```

说明：

- `data` 承载任务详情、单任务结果或列表结果本体。
- `runtime` 只出现在单任务类响应中，用于表达统一运行态。
- 列表、版本链、人工复核队列和后台总览里的每个摘要项，在各自的 `data.items[*]`、`recent_items[*]`、`human_review_queue[*]` 下也带 `runtime` 快照。

## 审查接口

### `POST /v1/reviews`

说明：创建审查任务  
鉴权：未配置 `AEGIS_BEARER_TOKEN` 时不需要；已配置时必须带 `Authorization: Bearer <token>`  
幂等：支持 `Idempotency-Key`

请求方式：

- `application/json`
- `multipart/form-data`

JSON 字段：

| 字段 | 必填 | 说明 |
| :-- | :-- | :-- |
| `contract_name` | 是 | 合同名称 |
| `contract_type` | 否 | `software_development_agreement` 或 `nda` |
| `content` | 是 | 合同正文 |

文件上传字段：

| 字段 | 必填 | 说明 |
| :-- | :-- | :-- |
| `contract_name` | 是 | 合同名称 |
| `contract_type` | 否 | 合同类型 |
| `file` | 是 | `.txt`、`.docx`、`.pdf` |

补充约束：

- 单个上传文件最大 `15 MB`。

### `GET /v1/reviews`

说明：列表查询  
鉴权：未配置 `AEGIS_BEARER_TOKEN` 时不需要；已配置时必须带 `Authorization: Bearer <token>`

查询参数：

- `status`
- `contract_type`
- `arbitration_applied`
- `arbitration_feedback`
- `contract_id`
- `project_id`
- `q`
- `limit`

返回特点：

- `data.items[*]` 为任务摘要。
- 每个摘要项都带 `runtime` 字段，可直接驱动列表页状态展示和下一步动作判断。

### `GET /v1/reviews/{taskID}`

说明：查看任务详情  
鉴权：未配置 `AEGIS_BEARER_TOKEN` 时不需要；已配置时必须带 `Authorization: Bearer <token>`

### `GET /v1/reviews/{taskID}/runtime`

说明：查看任务统一运行态  
鉴权：未配置 `AEGIS_BEARER_TOKEN` 时不需要；已配置时必须带 `Authorization: Bearer <token>`

适用场景：

- 只想轮询当前状态，不需要重复拉整份任务详情。
- 前端需要读取 `resume_action` 来决定是否展示人工处理入口。

### `GET /v1/reviews/{taskID}/timeline`

说明：查看任务时间线  
鉴权：未配置 `AEGIS_BEARER_TOKEN` 时不需要；已配置时必须带 `Authorization: Bearer <token>`

### `GET /v1/reviews/{taskID}/versions`

说明：查看同一任务链的版本列表  
鉴权：未配置 `AEGIS_BEARER_TOKEN` 时不需要；已配置时必须带 `Authorization: Bearer <token>`

### `GET /v1/reviews/{taskID}/report`

说明：查看结构化报告  
鉴权：未配置 `AEGIS_BEARER_TOKEN` 时不需要；已配置时必须带 `Authorization: Bearer <token>`

### `GET /v1/reviews/{taskID}/report/export`

说明：导出报告  
鉴权：未配置 `AEGIS_BEARER_TOKEN` 时不需要；已配置时必须带 `Authorization: Bearer <token>`

查询参数：

- `format=json`
- `format=markdown`

### `POST /v1/reviews/{taskID}/resume`

说明：提交人工复核结论  
鉴权：未配置 `AEGIS_BEARER_TOKEN` 时不需要；已配置时必须带 `Authorization: Bearer <token>`  
幂等：支持 `Idempotency-Key`

请求字段：

| 字段 | 必填 | 说明 |
| :-- | :-- | :-- |
| `reviewer` | 否 | 处理人名称 |
| `action` | 是 | 如 `approved`、`needs_changes`、`rejected` |
| `notes` | 否 | 处理备注 |
| `arbitration_feedback` | 条件必填 | 当任务已经触发仲裁时必填，可选值为 `correct`、`insufficient`、`wrong` |

### `POST /v1/reviews/{taskID}/rerun`

说明：从历史任务创建新版本审查  
鉴权：配置了访问口令时必须带 `Authorization: Bearer <token>`；如果未配置口令，只有在显式开启 `AEGIS_AUTH_DISABLED=true` 的本地演示模式下才允许访问  
幂等：支持 `Idempotency-Key`

## 后台接口

说明：全部位于 `/v1/admin/*`  
鉴权：如果配置了 `AEGIS_BEARER_TOKEN`（或兼容变量 `AEGIS_ADMIN_BEARER_TOKEN`），则必须带 `Authorization: Bearer <token>`；多业务范围账号可额外带 `X-Aegis-Scope-ID`

### `GET /v1/admin/overview`

说明：后台总览  
查询参数：

- `limit`

返回特点：

- `recent_items[*]` 和 `human_review_queue[*]` 都带 `runtime` 快照。
- `automation_counts` 会返回自动完成数、人工升级数、仲裁命中情况，以及人工回写的仲裁反馈统计。

### `GET /v1/admin/queues/human-review`

说明：人工复核队列  
查询参数：

- `limit`

返回特点：

- `data.items[*].runtime.resume_action` 固定为 `submit_human_review`，可直接作为工作台待办动作。

### `GET /v1/admin/knowledge`

说明：知识库列表  
查询参数：

- `category`
- `agent`
- `q`
- `limit`

### `POST /v1/admin/knowledge`

说明：新增或更新知识片段

请求体：

```json
{
  "category": "clause",
  "snippet": {
    "id": "custom_clause_demo",
    "title": "自定义条款",
    "source": "运营后台",
    "summary": "摘要",
    "content": "内容",
    "tags": ["payment"],
    "agent": "finance"
  }
}
```

### `DELETE /v1/admin/knowledge/{snippetID}?category=...`

说明：删除知识片段

### `POST /v1/admin/knowledge/import`

说明：整库导入知识目录  
支持：

- `application/json`
- `multipart/form-data` 上传 JSON 文件

### `GET /v1/admin/settings/llm`

说明：读取当前服务端生效的模型设置  
返回特点：

- `provider` 表示当前是 `rulebased`、`openai_compatible`、`anthropic`、`gemini` 还是 `xai`
- `api_key_configured` 只表示是否已保存访问密钥，不会回传密钥明文

### `PUT /v1/admin/settings/llm`

说明：保存模型设置并立即生效  
常见字段：

- `provider`
- `base_url`
- `api_key`
- `model`
- `agent_profiles`
- `keep_existing_api_key`
- `clear_api_key`

### `POST /v1/admin/settings/llm/models`

说明：按当前输入的模型服务地址和访问密钥读取可用模型列表  
适用场景：

- 工作台设置页点击“读取模型”
- 工作台为某位专家的独立档案读取模型
- 对接新的 OpenAI 兼容服务时先确认可用模型名

## 示例集合

可直接参考：

- [快速开始](./00-快速开始.md)
- [提交前检查清单](./09-提交前检查清单.md)
- [`examples/http/README.md`](../../examples/http/README.md)
