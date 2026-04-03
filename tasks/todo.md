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

## Admin Auth Plan

- [x] Add a configurable admin bearer token to application config.
- [x] Implement bearer-token middleware for admin routes.
- [x] Keep public review routes unchanged for now.
- [x] Add focused middleware tests and run full verification.
- [x] Verify live behavior for protected admin routes and unprotected review routes.

## Admin Auth Review

- Added `AEGIS_ADMIN_BEARER_TOKEN` to configuration.
- Added bearer-token middleware in `internal/transport/http/auth.go`.
- Protected `/v1/admin/*` routes while leaving `/v1/reviews*` unchanged.
- Re-ran `gofmt` and `go test ./...`.
- Verified that admin requests without a token return 401, admin requests with a valid token succeed, and review creation remains available without a token.

## Timeline Plan

- [x] Add per-task timeline event models in the domain layer.
- [x] Record audit events across task creation, parsing, rules, specialist review, aggregation, human review, and report generation.
- [x] Persist timeline data through the existing task stores.
- [x] Expose a dedicated timeline retrieval endpoint.
- [x] Add focused timeline tests and run full verification.

## Timeline Review

- Added task event models and timeline storage to the review task aggregate.
- Recorded timeline events across the core workflow and human review completion path.
- Extended the memory store clone logic to preserve timeline data.
- Exposed `GET /v1/reviews/{taskID}/timeline`.
- Re-ran `gofmt` and `go test ./...`, and verified the live timeline endpoint returns the expected stage events.

## Versioning Plan

- [x] Add root task, parent task, and revision fields to review tasks and task summaries.
- [x] Add rerun support that creates a new task version from an existing review source.
- [x] Add version listing support based on shared root task lineage.
- [x] Expose rerun and versions endpoints on the review API.
- [x] Add focused tests and run full verification.

## Versioning Review

- Added `root_task_id`, `parent_task_id`, and `revision` to review tasks and summaries.
- Added `POST /v1/reviews/{taskID}/rerun` to create a new review version from an existing task.
- Added `GET /v1/reviews/{taskID}/versions` to list the version lineage for a task family.
- Added timeline support for rerun creation events.
- Re-ran `gofmt` and `go test ./...`, and verified live rerun plus version listing requests.

## Concurrency Guard Plan

- [x] Add a task version field for optimistic concurrency control.
- [x] Enforce stale-write protection in both memory and PostgreSQL task stores.
- [x] Surface task version conflicts as HTTP 409 responses.
- [x] Add focused stale-version tests and run full verification.

## Concurrency Guard Review

- Added `version` to review tasks and task summaries.
- Updated the memory task store to reject stale writes and increment versions on successful saves.
- Updated the PostgreSQL task store to persist and check task version during updates.
- Mapped task version conflicts to HTTP 409 for caller-friendly conflict handling.
- Re-ran `gofmt` and `go test ./...`, including the dedicated memory stale-version test.

## Reentry Guard Plan

- [x] Block rerun for tasks that are still pending or waiting for human review.
- [x] Block resume for tasks that are already completed or failed.
- [x] Surface these state conflicts as clear HTTP 409 responses.
- [x] Add focused service tests and run full verification.

## Reentry Guard Review

- Added `ErrRerunBlocked` and `ErrTaskAlreadyFinalized`.
- Updated the review service to reject rerun on active tasks and reject resume on finalized tasks.
- Mapped these cases to caller-friendly HTTP 409 responses.
- Re-ran `gofmt` and `go test ./...`, including focused service tests for the new guards.

## Idempotency Key Plan

- [x] Add idempotency key support to create and resume request models.
- [x] Add shared idempotency stores with memory and Redis backends.
- [x] Wire idempotency handling into create, rerun, and resume mutations.
- [x] Forward `Idempotency-Key` from HTTP requests to service mutations.
- [x] Add focused tests and run full verification.

## Idempotency Key Review

- Added `AEGIS_IDEMPOTENCY_TTL` configuration and shared idempotency store backends for memory and Redis.
- Added service-level idempotency handling for create, rerun, and resume flows.
- Forwarded the `Idempotency-Key` header through the HTTP layer for supported write operations.
- Added focused service tests for idempotent create and rerun behavior.
- Re-ran `gofmt` and `go test ./...`.

## Persistence Review

