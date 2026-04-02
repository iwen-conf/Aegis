# Aegis Delivery

## Documentation Review

- [x] Inspect the existing `docs/` source and extract its section structure.
- [x] Create a layered documentation tree for product, architecture, and engineering topics.
- [x] Archive the original compressed source with a correct extension and keep a readable master copy.
- [x] Verify the final file tree and cross-document navigation.
- [x] Reorganize the docs around Eino `Components / Workflow / Flow Integration / ADK / Engineering`.
- [x] Verify the refined docs tree and ensure all new links are valid.
- [x] Add Workflow-specific implementation guidance, Flow selection guidance, and ADK checkpoint/resume details based on official Eino docs.
- [x] Add concrete package-structure and phased delivery docs so the repository can move from design to implementation.

## Review

- Created a new `docs/` structure with product, architecture, engineering, and archive layers.
- Split the original whitepaper into focused Markdown files and added a root index for navigation.
- Archived the original gzip source as `project-aegis-whitepaper-v2.source.md.gz`.
- Verified the final Markdown link graph and confirmed there are no broken internal links.
- Refined the documentation tree to align with Eino official concepts instead of a generic architecture split.
- Added dedicated docs for Workflow design, Flow integration, ADK runtime control, and observability.
- Removed the stray `.DS_Store` file from `docs/`.
- Added Workflow mapping rules, ReAct versus Host Multi-Agent selection guidance, ADK checkpoint/resume notes, and a Workflow-oriented implementation skeleton.
- Added a recommended Go package layout and a phased implementation roadmap to bridge from documentation to repository scaffolding.

## MVP Plan

- [x] Initialize the Go module and create the baseline project directories.
- [x] Add base configuration, logging, and application bootstrap code.
- [x] Implement core domain models and ports for review tasks, risk items, reports, and checkpoints.
- [x] Implement in-memory infrastructure for task state and checkpoint storage.
- [x] Implement deterministic parser, rule evaluator, specialist review, aggregator, notifier, and reporter components.
- [x] Wire the initial review workflow service and expose HTTP endpoints for health, create review, query review, and resume review.
- [x] Format the codebase and run `go test ./...`.

## MVP Review

- Added a runnable Go service entrypoint under `cmd/aegis-api` with app bootstrap, config loading, and structured logging.
- Added the initial domain model, ports, in-memory task store, checkpoint store, and a deterministic review workflow.
- Added customer-facing HTTP endpoints for health, create review, query review, and resume review.
- Added placeholder package scaffolding for future `flow`, `adk`, `workflow/branch`, and `workflow/mapping` integration.
- Ran `gofmt -w $(find cmd internal -name '*.go' | sort)`.
- Ran `go test ./...` successfully.
- Verified live behavior with `go run ./cmd/aegis-api`, `GET /healthz`, `POST /v1/reviews`, and `POST /v1/reviews/{task_id}/resume`.

## Eino Integration Plan

- [x] Add the real `github.com/cloudwego/eino` dependency to the module.
- [x] Replace the hand-written sequential review engine with a compiled Eino `compose.Graph`.
- [x] Keep the existing API contract and tests passing after the orchestration swap.
- [x] Upgrade the current linear Eino graph into the documented fan-out / fan-in topology.
- [x] Introduce real retriever and model adapters behind the existing ports.

## Persistence Plan

- [x] Add PostgreSQL and Redis client dependencies.
- [x] Implement a PostgreSQL-backed task store using JSONB payload persistence.
- [x] Implement a Redis-backed checkpoint store with configurable TTL.
- [x] Wire storage selection into the application with memory fallback for local development.
- [x] Verify the project still formats, tests, and starts without external DSNs configured.

## Eino Integration Review

- Integrated `github.com/cloudwego/eino v0.8.6`.
- Replaced the local sequential engine with a real Eino `compose.Graph` in `internal/workflow/review`.
- Re-ran `go mod tidy`, `gofmt`, and `go test ./...` successfully after the integration.
- Re-verified live behavior with health, create review, and resume review requests after the Eino swap.
- Upgraded the graph from a linear chain to a real fan-out / fan-in topology: `rules -> legal/finance/business -> aggregate`.
- Added a stronger service-level assertion to confirm all three specialist findings reach the aggregator after fan-in.
- Split specialist review into a retriever-backed review adapter instead of keeping all specialist logic inside the rules package.

## Retrieval And Model Plan

