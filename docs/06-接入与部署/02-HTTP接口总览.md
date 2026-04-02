# HTTP 接口总览

## 公共接口

### `GET /healthz`

说明：健康检查  
鉴权：不需要

## 审查接口

### `POST /v1/reviews`

说明：创建审查任务  
鉴权：不需要  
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

### `GET /v1/reviews`

说明：列表查询  
鉴权：不需要

查询参数：

- `status`
- `contract_type`
- `q`
- `limit`

### `GET /v1/reviews/{taskID}`

说明：查看任务详情  
鉴权：不需要

### `GET /v1/reviews/{taskID}/timeline`

说明：查看任务时间线  
鉴权：不需要

### `GET /v1/reviews/{taskID}/versions`

说明：查看同一任务链的版本列表  
鉴权：不需要

### `GET /v1/reviews/{taskID}/report`

说明：查看结构化报告  
鉴权：不需要

### `GET /v1/reviews/{taskID}/report/export`

说明：导出报告  
鉴权：不需要

查询参数：

- `format=json`
- `format=markdown`

### `POST /v1/reviews/{taskID}/resume`

说明：提交人工复核结论  
鉴权：不需要  
幂等：支持 `Idempotency-Key`

请求字段：

| 字段 | 必填 | 说明 |
| :-- | :-- | :-- |
| `reviewer` | 否 | 处理人名称 |
| `action` | 是 | 如 `approved`、`needs_changes`、`rejected` |
| `notes` | 否 | 处理备注 |

### `POST /v1/reviews/{taskID}/rerun`

说明：从历史任务创建新版本审查  
鉴权：不需要  
幂等：支持 `Idempotency-Key`

## 后台接口

说明：全部位于 `/v1/admin/*`  
鉴权：如果配置了 `AEGIS_ADMIN_BEARER_TOKEN`，则必须带 `Authorization: Bearer <token>`

### `GET /v1/admin/overview`

说明：后台总览  
查询参数：

- `limit`

### `GET /v1/admin/queues/human-review`

说明：人工复核队列  
查询参数：

- `limit`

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

## 示例集合

可直接参考：

- [快速开始](./00-快速开始.md)
- `GET /openapi.yaml`
- `GET /openapi/openapi.yaml`
- [`examples/http/README.md`](../../examples/http/README.md)