- Added `github.com/jackc/pgx/v5/pgxpool` and `github.com/redis/go-redis/v9`.
- Added a PostgreSQL task store in `internal/infrastructure/postgres` with JSONB payload persistence and optional schema bootstrap.
- Added a Redis checkpoint store in `internal/infrastructure/redis` with URL-based configuration and TTL control.
- Updated `internal/app` to choose PostgreSQL and Redis when configured, and otherwise fall back to the existing in-memory stores.
- Re-ran `gofmt`, `go test ./...`, and `go run ./cmd/aegis-api` successfully in memory fallback mode.

## Integration Docs Plan

- [x] Add integration and deployment docs under `docs/06-接入与部署/`.
- [x] Update the docs index with integration/deployment entries.
- [x] Add runnable HTTP example scripts under `examples/http/`.
- [x] Add a sample contract file for upload examples.
- [x] Verify docs links and example file layout.

## Integration Docs Review

- Added quick start, environment variable, and HTTP API overview docs under `docs/06-接入与部署/`.
- Updated `docs/README.md` to include the new integration/deployment section.
- Added runnable curl examples under `examples/http/` and marked shell scripts executable.
- Added `examples/http/sample.txt` for upload-based demo requests.
- Verified the docs link graph and confirmed there are no broken internal links.

## Deployment Baseline Plan

- [x] Add `Dockerfile`, `.dockerignore`, and `docker-compose.yml`.
- [x] Add a local deployment baseline doc under `docs/06-接入与部署/`.
- [x] Keep the compose setup aligned with the current env var contract.
- [x] Run static compose validation.

## Deployment Baseline Review

- Added a multi-stage `Dockerfile` for `cmd/aegis-api`.
- Added `.dockerignore` to reduce build context noise.
- Added `docker-compose.yml` with `aegis-api`, `postgres`, and `redis`.
- Added `03-本地部署基线.md` to document local deployment and compose usage.
- Verified the compose file with `docker compose config`.

## Developer Commands Plan

- [x] Add a `Makefile` with common local development and deployment targets.
- [x] Document the new command shortcuts in the integration docs.
- [x] Verify the `Makefile` parses and prints the expected help output.

## Developer Commands Review

- Added `Makefile` targets for run, test, fmt, build, docker-build, compose-up, compose-down, compose-logs, health, and example requests.
- Updated quick start and deployment docs to reference `make` shortcuts.
- Verified `make help` output locally.

## README Plan

- [x] Add a high-signal root README for first-time collaborators.
- [x] Link the README to the docs index, quick start, deployment docs, and example requests.
- [x] Verify the README exists and reflects the current service surface.

## README Review

- Added a repository landing page at `README.md`.
- Summarized the current service capabilities, startup paths, docs, and examples.
- Verified the README file exists and references the current documentation set.

## OpenAPI Plan

- [x] Add a static OpenAPI specification file for the current HTTP surface.
- [x] Serve the specification from the running service.
- [x] Link the spec location from the integration docs.
- [x] Re-run formatting, tests, and a live route check.

## OpenAPI Review

- Added `openapi/openapi.yaml` and an embedded copy under the HTTP transport package.
- Exposed `/openapi.yaml` and `/openapi/openapi.yaml`.
- Updated the HTTP integration docs to point to the OpenAPI entrypoints.
- Re-ran `gofmt`, `go test ./...`, and verified the live spec endpoint.

## Release Notes Plan

- [x] Add a root changelog file for the current milestone.
- [x] Summarize the implemented service capabilities in grouped release-note sections.
- [x] Link the changelog from the repository README.
- [x] Verify the changelog file exists and is readable.

## Release Notes Review

- Added `CHANGELOG.md` with a `0.1.0` milestone entry.
- Grouped the current delivery into Added, Changed, Reliability, and Documentation sections.
- Linked the changelog from the root `README.md`.
- Verified the changelog file exists and the README points to it.

## Release Page Notes Plan

- [x] Add a repository-local release notes artifact for `v0.1.1`.
- [x] Structure it so it can be pasted directly into a Gitea release page.
- [x] Add an index entry for release notes artifacts.
- [x] Verify the release notes files exist and are readable.

## Release Page Notes Review

