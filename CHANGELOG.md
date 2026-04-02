# Changelog

All notable changes to this project will be documented in this file.

## [0.1.0] - 2026-04-03

### Added

- Initial runnable Go service under `cmd/aegis-api`
- Eino-based review orchestration with fan-out / fan-in specialist review flow
- Contract parsing for `.txt`, `.docx`, and text-based `.pdf`
- Review task creation, detail query, list query, report retrieval, report export, timeline, rerun, and version lineage APIs
- Admin overview and human-review queue APIs
- Knowledge management APIs for list, upsert, delete, and import
- Admin bearer-token protection for `/v1/admin/*`
- Webhook alert delivery with Redis-backed idempotent locking
- Configurable specialist reviewer backends: `rulebased`, `openai_compatible`
- Configurable retriever backends: `embedded`, `file`, `postgres`
- PostgreSQL task persistence and knowledge retrieval backends
- Redis checkpoint store and idempotency store
- Task timeline events, version lineage, optimistic concurrency control, and reentry guards
- OpenAPI specification served from the service
- Integration docs, deployment baseline docs, and runnable HTTP examples
- Local developer command surface via `Makefile`
- Docker deployment baseline via `Dockerfile`, `.dockerignore`, and `docker-compose.yml`

### Changed

- Replaced the earlier hand-written sequential review engine with a compiled Eino `compose.Graph`
- Externalized the default knowledge base into `config/knowledge/default.json`
- Split specialist review into a retriever-backed adapter instead of keeping specialist logic embedded in the rules package
- Standardized local startup, testing, formatting, and Compose workflows

### Reliability

- Added `Idempotency-Key` support for create, rerun, and resume write operations
- Added optimistic task version checks in both memory and PostgreSQL stores
- Added semantic conflict handling for rerun and resume operations
- Preserved safe local fallbacks for storage, alert delivery, retriever backend, and reviewer backend when external dependencies are not configured

### Documentation

- Added root `README.md`
- Added structured docs index and integration/deployment documentation
- Added OpenAPI entrypoints at `/openapi.yaml` and `/openapi/openapi.yaml`