- [x] Add domain and port types for knowledge snippets, clause retrieval, and precedent retrieval.
- [x] Implement a built-in knowledge library retriever for standard clauses and precedent references.
- [x] Implement a rule-based specialist reviewer under `internal/infrastructure/model` to act as the first model adapter.
- [x] Wire the retriever-backed reviewer into application startup and service tests.
- [x] Verify that API responses include evidence references from the knowledge layer.

## Retrieval And Model Review

- Added `KnowledgeSnippet` and new retriever ports in the domain and ports layers.
- Added a built-in retriever library in `internal/components/retriever` with standard clause and precedent snippets.
- Added a retriever-backed rule-based reviewer in `internal/infrastructure/model/rulebased`.
- Updated app wiring and tests so specialist findings now include `evidence_refs`.
- Re-ran `gofmt`, `go test ./...`, and verified a live review request returns evidence references in the API response.

## File Ingest Plan

- [x] Extend the review request model so it can carry either raw text or uploaded file bytes.
- [x] Upgrade the parser to support `.txt`, `.docx`, and text-extractable `.pdf`.
- [x] Update the review API to accept both `application/json` and `multipart/form-data`.
- [x] Add focused parser tests and verify both JSON and multipart review creation paths.

## File Ingest Review

- Extended the review service contract so `POST /v1/reviews` can ingest either JSON text content or uploaded files.
- Upgraded `internal/components/parser` to extract text from `.txt`, `.docx`, and `.pdf` inputs.
- Added parser unit tests for `.txt`, `.docx`, and invalid `.pdf` handling.
- Re-ran `gofmt` and `go test ./...`.
- Verified both JSON review creation and multipart file upload review creation with live HTTP requests.

## Query And History Plan

- [x] Add domain and store support for review list filters and task summaries.
- [x] Add list/query capability to both memory and PostgreSQL task stores.
- [x] Add service-layer support for list and history queries.
- [x] Expose a list endpoint with status, contract type, query, and limit filters.
- [x] Verify list filtering and ordering through tests and live HTTP requests.

## Query And History Review

- Added review list filter and summary models in the domain layer.
- Added `TaskStore.List(...)` and implemented it for both memory and PostgreSQL backends.
- Added `ReviewService.ListReviews(...)`.
- Exposed `GET /v1/reviews` with `status`, `contract_type`, `q`, and `limit` filters.
- Re-ran `gofmt`, `go test ./...`, and verified filtered list retrieval through a live HTTP request.

## Report Delivery Plan

- [x] Add dedicated report retrieval support in the service layer.
- [x] Add report export support for `json` and `markdown` formats.
- [x] Expose report retrieval and export endpoints on the HTTP API.
- [x] Add focused service tests for report lookup and export.
- [x] Verify live report retrieval and markdown export requests.

## Report Delivery Review

- Added report format and export models in the domain layer.
- Added Markdown rendering support in `internal/components/reporter`.
- Added `ReviewService.GetReport(...)` and `ReviewService.ExportReport(...)`.
- Exposed `GET /v1/reviews/{taskID}/report` and `GET /v1/reviews/{taskID}/report/export?format=...`.
- Re-ran `gofmt`, `go test ./...`, and verified live JSON report retrieval plus Markdown export.

## Admin Operations Plan

- [x] Add admin overview models for status counts, contract type counts, recent tasks, and human review queue.
- [x] Add service-layer support for admin overview and dedicated human-review queue retrieval.
- [x] Expose minimal admin endpoints for overview and queue management.
- [x] Add focused service tests for admin overview and queue behavior.
- [x] Verify live admin overview and queue requests.

## Admin Operations Review

- Added admin overview models in the domain layer.
- Added `ReviewService.GetAdminOverview(...)` and `ReviewService.ListHumanReviewQueue(...)`.
- Exposed `GET /v1/admin/overview` and `GET /v1/admin/queues/human-review`.
- Re-ran `gofmt`, `go test ./...`, and verified live overview and queue responses through HTTP requests.

## Alert Delivery Plan

- [x] Add configuration for webhook alert delivery and alert lock TTL.
- [x] Implement a Redis-backed webhook dispatcher with idempotent delivery.
- [x] Wire alert dispatcher selection into the application with a safe local fallback.
- [x] Add focused webhook dispatcher tests for idempotency and retry-after-failure.
- [x] Re-run formatting and full test verification.

## Alert Delivery Review

