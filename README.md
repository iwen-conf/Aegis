# Aegis

<p align="center">
  <img alt="Go 1.26" src="https://img.shields.io/badge/Go-1.26-00ADD8?style=flat-square&logo=go&logoColor=white" />
  <img alt="Vue 3" src="https://img.shields.io/badge/Vue-3-42B883?style=flat-square&logo=vuedotjs&logoColor=white" />
  <img alt="Vite" src="https://img.shields.io/badge/Vite-8-646CFF?style=flat-square&logo=vite&logoColor=white" />
  <img alt="Hertz" src="https://img.shields.io/badge/Hertz-HTTP%20Server-0F766E?style=flat-square" />
  <img alt="Playwright" src="https://img.shields.io/badge/Playwright-E2E-2EAD33?style=flat-square&logo=playwright&logoColor=white" />
</p>

> 面向合同审查场景的协同审查系统。Aegis 将合同接收、自动审查、人工复核、报告交付与运行追踪整合到一条清晰、可落地的工作链路中。

## 一眼看懂

- 支持文本提交和文件上传创建审查任务，覆盖 `.txt`、`.docx` 与可复制文本的 `.pdf`
- 由法务、财务、商务三类能力并行审查，复杂结论可进入仲裁与人工复核
- 提供 Web 工作台、HTTP API、示例脚本与演示采集流程，便于接入、演示和验收
- 支持结构化结果、JSON 导出、Markdown 导出、版本链、时间线与运行态追踪
- 模型、检索、存储与通知能力可切换，便于按实际部署条件落地

## 适合用在什么场景

| 场景 | Aegis 提供的结果 |
| :-- | :-- |
| 合同受理 | 创建审查任务，接收合同文本或文件，并返回统一任务编号 |
| 自动审查 | 并行汇总法务、财务、商务结论，识别高风险与待确认问题 |
| 升级处理 | 对高风险或争议项进入仲裁与人工复核，避免系统直接拍板 |
| 结果交付 | 输出结构化报告，并支持 JSON / Markdown 导出 |
| 过程追踪 | 查看任务详情、运行态、最近任务、待处理队列、版本链与时间线 |
| 运营管理 | 通过工作台管理知识库、提示词、模型设置与总体运行情况 |

## 30 秒启动

### 仅启动 API

```bash
git clone git@github.com:iwen-conf/Aegis.git
cd Aegis

export AEGIS_AUTH_DISABLED=true
make run
```

默认地址：`http://127.0.0.1:8080`

健康检查：

```bash
make health
```

### 同时打开工作台

新开一个终端：

```bash
cd Aegis
make web-install
make web-dev
```

工作台默认地址：`http://127.0.0.1:5173`

### 快速走一遍完整闭环

```bash
make example-human-review
make example-dashboard
```

如果你只想快速确认当前版本是否完整可用，直接运行：

```bash
make verify
```

## 典型工作流

1. 通过 `POST /v1/reviews` 提交合同正文或上传文件。
2. 系统并行执行法务、财务、商务审查，并结合知识检索与确定性校验输出结论。
3. 对高风险或争议问题，系统会转入仲裁或人工复核，而不是直接给出最终判断。
4. 审查完成后，可以在工作台查看详情、运行态、时间线和版本链。
5. 最终结果可按结构化数据、JSON 或 Markdown 形式交付。

## 当前能力

### 审查与交付

- 合同审查：`POST /v1/reviews`
- 支持 `.txt`、`.docx`、可复制文本的 `.pdf`，单文件最大 `15 MB`
- 支持 `software_development_agreement` 与 `nda` 两类合同
- 输出结构化风险项、风险分级、处理建议与最终报告
- 支持 JSON 导出与 Markdown 导出

### 升级与追踪

- 支持待复核队列与人工处理提交
- 支持仲裁结论、人工复核闭环与运行态恢复
- 支持任务详情、列表、运行态、版本链与时间线
- 支持 `rerun` 创建新版本，并按 `root_task_id` 查询版本链

### 工作台与管理

- 可运行的前端工作台，覆盖总览、队列、合同列表、设置与仲裁工作区
- 知识库管理、提示词管理、模型设置、运行概况与待处理焦点
- 支持角色化口令与业务范围隔离
- 支持本地回退或 Redis 幂等保护的 Webhook 通知

## 常用命令