- Added `releases/README.md` and `releases/v0.1.1.md`.
- Summarized `v0.1.1` in a concise release-note format with highlights, capabilities, deployment notes, and next-step guidance.
- Verified the release notes files exist and the `v0.1.1` note is readable.

## Patch Release Notes Plan

- [x] Align the newest tag with a repository-local release notes file.
- [x] Add a `0.1.2` changelog entry for the release-material update.
- [x] Update the release notes index with the latest patch version.

## Patch Release Notes Review

- Added `releases/v0.1.2.md`.
- Added a `0.1.2` entry to `CHANGELOG.md`.
- Updated `releases/README.md` to include the latest patch version.

## Release Notes Plan

- [x] Add a root changelog file for the current milestone.
- [x] Summarize the implemented service capabilities in grouped release-note sections.
- [x] Verify the changelog file exists and is readable.

## Release Notes Review

- Added `CHANGELOG.md` with a `0.1.0` milestone entry.
- Grouped the current delivery into Added, Changed, Reliability, and Documentation sections.
- Verified the changelog file exists and contains the expected release summary.

## Frontend Workspace Plan

- [x] Scaffold a standalone Vue 3 + Vite + Element Plus + Element Plus Icons + Tailwind frontend under `web/`.
- [x] Build a contract review workspace covering overview, recent tasks, human review queue, create task, and knowledge views.
- [x] Refine shared UI components and page states so loading, empty, and error experiences are clear and polished.
- [x] Run a production build and document how to start the frontend locally.

## Frontend Workspace Review

- Added a new `web/` frontend workspace powered by Vue 3, Vite, Element Plus, Element Plus Icons, and Tailwind CSS.
- Built a customer-facing contract review page with overview metrics, create-review flow, recent tasks, human-review queue, knowledge list, and a task detail drawer.
- Added a shared API layer, typed domain models, and reusable UI building blocks for status badges, tables, section panels, and metric cards.
- Refined the Element Plus usage from full import to on-demand component loading so the production bundle stays materially smaller.
- Added `make web-install`, `make web-dev`, and `make web-build`, and replaced the template README in `web/` with repository-specific usage guidance.
- Verified the frontend with `cd web && npm run build`.
- Re-ran `go test ./...` and confirmed the existing Go service still passes after the repo-level changes.

## Frontend Delivery Follow-up Plan

- [x] Add frontend API support for report download, version history, and creating a new review version from a finished task.
- [x] Extend the task detail drawer with a customer-facing delivery area that explains available downloads and next actions.
- [x] Surface version lineage in the drawer so users can move between revisions without leaving the workspace.
- [x] Rebuild the Vite 8 frontend and record the follow-up review notes.

## Frontend Delivery Follow-up Review

- Extended the frontend API layer with report download, version lineage lookup, and finished-task new-version actions.
- Updated the workspace state management so the detail drawer can load historical versions, start downloads, and switch to a newly created version in place.
- Added a customer-facing delivery section inside the task detail drawer with download actions, availability guidance, and a clickable version list.
- Kept the visible copy focused on outcomes and next steps instead of exposing transport or backend terminology.
- Verified the follow-up changes with `cd web && npm run build` on the Vite 8 frontend.

## Frontend Integration Review

- Started the local backend and Vite frontend in managed tmux sessions for live verification.
- Walked a real high-risk contract flow through submission, initial result download, and human review completion.
- Found and fixed a frontend data-source mismatch where the detail endpoint did not always include the report payload after human review, while the dedicated report endpoint remained available.
- Updated the detail drawer to load the dedicated report endpoint so summary, result status, and download actions remain accurate before and after human review.
- Verified new-version creation and version lineage against the live API, including a second revision linked to the original task.

## Frontend Query Layer Review

- Added `axios` and `@tanstack/vue-query` to the web workspace so requests and cache refresh behavior are managed by dedicated libraries instead of ad-hoc fetch state handling.
- Mounted `VueQueryPlugin` at the frontend entry and configured the shared query client with conservative defaults for the current workspace.
- Refactored the main workspace composable to move task lists, admin panels, task detail, version lineage, and report loading onto query keys plus targeted refetch paths.
- Kept create, resume, rerun, and report download actions compatible with the existing UI while switching their request plumbing to the new axios-based API layer.
- Rebuilt the Vite 8 frontend and ran a browser smoke check to confirm the workspace still loads with the new query layer.