- Added `AEGIS_ALERT_WEBHOOK_URL` and `AEGIS_ALERT_LOCK_TTL` configuration.
- Added a real webhook dispatcher in `internal/infrastructure/webhook` backed by Redis `SETNX`-style idempotency.
- Updated app wiring so local development still uses the existing in-memory dispatcher when no webhook is configured.
- Added focused tests covering single-send behavior, retry after failed delivery, and payload generation.
- Re-ran `gofmt` and `go test ./...`, including the dedicated webhook package tests.

## LLM Adapter Plan

- [x] Add configurable model selection for specialist reviewers.
- [x] Keep `rulebased` as the default safe fallback path.
- [x] Implement an OpenAI-compatible reviewer adapter with prompt construction and JSON response parsing.
- [x] Add focused tests for prompt generation, response parsing, and config selection.
- [x] Re-run formatting and full test verification.

## LLM Adapter Review

- Added `AEGIS_LLM_PROVIDER`, `AEGIS_LLM_BASE_URL`, `AEGIS_LLM_API_KEY`, `AEGIS_LLM_MODEL`, and `AEGIS_LLM_TIMEOUT`.
- Added app-level reviewer selection in `internal/app/reviewer.go`.
- Added an OpenAI-compatible reviewer in `internal/infrastructure/model/openai`.
- Preserved the current retriever-backed `rulebased` reviewer as the default path when no external model is configured.
- Re-ran `gofmt` and `go test ./...`, including focused tests for the OpenAI-compatible reviewer and config selection.

## Retriever Backend Plan

- [x] Add configurable retriever backend selection in app config.
- [x] Externalize the default knowledge base into a file-backed catalog.
- [x] Keep an embedded retriever backend as the zero-config fallback path.
- [x] Add a PostgreSQL-backed knowledge retriever with schema bootstrap and seed loading.
- [x] Re-run formatting and full test verification.

## Retriever Backend Review

- Added `AEGIS_RETRIEVER_PROVIDER` and `AEGIS_KNOWLEDGE_FILE`.
- Added a committed default knowledge catalog at `config/knowledge/default.json`.
- Refactored `internal/components/retriever` to support catalog-based, embedded, and file-backed retrievers.
- Added a PostgreSQL-backed knowledge retriever in `internal/infrastructure/postgres/knowledge_retriever.go`.
- Added app-level retriever backend selection in `internal/app/retriever.go`.
- Re-ran `gofmt` and `go test ./...`, including focused retriever package tests.

## Knowledge Management Plan

- [x] Add a shared knowledge store interface for list, upsert, delete, replace, and summary operations.
- [x] Extend embedded and file-backed retrievers to support runtime knowledge management.
- [x] Extend the PostgreSQL retriever to support knowledge CRUD and bulk replacement.
- [x] Add a knowledge service and admin knowledge management endpoints.
- [x] Re-run formatting and full test verification.

## Knowledge Management Review

- Added `KnowledgeStore` and related domain models for knowledge categories, filters, catalogs, and summaries.
- Extended retriever backends so `embedded`, `file`, and `postgres` all support knowledge management operations.
- Added `KnowledgeService` for list, upsert, delete, import, and summary flows.
- Wired knowledge management into the app and exposed admin knowledge APIs in the HTTP layer.
- Re-ran `gofmt` and `go test ./...` after the knowledge management changes.

## Knowledge Admin API Plan

- [x] Expose admin knowledge endpoints for list, upsert, delete, and import flows.
- [x] Support both JSON and multipart import parsing for knowledge catalogs.
- [x] Add focused service coverage for knowledge CRUD behavior.
- [x] Re-run formatting and full test verification.
- [x] Verify live knowledge API requests.

## Knowledge Admin API Review

- Exposed `GET /v1/admin/knowledge`, `POST /v1/admin/knowledge`, `DELETE /v1/admin/knowledge/{snippetID}`, and `POST /v1/admin/knowledge/import`.
- Added import parsing for both JSON payloads and multipart JSON file uploads.
- Added service-level knowledge CRUD coverage.
- Re-ran `gofmt` and `go test ./...`.
- Verified live list, upsert, delete, and import requests against the running service.

## Persistence Review

- Added `github.com/jackc/pgx/v5/pgxpool` and `github.com/redis/go-redis/v9`.
- Added a PostgreSQL task store in `internal/infrastructure/postgres` with JSONB payload persistence and optional schema bootstrap.
- Added a Redis checkpoint store in `internal/infrastructure/redis` with URL-based configuration and TTL control.
- Updated `internal/app` to choose PostgreSQL and Redis when configured, and otherwise fall back to the existing in-memory stores.
- Re-ran `gofmt`, `go test ./...`, and `go run ./cmd/aegis-api` successfully in memory fallback mode.