| 命令 | 作用 |
| :-- | :-- |
| `make run` | 启动后端服务 |
| `make health` | 检查服务健康状态 |
| `make test` | 运行 Go 测试 |
| `make verify` | 运行后端测试、前端构建与浏览器回归 |
| `make compose-up` | 启动本地依赖与服务 |
| `make web-install` | 安装前端依赖 |
| `make web-dev` | 启动前端开发服务器 |
| `make web-build` | 构建前端 |
| `make web-e2e` | 运行前端浏览器回归 |
| `make example-human-review` | 走通高风险人工复核闭环 |
| `make example-dashboard` | 查看最近任务与待复核队列视角 |
| `make example-demo-artifacts` | 采集演示产物 |

## 接口与示例

### 关键接口

- `POST /v1/reviews`：创建审查任务
- `GET /v1/reviews`：查询任务列表
- `GET /v1/reviews/:task_id`：查看任务详情
- `GET /v1/reviews/:task_id/runtime`：查看运行态
- `POST /v1/reviews/:task_id/resume`：提交人工复核结果
- `GET /v1/admin/overview`：查看后台总览

### 推荐示例

- [HTTP 示例总览](./examples/http/README.md)
- [JSON 创建审查任务](./examples/http/02-create-review-json.sh)
- [文件上传审查任务](./examples/http/03-create-review-upload.sh)
- [任务运行态查询](./examples/http/08-get-runtime.sh)
- [高风险任务创建](./examples/http/09-create-high-risk-json.sh)
- [人工复核提交](./examples/http/10-resume-review.sh)
- [人工复核闭环脚本](./examples/http/11-human-review-roundtrip.sh)
- [运行态队列视图](./examples/http/12-runtime-dashboard-view.sh)

## 文档导航

### 初次接入

- [快速开始](./docs/06-接入与部署/00-快速开始.md)
- [环境变量与后端选择](./docs/06-接入与部署/01-环境变量与后端选择.md)
- [HTTP 接口总览](./docs/06-接入与部署/02-HTTP接口总览.md)
- [本地部署基线](./docs/06-接入与部署/03-本地部署基线.md)

### 演示与验收

- [人工复核闭环演示](./docs/06-接入与部署/04-人工复核闭环演示.md)
- [演示与验收清单](./docs/06-接入与部署/05-演示与验收清单.md)
- [演示截图建议](./docs/06-接入与部署/06-演示截图建议.md)
- [演示产物归档规则](./docs/06-接入与部署/07-演示产物归档规则.md)
- [最终交付总览](./docs/06-接入与部署/08-最终交付总览.md)

### 深入阅读

- [文档索引](./docs/README.md)
- [项目定位与用户故事](./docs/00-业务与范围/00-项目定位与用户故事.md)
- [系统边界与审查范围](./docs/00-业务与范围/01-系统边界与审查范围.md)
- [主审查工作流](./docs/02-Workflow编排/00-主审查工作流.md)
- [变更记录](./CHANGELOG.md)

## 仓库结构

```text
.
├── cmd/aegis-api/         # 后端服务入口
├── internal/              # 领域、服务、工作流、基础设施实现
├── web/                   # Vue 3 工作台
├── examples/http/         # HTTP 示例脚本
├── docs/                  # 产品、架构、接入与部署文档
├── config/                # 默认配置、提示词与知识数据
└── releases/              # 发布说明与交付材料
```

<details>
  <summary>查看部署与配置要点</summary>

- 建议使用 `AEGIS_BEARER_TOKEN` 或 `AEGIS_AUTH_CONFIG_FILE` 保护接口访问；仅本地演示时才显式设置 `AEGIS_AUTH_DISABLED=true`
- 已开启访问保护时，`/v1/reviews*` 与 `/v1/admin/*` 都需要 Bearer Token；多业务范围账号还可以通过 `X-Aegis-Scope-ID` 指定业务范围
- 当前支持的模型提供方包括 `rulebased`、`openai_compatible`、`anthropic`、`gemini`、`xai`
- 当前支持的检索后端包括 `embedded`、`file`、`postgres`、`vectorstore`
- 写接口支持 `Idempotency-Key`，任务对象带 `version`，存储层已启用乐观并发保护

</details>

## 补充说明

- 如果没有配置口令或账号文件，且未显式设置 `AEGIS_AUTH_DISABLED=true`，服务会拒绝启动
- 单任务类响应会同时返回 `data` 和顶层 `runtime`，便于同时读取业务结果与运行态
- 后台总览会同步返回自动完成数、人工升级数和自动完成率，适合演示与验收场景核对
- 如果你要接入 `https://api-cliproxyapi.ezer.heiyu.space/v1` 上的 `gpt-5.4`，建议把 `AEGIS_LLM_TIMEOUT` 提高到 `120s`
