# Changelog

All notable changes to this project will be documented in this file.

## [0.1.4] - 2026-04-03

### Added

- Unified review runtime projection across task detail, task runtime, summary lists, queue views, and admin overview
- Dedicated `GET /v1/reviews/{taskID}/runtime` endpoint
- Stable review checkpoint ID helpers plus resume validation helpers
- Queue/dashboard-style and human-review roundtrip HTTP example scripts
- Demo artifact capture script and demo bundle template
- Screenshot guidance and demo/acceptance checklist docs

### Changed

- Task-oriented HTTP responses now include a top-level `runtime` field while preserving the existing `data` payload
- Review summaries now include a shared runtime snapshot
- Human-review waiting tasks now keep `current_stage=human_review` until manual handling is completed
- OpenAPI specs now describe shared response schemas instead of path-only descriptions

### Reliability

- Added checkpoint invalid / mismatch handling during manual resume
- Added a sync test to keep the root OpenAPI spec and embedded HTTP spec aligned
- Re-verified the full high-risk human-review roundtrip against a live local service

### Documentation

- Added human-review roundtrip guide, demo checklist, screenshot guidance, and updated examples/README navigation

## [0.1.3] - 2026-04-03

### Documentation

- Added repository-local release notes for `v0.1.3`
- Updated the release notes index to point at the newest patch version
- Aligned the changelog with the latest release-notes state

## [0.1.2] - 2026-04-03

### Added

- Repository-local release notes for `v0.1.1`
- Release notes index under `releases/`

### Changed

- Refined the repository landing page and release-note navigation

### Documentation

- Added release-page-ready notes as reusable repository artifacts

## [0.1.0] - 2026-04-03

### Added

- Initial runnable Go service under `cmd/aegis-api`
- Eino-based contract review orchestration with specialist fan-out and aggregate fan-in
- Contract parsing for `.txt`, `.docx`, and text-based `.pdf`
- Review task APIs for create, detail, list, timeline, rerun, resume, and version lineage
- Structured report retrieval and export in `json` and `markdown`
- Admin overview and human-review queue APIs
- Knowledge management APIs for list, upsert, delete, and import
- Bearer-token protection for `/v1/admin/*`
- Redis-backed webhook alert delivery with idempotent locking
- Configurable specialist reviewer backends: `rulebased`, `openai_compatible`, `anthropic`, `gemini`, `xai`
- Configurable retriever backends: `embedded`, `file`, `postgres`
- PostgreSQL task persistence and knowledge retrieval
- Redis checkpoint store and idempotency store
- Task timeline events, optimistic concurrency control, and reentry guards
- Static OpenAPI specification served from the running service
- Integration docs, deployment docs, and runnable HTTP examples
- Local developer command surface via `Makefile`
- Docker deployment baseline via `Dockerfile`, `.dockerignore`, and `docker-compose.yml`

### Changed

- Replaced the earlier sequential review engine with a compiled Eino `compose.Graph`
- Externalized the default knowledge base into `config/knowledge/default.json`
- Split specialist review into retriever-backed reviewer adapters instead of embedding specialist logic in the rules package
- Standardized local run, test, build, and compose workflows

### Reliability

- Added `Idempotency-Key` support for create, rerun, and resume write operations
- Added optimistic task version checks in memory and PostgreSQL stores
- Added semantic conflict handling for rerun and resume operations
- Preserved safe local fallbacks for storage, alert delivery, retriever backend, and reviewer backend when external dependencies are not configured

### Documentation

- Added root `README.md`
- Added structured docs index and integration/deployment documentation
- Added OpenAPI entrypoints at `/openapi.yaml` and `/openapi/openapi.yaml`
