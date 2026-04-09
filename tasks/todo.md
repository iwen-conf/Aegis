# Aegis Delivery

## Per-Agent Model Binding Plan

- [x] Extend runtime model settings from a shared external model to a default LLM profile plus per-expert connection profiles.
- [x] Update the specialist reviewer so each expert can resolve its own effective provider, base URL, access key, and model at runtime.
- [x] Expose per-expert profile binding in the admin settings API and settings page without breaking the default-profile flow.
- [x] Add focused backend and frontend regression coverage, then run verification.

## Per-Agent Model Binding Review

- Extended `LLMSettings` runtime storage, API payloads, and persisted config so the service now supports one default profile plus optional per-expert profiles for `法务 / 财务 / 商务`.
- Added environment-based boot defaults with per-expert `provider / base_url / api_key / model` variables, while keeping the original top-level variables as the default profile.
- Expanded provider presets beyond the generic OpenAI-compatible entry so settings can now explicitly choose `Anthropic / Gemini / xAI / OpenAI-compatible / 内置审查`, with vendor-specific default base URLs.
- Added native tool-calling adapters for `Anthropic Messages API` and `Gemini GenerateContent API`, plus provider-aware model-list retrieval.
- Unified model creation and model-list discovery behind the `internal/flow/react` provider factory, and added explicit `xAI` adapter-path regression coverage instead of treating it only as an unnamed compatibility variant.
- Updated the specialist reviewer to route each expert by its effective profile at runtime, so one expert can stay on the built-in reviewer while others use different external services.
- Added compatibility migration for the earlier `agent_models` format, so existing saved per-expert model overrides continue to load after the profile upgrade.
- Extended the settings page so operators can keep a default profile, turn independent profiles on or off per expert, manage separate access keys, and fetch model lists against the selected expert profile.
- Added regression coverage across `internal/domain/llm_test.go`, `internal/app/llm_settings_test.go`, `internal/infrastructure/model/openai/reviewer_test.go`, `internal/transport/http/llm_settings_test.go`, and `web/e2e/llm-settings.spec.ts`.
- Re-ran `go test ./...`, `cd web && npm run build`, and `cd web && AEGIS_AUTH_DISABLED=true npm run e2e -- llm-settings.spec.ts`.

## Cross-Review Review

- Added a deterministic cross-review layer inside `aggregateNode` so coupled multi-domain risks such as `付款 x 交付/验收` and `交付成果 x 权属归属` are escalated into explicit system risk items and pending review questions before final report generation.
- Kept the trigger boundary narrow: only actual specialist risk items participate in cross-review, avoiding false escalation from generic summary text.
- Extended the task detail drawer with a dedicated `待确认` section that shows pending review questions directly instead of hiding them in backend state only.
- Added focused coverage in `internal/workflow/review/engine_test.go` for coupled-risk aggregation, and re-ran `go test ./internal/workflow/review ./internal/service ./internal/transport/http` plus `go test ./...`.

## Arbitration Agent Review

- Added a dedicated `FindingArbiter` port and a reusable LLM-backed arbitration adapter under `internal/infrastructure/model/arbitration`, so aggregation can run a second-pass arbitration agent without overloading the specialist reviewer interface.
- Reused the live LLM settings pipeline for arbitration profile selection, preferring the default external profile and falling back to the first available external specialist profile when needed.
- Appended arbitration output as a `system` finding in task details, while also merging its risk items and pending questions into the aggregate result.
- Re-ran `go test ./internal/workflow/review ./internal/service ./internal/app ./internal/transport/http`, `go test ./...`, and `cd web && npm run build`.

## Arbitration Config Review

- Added dedicated arbitration model profile support across env vars, runtime LLM settings, and the settings page, so arbitration no longer needs to reuse the default or specialist model profile.
- Added dedicated arbitration prompt support across default prompt config, runtime prompt settings, and the settings page, so aggregation and specialist review can now evolve independently.
- Kept the fallback chain intact: if no arbitration profile is configured, the runtime still falls back to the default external profile, then the first available external specialist profile.
- Re-ran `go test ./...` and `cd web && npm run build`.

## Arbitration UX Review

- Added an explicit `kind` marker on findings so arbitration output can be rendered separately from ordinary specialist conclusions.
- Split the task detail drawer into `专家意见` and `仲裁意见`, making it clear which conclusions came from the first-pass specialists and which came from the second-pass arbitration layer.
- Re-ran `go test ./...` and `cd web && npm run build`.

## Arbitration Report Review

- Extended `ReviewReport` with arbitration-specific fields so JSON and Markdown reports can explicitly carry arbitration summary, pending review questions, and whether arbitration was applied.
- Updated the report builder to fold arbitration conclusions into the main report summary and recommended next step, while still exposing a dedicated `仲裁意见` section in Markdown export.
- Re-ran `go test ./internal/components/reporter ./internal/service ./internal/workflow/review ./internal/domain`, `go test ./...`, and `cd web && npm run build`.

## Arbitration Settings Review

- Added arbitration-specific model profile support to the settings page and runtime LLM settings contract, including dedicated profile persistence, target-specific model list lookup, and environment-variable boot defaults.
- Added arbitration-specific prompt support to the prompt settings page and runtime prompt settings contract, so expert prompts and arbitration prompts can now evolve independently.
- Added focused browser regression coverage for arbitration profile save plus arbitration prompt save in `web/e2e/llm-settings.spec.ts`.
- Re-ran `go test ./...`, `cd web && npm run build`, and `cd web && AEGIS_AUTH_DISABLED=true npm run e2e -- llm-settings.spec.ts`.

## Arbitration Summary Review

- Extended task summaries and admin automation counts with arbitration visibility so list and overview surfaces can show whether a task has already gone through second-pass arbitration.
- Added arbitration badges to shared task rows and dashboard queue cards, plus an arbitration count in the dashboard support rail.
- Re-ran `go test ./...` and `cd web && npm run build`.

## Arbitration Filter Review

- Added `arbitration_applied` filtering support to review list queries and task store backends, so contracts lists can be narrowed to arbitrated tasks only.
- Added a `仅看仲裁` toggle to `ContractsPage` and `QueuePage`, with contracts using backend filtering and queue using local narrowing over the shared queue state.
- Added focused regression coverage in `internal/infrastructure/memory/task_store_test.go`, `internal/infrastructure/postgres/task_store_db_test.go`, `web/e2e/contracts-filter.spec.ts`, and `web/e2e/queue-page.spec.ts`.
- Re-ran `go test ./internal/infrastructure/memory ./internal/infrastructure/postgres ./internal/service`, `go test ./...`, `cd web && AEGIS_AUTH_DISABLED=true npm run e2e -- contracts-filter.spec.ts queue-page.spec.ts`, and `cd web && npm run build`.

## Arbitration Summary Surface Review

- Lifted `arbitration_summary` into task rows and dashboard queue cards so arbitrated tasks are now recognizable from list-level surfaces without opening the detail drawer.
- Kept the presentation lightweight: a small `仲裁：...` summary line appears only when a task actually carries arbitration output.
- Re-ran `cd web && npm run build`.

## Arbitration Metrics Review

- Extended admin automation counts with arbitration-specific metrics, including arbitration hit rate and arbitration-to-human-escalation rate.
- Surfaced these metrics in the dashboard support rail so arbitration coverage and arbitration effectiveness can be read without opening task details.
- Re-ran `go test ./internal/service ./internal/domain`, `go test ./...`, and `cd web && npm run build`.

## Arbitration Workbench Review

- Added `仅看仲裁` filtering support to contracts and queue views, so arbitrated tasks can now be isolated directly from list-level surfaces.
- Lifted arbitration summaries into task rows and dashboard queue cards, so users can see not just that arbitration happened, but what it concluded.
- Re-ran `go test ./internal/infrastructure/memory ./internal/infrastructure/postgres ./internal/service`, `go test ./...`, `cd web && AEGIS_AUTH_DISABLED=true npm run e2e -- contracts-filter.spec.ts queue-page.spec.ts`, and `cd web && npm run build`.

## Arbitration Workbench Page Review

- Added a dedicated `仲裁工作台` page with summary metrics, top arbitration focus card, and an arbitrated-task list filtered by `arbitration_applied=true`.
- Added a focused browser regression in `web/e2e/arbitration-page.spec.ts` to verify arbitration-only list loading and status filtering on the new page.
- Re-ran `go test ./...`, `cd web && AEGIS_AUTH_DISABLED=true npm run e2e -- arbitration-page.spec.ts`, and `cd web && npm run build`.

## Arbitration Reason Group Review

- Added stable `arbitration_reasons` output to reports and task summaries, so the workbench no longer needs to infer grouping from free-form summaries alone.
- Upgraded the arbitration workbench from a flat task list to reason-grouped sections, making it easier to work through classes of conflicts such as `付款与交付冲突` or `成果归属冲突`.
- Re-ran `go test ./internal/components/reporter ./internal/service ./internal/domain`, `go test ./...`, `cd web && AEGIS_AUTH_DISABLED=true npm run e2e -- arbitration-page.spec.ts`, and `cd web && npm run build`.

## Arbitration Batch Handling Review

- Added reason-group action buttons in the arbitration workbench so operators can directly open the first task or the first pending task within a specific arbitration reason group.
- Extended the arbitration page browser regression to verify grouped filtering plus group-level task opening behavior.
- Re-ran `cd web && AEGIS_AUTH_DISABLED=true npm run e2e -- arbitration-page.spec.ts` and `cd web && npm run build`.

## Project Multi-Contract Context Plan

- [x] Add contract UUID and project context fields to review domain models, filters, and task summaries.
- [x] Build dynamic project context assembly in the review service so contracts can bind by `project_id + contract_type` and keep stable `contract_id` across reruns.
- [x] Expose project-aware review creation and project context query APIs, then wire the same inputs through the frontend submission form.
- [x] Inject sibling-contract project context into specialist review prompts for cross-contract analysis.
- [x] Add focused regression tests and re-run Go and frontend verification.

## Project Multi-Contract Context Review

- Added stable `contract_id` support to review tasks and summaries, plus optional `project_id` / `project_name` and a derived `project_context` snapshot for linked-contract views.
- Extended review creation, rerun, get-detail, list, and export flows so the service can build dynamic project context from existing task history and keep the same contract identity across reruns.
- Added `GET /v1/projects/:projectID`, plus `project_id` and `contract_id` filtering on `GET /v1/reviews`, so later multi-agent or operator flows can retrieve project-scoped contract context directly.
- Enriched OpenAI-compatible specialist prompts with sibling-contract summaries from the same project so cross-contract analysis has direct context during review.
- Updated the submit form and task detail drawer so users can create a new project context by name, continue an existing project by ID, and see the returned project/contract identifiers in the workspace.
- Re-ran `go test ./...` and `cd web && npm run build`.

## Project Context UI Follow-Up Review

- Extended the task detail drawer with a dedicated `同项目合同` section that shows other linked contracts from the same project context, including type, stage, status, risk counts, summary/excerpt, and the linked contract UUID.
- Added direct in-drawer switching so a reviewer can jump from one project contract to another without leaving the current detail workflow.
- Added `web/e2e/project-context-detail.spec.ts` to verify the real customer path: open a contract detail view, see the linked project contracts, and switch to another linked contract from that panel.
- Re-ran `cd web && npm run build` and `cd web && npm run e2e -- project-context-detail.spec.ts`.

## Project Context Filter Follow-Up Review

- Split the contracts-page query flow away from the shared homepage recent-task state so exact filtering does not distort the dashboard or queue views.
- Added exact `项目编号` and `合同编号` filters to the contracts page, together with a dedicated query/reset flow and a larger list request budget for the contracts workspace.
- Updated the contracts table to show the project name when available, so filtered results remain understandable after narrowing by exact identifiers.
- Added `web/e2e/contracts-filter.spec.ts` to verify that the contracts page sends `project_id` and `contract_id` to `/v1/reviews` and that clearing filters restores the full list.
- Re-ran `cd web && npm run build` and `cd web && npm run e2e -- contracts-filter.spec.ts`.

## Queue Page Sync Fix Plan

- [x] Convert `useAegisWorkspace()` into a shared singleton so sidebar and routed pages read the same workspace state.
- [x] Add a focused regression test covering repeated `useAegisWorkspace()` calls.
- [x] Re-run frontend verification for the queue page fix.

## Queue Page Sync Fix Review

- Converted `web/src/composables/useAegisWorkspace.ts` into a shared singleton so the sidebar, routed pages, and detail drawer reuse the same workspace state.
- Added stable queue-specific test hooks in the sidebar badge and queue header count to support focused regression coverage.
- Added `web/e2e/queue-page.spec.ts` with mocked workspace responses to verify that the queue page shows the same pending-contract state as the sidebar.
- Re-ran `cd web && npm run build` and `cd web && npm run e2e -- queue-page.spec.ts`.

## Task Table Alignment Fix Review

- Changed `web/src/components/TaskTable.vue` back to a fixed-layout Element Plus table so column widths stay stable between the header and content areas.
- Replaced the row-level `::before` accent in `web/src/style.css` with a first-cell inset highlight, preventing Chromium from treating the pseudo-element like an extra table cell.
- Added `web/e2e/task-table-layout.spec.ts` to verify that each header cell stays aligned with the first data row under mocked contract data.
- Re-ran `cd web && npm run e2e -- task-table-layout.spec.ts` and `cd web && npm run build`.

## Knowledge Management Plan

- [x] Add frontend API helpers and workspace actions for knowledge save, import, and delete.
- [x] Add a knowledge management panel for single-item maintenance and JSON import.
- [x] Clarify the Embedding configuration entry in the product UI.
- [x] Re-run focused frontend verification for the knowledge workflow.

## Knowledge Management Review

- Added frontend knowledge management API calls and shared workspace actions for single-item save, bulk JSON import, and delete.
- Upgraded the knowledge page with a maintenance panel for single-item editing, whole-library JSON import, and in-list edit/delete actions.
- Added explicit product guidance showing that Embedding configuration lives under `系统设置 > 检索设置`, and clarified the conditions under which the Embedding model selector appears.
- Added `web/e2e/knowledge-management.spec.ts` to verify knowledge save, delete, and import against mocked backend responses.
- Re-ran `cd web && npm run build`, `cd web && npm run e2e -- knowledge-management.spec.ts`, and `cd web && npm run e2e -- llm-settings.spec.ts`.

## Dashboard Queue Preview Review

- Reworked the dashboard `待处理队列` preview so it no longer embeds a full-width task table inside a narrow side column.
- Widened the queue side of the overview layout and replaced the preview with compact queue cards that fit the available space better while still preserving direct open and resume actions.
- Re-ran `cd web && npm run build`.

## Dashboard Queue Primary-Area Review

- Promoted the dashboard queue from a secondary preview into the page's main work area, with a dedicated primary contract spotlight, a guidance panel, and secondary queue cards below.
- Removed the previous split between `当前下一步` and the queue preview so the homepage now communicates one clear priority instead of fragmenting the main task across separate cards.
- Re-ran `cd web && npm run build`.

## Dashboard Focus Hero Review

- Reframed the top of the dashboard around a dedicated `当前工作焦点` hero, so the page now leads with the active queue state instead of treating it as one metric among several.
- Moved the remaining operational counts into secondary metric cards, making the homepage hierarchy “what should I do now” first and “what is the broader status” second.
- Re-ran `cd web && npm run build`.

## Dashboard Support-Layer Review

- Demoted `最近动态` from a full table into a lightweight recent-updates summary, so the dashboard keeps tables out of the homepage and preserves the focus on the current queue.
- The overview now reads in three levels: current focus, pending detail, then recent updates.
- Re-ran `cd web && npm run build`.

## Dashboard Metrics Demotion Review

- Replaced the secondary top-row metric cards with a lighter `运行概况` support rail so the homepage no longer presents the queue focus and broad metrics with equal visual weight.
- Kept the same business signals, but changed their presentation from large cards to low-emphasis support rows beside the main focus area.
- Re-ran `cd web && npm run build`.

## Dashboard Entry Review

- Replaced the generic `工作总览` heading with a task-oriented entry section that tells the user what to do next before they reach the focus area.
- Added lightweight state chips and clearer top-level actions so the first screen now behaves like a work entry point instead of a dashboard title bar.
- Re-ran `cd web && npm run build`.

## Topbar Demotion Review

- Reduced the global topbar from a page-level title treatment into a lighter context strip, so the main visual focus stays on the homepage content rather than the shell.
- Replaced the prominent product title with a compact `Aegis / 当前页面` context label while keeping connection status and refresh controls available.
- Re-ran `cd web && npm run build`.

## Workbench Tone-Down Review

- Removed the floating background orbs, reduced shell translucency, softened card shadows, and replaced high-energy gradients with flatter surfaces so the interface reads as a mature workbench instead of a demo page.
- Simplified the primary button treatment and toned down hover/elevation behavior across cards and shell chrome.
- Re-ran `cd web && npm run build`.

## Dashboard Copy Compression Review

- Shortened the dashboard's task-entry copy, support-rail descriptions, queue guidance, and recent-updates descriptions so the homepage reads like an operational workspace instead of a narrative explainer.
- Kept the same actions and status signals while reducing repeated explanatory text and section noise.
- Re-ran `cd web && npm run build`.

## Drawer Copy Compression Review

- Shortened the detail drawer's result copy, version hints, tab labels, empty states, alert wording, and human-review form placeholders so the detail view matches the rest of the workbench tone.
- Kept the same structure and actions while removing repeated “说明型” phrasing inside the drawer.
- Re-ran `cd web && npm run build`.

## Shared Component Quieting Review

- Reduced the default visual and copy weight of shared component patterns by tightening `SectionPanel` headers, shrinking section descriptions, and toning down global alert and empty-state presentation.
- This makes repeated UI chrome quieter without having to rewrite every page by hand.
- Re-ran `cd web && npm run build`.

## Status Vocabulary Review

- Standardized the short status and action vocabulary in shared format helpers and applied the new wording across badges, filters, queue states, drawer summaries, and common empty states.
- Removed the remaining older long-form status phrases so the frontend now uses one compact phrase system for the same states.
- Re-ran `rg` verification for the old phrases and `cd web && npm run build`.

## Action Label Review

- Unified the high-frequency action labels across the dashboard, tables, drawer, composer, knowledge page, and settings page around a shorter verb set such as `查看 / 处理 / 提交 / 保存 / 恢复 / 读取 / 检测 / 新建版本`.
- Reduced duplicate long-form button wording so similar operations now read more consistently across the product.
- Re-ran `cd web && npm run build`.

## Action Label Tightening Review

- Tightened the action system one step further by favoring a smaller set of verbs such as `打开 / 查看 / 处理 / 提交 / 保存 / 恢复 / 读取`, and reduced leftover long-form action text in the dashboard and drawer.
- Kept the same destinations and behaviors while making the action language more compact and repeatable.
- Re-ran `cd web && npm run build`.

## Data Label Review

- Unified the short labels used for summary data and section metadata across the dashboard, knowledge overview, and detail drawer, reducing variants like `结果状态 / 结果更新 / 历史版本 / 当前分类` into a tighter naming set.
- Kept the same information structure while making the labels shorter and more predictable across pages.
- Re-ran `cd web && npm run build`.

## Section Title Review

- Tightened the titles of recurring page panels and shared sections across the dashboard, queue, contracts, knowledge, settings, and detail drawer so similar levels now use shorter, more consistent names.
- Kept the page flow intact while making headings feel more like a compact workbench taxonomy than standalone marketing-style titles.
- Re-ran `cd web && npm run build`.

## Alert And Notification Review

- Shortened the alert, warning, and success language across composer validation, knowledge maintenance, settings notices, drawer alerts, and shared notification helpers.
- Unified the reminder tone around shorter action-first phrasing such as `先补全 / 已保存 / 已更新 / 无法… / 可查看…`, reducing explanatory alert copy across the workbench.
- Re-ran `cd web && npm run build`.

## Terminology Consolidation Review

- Continued consolidating the core noun system across router titles, dashboard labels, knowledge categories, drawer headings, and settings summaries so the product now relies on a smaller shared term set such as `首页 / 条款 / 案例 / 条目 / 队列 / 结果 / 版本 / 配置`.
- Also shortened several remaining shared status hints in the workspace composable so helper copy aligns with the same terminology system.
- Re-ran `cd web && npm run build`.

## Button Hierarchy Review

- Added a clearer shared action hierarchy in `style.css` for primary, secondary, warning, and link-style actions instead of relying on mixed page-level ad hoc styles.
- Applied the shared action classes to the dashboard and contracts entry actions so navigation and task actions now read as one consistent hierarchy.
- Re-ran `cd web && npm run build`.

## Density Reduction Review

- Reduced repeated secondary metadata in `TaskTable`, trimmed the knowledge-card tag stack, and simplified dashboard queue cards so dense list areas read faster without changing the underlying data or actions.
- Tightened padding and metadata spacing in the repeated card/list patterns to better match the quieter workbench direction.
- Re-ran `cd web && npm run build`.

## Layout Rhythm Review

- Added shared page rhythm classes for page wrappers, page headers, and narrow-page layouts, then applied them across the dashboard, submit, contracts, queue, knowledge, and settings pages.
- This replaced scattered `space-y`, `max-w`, and page-header spacing patterns with one consistent vertical rhythm across the workbench.
- Re-ran `cd web && npm run build`.

## Form Rhythm Review

- Added shared form rhythm helpers for form shells, two-column grids, form cards, notes, and action rows, then applied them to the submit flow, knowledge maintenance, and settings panels.
- This reduces per-page spacing drift and makes the dense configuration and input surfaces feel like one system instead of separate handcrafted forms.
- Re-ran `cd web && npm run build`.

## Typography Scale Review

- Added shared small-title and note-copy classes, then applied them to repeated card and drawer headings so local title sizes no longer drift page by page.
- This starts to consolidate the typographic scale for subsection titles, card titles, and supporting note copy across forms, cards, and the detail drawer.
- Re-ran `cd web && npm run build`.

## Typography Scale Extension Review

- Extended the shared title scale into the settings diagnostics, knowledge maintenance blocks, and detail drawer headers so fewer areas still rely on inline one-off title styles.
- This pushes the frontend further toward a single reusable type hierarchy instead of many near-duplicate local heading patterns.
- Re-ran `cd web && npm run build`.

## Production Hardening Plan

- [x] Externalize specialist prompts into runtime-managed settings and expose admin read/write APIs.
- [x] Add a visual prompt management panel in the web workspace so business teams can adjust expert instructions without redeploying the backend.
- [x] Replace the OpenAI-compatible reviewer's single-shot request path with retry, backoff, rate limiting, and fallback behavior.
- [x] Upgrade external-model specialists from static prompt calls to tool-capable ReAct agents with knowledge lookup and external reference lookup.
- [x] Add degraded-path handling so a single specialist failure does not fail the full review task by default.
- [x] Add focused tests for prompt settings, reviewer resilience, rule-based fallback, report/rules/domain behavior, and updated HTTP/admin surfaces.
- [x] Re-run formatting, Go tests, frontend type/build checks, and coverage measurement.

## Production Hardening Notes

- 2026-04-05 audit alignment: the original bullets in this section were a pre-hardening baseline snapshot and are now resolved. They must not be used to describe the current repository state.
- Current baseline:
- Specialist prompts now load from `config/prompts/default.json` and `runtime/prompt-settings.json`, with runtime save support for new review tasks.
- Admin APIs expose `GET /v1/admin/settings/prompts` and `PUT /v1/admin/settings/prompts`.
- The web workspace now exposes a prompt management panel for legal, finance, and business specialists.
- `internal/infrastructure/model/openai/reviewer.go` now runs a tool-capable ReAct specialist path with knowledge lookup, optional external reference lookup, retry/backoff, request limiting, and degraded fallback.
- Specialist failures now degrade into a marked finding instead of failing the full review task by default.

## Production Hardening Review

- Verified runtime prompt settings management in `internal/app/prompt_settings.go`, `internal/transport/http/handler.go`, and `web/src/App.vue`.
- Verified OpenAI-compatible reviewer hardening in `internal/app/reviewer.go` and `internal/infrastructure/model/openai/reviewer.go`.
- Verified focused regression coverage in `internal/app/prompt_settings_test.go`, `internal/transport/http/prompt_settings_test.go`, `internal/infrastructure/model/openai/reviewer_test.go`, and `web/e2e/llm-settings.spec.ts`.
- Re-ran verification on 2026-04-05: `gofmt -l` returned clean, `go test ./...` passed, `cd web && npm run build` passed, and `go test ./... -coverprofile=/tmp/aegis.cover` reported `70.4%` total statement coverage.
- Clarified delivery boundary: the default external-model specialist path already invokes `internal/flow/react` through `internal/infrastructure/model/openai/reviewer.go`; `internal/flow/host` remains an implementation-ready extension package and is not yet mounted on the default contract-review route.

## Third Audit Remediation Plan

- [x] Trace the live specialist execution path and correct the documented ReAct versus Host delivery boundary.
- [x] Add a 60-second execution window to the review workflow and persist a clear timeout failure state.
- [x] Expose automatic completion and human-escalation counters in `/v1/admin/overview`.
- [x] Add scope-aware checkpoint identifiers and scope validation in checkpoint metadata reads.
- [x] Require explicit `AEGIS_AUTH_DISABLED=true` before allowing no-auth demo mode at startup.
- [x] Enforce secure webhook URLs outside localhost testing.
- [x] Return a clear re-authentication message when the UI receives `401`.
- [x] Re-run targeted verification and append the third-round review notes.

## Third Audit Remediation Review

- Added a 60-second execution window in `internal/workflow/review/engine.go`; timeout now records a stable failure state, clears checkpoint references, and preserves an audit event.
- `/v1/admin/overview` now returns `automation_counts` with `auto_completed`, `escalated_to_human_review`, `measured_total`, and `auto_completion_rate`, so the current automatic filtering effect is directly measurable.
- Checkpoint metadata now carries `scope_id`; checkpoint IDs encode scope, and `CheckpointStore.Get(...)` rejects cross-scope reads before resume.
- Service startup now refuses implicit no-auth mode; local demo access requires explicit `AEGIS_AUTH_DISABLED=true`.
- Webhook delivery now rejects insecure remote `http://` destinations while still allowing loopback addresses for local testing.
- `401` responses now surface a direct re-authentication prompt instead of a generic failure message.
- Re-confirmed the live ReAct wiring: the default external-model specialist route uses `internal/flow/react` through `internal/infrastructure/model/openai/reviewer.go`; `internal/flow/host` is documented as an extension package that is not yet mounted on the default review route.
- Re-ran verification on 2026-04-05: `gofmt -w ...`, `go test ./internal/adk/... ./internal/app ./internal/infrastructure/... ./internal/service ./internal/transport/http ./internal/workflow/...`, `go test ./...`, and `cd web && npm run build` all passed.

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

## Model Settings Runtime Plan

- [x] Add a runtime-managed model settings controller with file persistence and hot-swappable reviewer updates.
- [x] Expose admin endpoints to read current model settings, fetch available models, and save settings.
- [x] Extend the web workspace settings panel to edit Base URL, API key, model backend, fetch model choices, and save changes.
- [x] Re-run formatting, backend tests, and frontend build verification.

## Model Settings Runtime Review

- Added a runtime-managed model settings controller that persists service-side model configuration and hot-swaps the active reviewer implementation.
- Exposed admin endpoints for reading current model settings, retrieving model options, and saving updated settings.
- Extended the workspace settings popover so it now separates local connection saving from service-side model saving.
- Added front-end API bindings and state management for current model settings, model list refresh, and save feedback.
- Added exit-path actions for restoring the current service-side settings, disabling the external model path, and clearing a saved external access key after switching back to the built-in reviewer.
- Added Playwright-based UI smoke coverage for the model settings flow, including external-model save, built-in-mode key clearing, and a UI-driven contract submission that verifies external model findings reach the review result.
- Removed the frontend's global `ElementPlus` installation and refined Vite manual chunk splitting so `element-plus`, router, and request code no longer collapse back into one oversized vendor bundle.
- Extended the existing Gitea CI workflow so it now installs Playwright Chromium and runs the frontend browser smoke tests before the production build step.
- Added a consolidated `make verify` path so local verification and CI now share the same backend-test, frontend-build, and browser-smoke sequence.
- Aligned the live delivery docs with the current repository state by replacing stale OpenAPI YAML references with `make verify`, HTTP guide links, and the new service-side model-settings endpoints.
- Cleaned the active release drafts and submission helper scripts so they no longer reference removed OpenAPI YAML files and instead point to the current verification and HTTP-guide entrypoints.
- Re-ran `go test ./...` and `npm run build` successfully after wiring the full settings flow.

## Hertz Migration Plan

- [x] Replace the current `net/http` API transport with Hertz while preserving existing paths and response payloads.
- [x] Migrate bearer-token middleware, request parsing, file upload handling, and response helpers to Hertz request contexts.
- [x] Rewrite HTTP transport tests to use Hertz unit-test helpers instead of `httptest`.
- [x] Re-run `go test ./...` and `npm run build` after the migration.

## Hertz Migration Review

- Replaced the API server bootstrap in `internal/app/app.go` with a Hertz server and graceful shutdown path.
- Reworked `internal/transport/http` to register Hertz route groups, Hertz middleware, and Hertz request-context based handlers while preserving the existing `/healthz`, `/v1/reviews*`, and `/v1/admin/*` surface.
- Switched HTTP transport tests to Hertz `ut.PerformRequest(...)` helpers and kept the existing response-shape assertions intact.
- Added `github.com/cloudwego/hertz v0.10.4` and its resolved dependencies through `go mod tidy`.
- Re-ran `go test ./...` and `npm run build` successfully after the migration.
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

## OpenAPI Plan (Archived)

- [x] Add a static OpenAPI specification file for the current HTTP surface.
- [x] Serve the specification from the running service.
- [x] Link the spec location from the integration docs.
- [x] Re-run formatting, tests, and a live route check.

## OpenAPI Review (Archived)

- Added `openapi/openapi.yaml` and an embedded copy under the HTTP transport package.
- Exposed `/openapi.yaml` and `/openapi/openapi.yaml`.
- Updated the HTTP integration docs to point to the OpenAPI entrypoints.
- Re-ran `gofmt`, `go test ./...`, and verified the live spec endpoint.
- Historical note:
  These OpenAPI YAML assets and routes were removed later in the branch. Current delivery and verification now rely on the HTTP guides under `docs/06-接入与部署/`, `make verify`, and the Playwright browser smoke tests instead.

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

## Frontend Bundle Review

- Added manual vendor chunk splitting in the Vite build so framework, request, query, and Element Plus code no longer ship in a single application chunk.
- Reduced the main application chunk from a single ~500KB+ build artifact to a smaller app chunk plus separated vendor chunks, with the largest JavaScript chunk dropping to about 390KB after minification.
- Verified the new build output with `cd web && npm run build`, and the previous Vite chunk-size warning no longer appears.

## Frontend Async Split Review

- Extracted the task detail drawer into its own async Vue component so low-frequency detail UI is no longer bundled into the initial application code path.
- Refined Element Plus chunking into smaller feature-oriented chunks for base controls, forms, tables, and detail-only UI.
- Reduced the main application chunk again to roughly 38KB, moved the drawer shell into its own ~16KB chunk, and brought the largest remaining Element Plus JavaScript chunk down to about 247KB after minification.
- Rebuilt the Vite frontend and restarted the managed local frontend session to serve the updated split output.

## Frontend Base Trim Review

- Replaced a batch of light Element Plus primitives with local UI pieces, including notices, empty states, status pills, action buttons, details disclosure, and in-page toast feedback.
- Replaced the review list table with a native responsive layout so the dedicated Element Plus table chunk is no longer emitted.
- Reduced the largest remaining Element Plus JavaScript chunk further to about 186KB after minification, while keeping the main application chunk near 39KB.
- Rebuilt the frontend and ran another browser smoke check against the restarted local dev server.

## Frontend Form Trim Review

- Replaced the remaining Element Plus form controls with local input, textarea, select, and file-dropzone components.
- Removed the dedicated Element Plus form chunk entirely from the production build and simplified the associated styling layer.
- Reduced the largest remaining Element Plus JavaScript chunk again to about 99KB after minification, with the main application chunk at about 42KB.
- Rebuilt the frontend, restarted the managed local frontend session, and ran another browser smoke check against the refreshed workspace.

## Frontend Dependency Exit Review

- Replaced the remaining Element Plus detail UI and icon usage with local drawer, tab, timeline, and SVG icon implementations.
- Removed `element-plus`, `@element-plus/icons-vue`, and `unplugin-vue-components` from the frontend dependency graph and deleted the generated component declaration file.
- Reduced the production build to app, drawer, Vue runtime, axios, and TanStack Query chunks only, with no remaining Element Plus bundle output.
- Rebuilt the frontend, restarted the managed local frontend session, and ran another browser smoke check against the final dependency-trimmed workspace.

## Frontend Query Trim Review

- Removed `@tanstack/vue-query` and rewrote the workspace data layer back to a lighter local composable while keeping the axios request layer in place.
- Simplified the frontend bootstrap by removing the Vue Query plugin and query client setup from the app entry.
- Reduced the production build to Vue runtime, axios, the main app chunk, and the async detail drawer chunk only.
- Rebuilt the frontend, restarted the managed local frontend session, and ran another browser smoke check against the query-trimmed workspace.

## Frontend Regression Review

- Restored initial workspace loading on page mount after the query-layer removal so the homepage no longer starts empty.
- Verified a real create-review flow still opens the detail drawer and renders the review result after submission.
- Updated status and knowledge category filters to refresh automatically on selection change, then verified both filter paths against the running frontend.
- Rebuilt the frontend and restarted the managed local frontend session after the regression fixes.

## Frontend Detail Access Review

- Switched task-list detail entry points from component event wiring to native hash links so the workspace can deep-link directly to a specific task drawer.
- Added hash-based drawer bootstrapping on page load and hash-change handling so `#task/<task_id>` opens the corresponding detail view automatically.
- Verified the direct hash path in the browser by opening a completed task URL and confirming the detail drawer renders on first load.
- Verified that closing the detail drawer clears the task hash from the URL, so the deep-link path now supports both entry and exit cleanly.

## Frontend Canonical Detail Link Review

- Upgraded task detail links from hash-only links to canonical `?task=<id>` URLs while keeping legacy hash parsing as a fallback.
- Updated drawer open and close behavior so the URL stays in sync with the currently viewed task and returns to a clean URL when the drawer closes.
- Verified the canonical detail URL in the browser by opening a completed task with `?task=<id>` and confirming the detail drawer loads on first paint, then verified that closing the drawer clears the query parameter.

## Frontend Live Status Plan

- [x] Carry the backend `runtime` envelope through the frontend type and API layer instead of dropping it.
- [x] Add lightweight live refresh for active contracts so the workspace keeps itself up to date while a contract is still moving.
- [x] Surface clear next-step guidance in the list and detail views, and correct the detail drawer to show revision-based version numbers.
- [x] Rebuild the frontend and confirm the updated workspace still passes a production build.

## Frontend Live Status Review

- Added typed task-level `runtime` support in the frontend API layer and used it to keep the selected contract state aligned with the backend runtime projection.
- Added lightweight live refresh for active contracts, including periodic workspace sync on visible tabs and focused runtime refresh for the open detail drawer.
- Added explicit next-step copy to both the task list and the detail drawer so users can see what to do next without inferring from raw status alone.
- Corrected the detail drawer version badge to prefer `revision` instead of exposing the optimistic concurrency `version` counter as a customer-visible version number.
- Verified the result with `cd web && npm run build`.

## Access And CI Hardening Plan

- [x] Introduce a unified Bearer Token config for protected review and admin routes, while keeping the existing admin token env name as a compatibility fallback.
- [x] Extend HTTP middleware and route wiring so review routes are protected when a token is configured, and add focused transport tests.
- [x] Update the frontend request layer, example scripts, and customer-facing copy so a configured token is sent consistently without breaking local demo defaults.
- [x] Add a minimal Gitea-compatible CI workflow for Go tests, frontend build, and Docker build verification.
- [x] Re-run the relevant automated and live verification paths, then capture the review summary and rollback notes.

## Access And CI Hardening Review

- Added unified Bearer Token handling through `AEGIS_BEARER_TOKEN`, with `AEGIS_ADMIN_BEARER_TOKEN` retained as a compatibility fallback.
- Protected both `/v1/reviews*` and `/v1/admin/*` when a token is configured, and added focused transport tests for missing and valid review authorization.
- Updated the frontend request client to automatically send the configured token across protected flows while preserving no-token local demo behavior.
- Added shared HTTP example auth handling plus documentation updates so scripts continue to work in both protected and demo modes.
- Added `.gitea/workflows/ci.yml` for Go tests, frontend build, and Docker image build verification.
- Verified the result with `go test ./...`, `cd web && npm run build`, a protected live run on `:18080`, and an unprotected demo-mode run on `:18081`.

## Error Copy Hardening Plan

- [x] Inventory every HTTP path that still returns `err.Error()` and group them by stable customer-facing outcome.
- [x] Introduce a centralized HTTP error-mapping path that preserves domain semantics without leaking internal wording.
- [x] Add focused transport tests to lock the new copy down for create-review and knowledge-management failures.
- [x] Re-run backend tests and record the remaining residual risks.

## Error Copy Hardening Review

- Added a centralized trusted-message whitelist plus fallback mapping in the HTTP layer, so known input and parsing prompts are preserved while unexpected internal errors are downgraded to stable customer-facing copy.
- Replaced the remaining `writeError(..., err.Error())` paths for review creation, knowledge operations, and the generic review-domain fallback branch.
- Tightened a few parser-facing messages to remove raw protocol wording such as direct `JSON / multipart` exposure from customer-visible errors.
- Added focused transport tests covering both preserved validation prompts and masked internal failures.
- Verified the result with `go test ./...`.

## Element Plus Restoration Review

- Restored `element-plus` and `@element-plus/icons-vue` to the frontend dependency graph and mounted Element Plus in the app entry.
- Switched the shared UI base layer back onto Element Plus for buttons, inputs, selects, textarea, alerts, empty states, upload, status tags, and notifications.
- Kept the current page composition and business logic intact while correcting the underlying UI stack to match the required `Vue + Element Plus` direction.
- Rebuilt the frontend and restarted the managed local frontend session on `127.0.0.1:5173`.

## Element Plus UI Convergence Review

- Converted the core visible UI surface onto Element Plus presentation components, including cards, radio-button mode switching, table, tags, drawer, tabs, timeline, upload, and icon rendering.
- Kept the existing Aegis workspace information architecture and customer-facing copy, but moved the main data-display and interaction shell back to Element Plus.
- Verified the result with `cd web && npm run build` and a managed frontend restart.

## Element Plus UI Main-Surface Review

- Replaced the homepage top summary area, connection panel, next-step notice area, knowledge cards, and work tips with direct Element Plus components such as `ElCard`, `ElDescriptions`, `ElCollapse`, `ElAlert`, and `ElTag`.
- Preserved the existing task and knowledge data flow while making the visible shell more clearly align with a full Element Plus interface instead of a custom presentation layer.
- Rebuilt the frontend and restarted the managed local frontend session on `127.0.0.1:5173`.

## Element Plus UI Direct-Usage Review

- Replaced the remaining major wrapper usage in `App.vue`, `ReviewComposer.vue`, `TaskTable.vue`, and `TaskDetailDrawer.vue` with direct Element Plus component calls for form fields, buttons, alerts, tables, descriptions, drawer content, and action areas.
- Kept helper abstractions only where they already resolve directly to Element Plus primitives or icon bindings, while moving the main visible page implementation onto direct `Element Plus` usage.
- Rebuilt the frontend and restarted the managed local frontend session on `127.0.0.1:5173`.

## Radius Tightening Review

- Lowered the Element Plus global radius tokens and reduced the remaining page-level hard-coded rounded classes across cards, panels, alerts, version items, upload areas, and helper surfaces.
- Kept the current layout and spacing system intact while moving the interface away from the previous extra-rounded look.
- Rebuilt the frontend and restarted the managed local frontend session on `127.0.0.1:5173`.

## Contract Sample Test Plan

- [x] Create a customer-ready contract test document with intentionally embedded legal, finance, business, and ambiguity risks that the current Aegis rules should detect.
- [x] Render and inspect the generated `.docx` so the deliverable is readable and suitable for direct upload testing.
- [x] Run the local Aegis service, upload the contract document through the review API, and export the generated report.
- [x] Compare expected risks with actual findings, then write a concise analysis of detections, gaps, and improvement suggestions.
- [x] Re-run the minimum verification path and record the final artifact locations for handoff.

## Contract Sample Test Review

- Created `output/doc/aegis-contract-risk-sample.docx` as a realistic software development contract sample with eight intentionally embedded risk points.
- Rendered the document through LibreOffice and inspected the generated PNG pages under `tmp/docs/aegis-contract-risk-sample/` to confirm readable layout.
- Started Aegis locally on `:18082` to avoid the existing process already bound to `:8080`, then uploaded the DOCX through `POST /v1/reviews`.
- Verified the task entered `awaiting_human_review` with `resume_action=submit_human_review` and exported both JSON and Markdown reports.
- Saved final deliverables to `output/doc/aegis-contract-risk-sample-review-report.json`, `output/doc/aegis-contract-risk-sample-review-report.md`, and `output/doc/aegis-contract-risk-sample-analysis.md`.
- Confirmed the sample triggered all eight expected findings and documented the main product gaps: coarse evidence attachment, brittle lexical matching, internal status values in exports, and missing clause-level positioning.

## Backend Foundations Recovery Plan

- [x] Refactor `internal/workflow/review/engine.go` to use native Eino checkpoint persistence and graph resume instead of manual status patching.
- [x] Extend checkpoint storage so it preserves both business checkpoint metadata and raw graph checkpoint bytes.
- [x] Add focused unit tests for engine completion, interrupt persistence, and resume continuation.
- [x] Replace `internal/flow/react` and `internal/flow/host` placeholders with runnable Eino-backed implementations.
- [x] Re-run `gofmt` and `go test ./...`, then record the verification result.

## Backend Foundations Recovery Review

- Reworked `internal/workflow/review/engine.go` so human review now interrupts inside the Eino graph, persists native checkpoint bytes through `compose.WithCheckPointStore`, and resumes by targeting stored interrupt IDs instead of manually forcing `task.Status = completed`.
- Extended checkpoint storage contracts and memory / Redis implementations to keep both business metadata and raw graph checkpoint state under the same checkpoint ID.
- Added direct engine coverage in `internal/workflow/review/engine_test.go` for standard completion, human-review interruption with persisted graph bytes, and resume continuation through the graph to the final report.
- Replaced `internal/flow/react` and `internal/flow/host` placeholder packages with runnable Eino-backed implementations, including an OpenAI-compatible tool-calling model adapter path and protocol-level tests that exercise real ReAct and host multi-agent flows through `httptest` servers.
- Updated the resume helper and affected service tests to align with the new native checkpoint contract, then verified the result with `gofmt -w ...` and `go test ./...`.

## Upload Size Guardrail Plan

- [x] Confirm the current upload path, Hertz request-body defaults, and the documented 15 MB product boundary.
- [x] Add a transport-level request-body cap with enough multipart headroom for a valid 15 MB file.
- [x] Enforce the 15 MB single-file rule in the review creation path with a customer-facing error message.
- [x] Add focused HTTP tests for multipart upload success and over-limit rejection.
- [x] Surface the 15 MB limit in the submission UI and re-run targeted verification.

## Upload Size Guardrail Review

- Added a layered upload boundary: Hertz bootstrap now raises the request-body cap above the framework default, while the review creation path still enforces the exact 15 MB single-file rule.
- Hardened multipart parsing so oversized files are rejected with a stable customer-facing message before the service attempts to process them, and the service layer now re-checks the same limit for non-HTTP callers.
- Added focused regression coverage for oversized file rejection in both the service and HTTP layers, plus a multipart success case that proves a normal file still creates a review task.
- Updated the submission UI and API-facing docs to state the 15 MB boundary clearly, then verified the change with `go test ./internal/service ./internal/transport/http ./internal/app` and `cd web && npm run build`.

## Arbitration Feedback Writeback Plan

- [x] Extend the human review decision model so arbitrated tasks can write back whether the arbitration was correct, insufficient, or wrong.
- [x] Surface the same feedback in report data, task summaries, and admin arbitration metrics.
- [x] Update the task detail form so reviewers can submit arbitration feedback during manual review.
- [x] Add focused backend and frontend regression coverage, then re-run the relevant verification commands.

## Arbitration Feedback Writeback Review

- Added stable arbitration feedback values (`correct`, `insufficient`, `wrong`) to the human review decision flow, and required that feedback whenever a waiting task has already gone through arbitration.
- Propagated the same feedback into structured reports, task summaries, task tables, the arbitration workbench, and admin automation metrics so operators can see whether arbitration was validated, incomplete, or wrong.
- Updated the human review drawer to collect arbitration feedback explicitly for arbitrated tasks, preserved the result in the latest decision banner, and added a focused Playwright path that verifies the new field is actually posted.
- Updated the human review example script and HTTP docs to reflect the new request field, then verified the result with `go test ./...`, `cd web && npm run build`, and `cd web && AEGIS_AUTH_DISABLED=true npm run e2e -- queue-page.spec.ts arbitration-page.spec.ts human-review-feedback.spec.ts`.

## Arbitration Feedback Filter Plan

- [x] Extend the review list filter chain so backend and HTTP APIs can filter by arbitration feedback outcome.
- [x] Add an arbitration feedback filter control to the arbitration workbench and wire it through workspace state.
- [x] Add focused regression coverage for backend filtering and the workbench interaction, then re-run the relevant verification commands.

## Arbitration Feedback Filter Review

- Extended the review list filter path with `arbitration_feedback`, covering the domain filter object, HTTP query parsing, in-memory store matching, and Postgres payload filtering.
- Kept the new filter focused on the arbitration workbench so operators can immediately isolate tasks judged `判断有误` or `信息不足`, while preserving the existing status filter and summary grouping behavior.
- Added regression coverage for store-level filtering and updated the arbitration page E2E so it proves the browser sends `arbitration_feedback` through `/v1/reviews`.
- Updated the HTTP interface documentation for the new list query parameter, then verified the result with `go test ./...`, `cd web && npm run build`, and `cd web && AEGIS_AUTH_DISABLED=true npm run e2e -- arbitration-page.spec.ts`.

## Arbitration Priority Queue Plan

- [x] Rework arbitration workbench ordering so `判断有误` and `信息不足` items are promoted ahead of already confirmed items.
- [x] Update the spotlight and group actions to open the highest-priority arbitration item instead of relying on raw API order.
- [x] Add focused browser verification for the new priority ordering and rerun the affected checks.

## Arbitration Priority Queue Review

- Reworked the arbitration workbench ordering so items are ranked by arbitration feedback first (`判断有误` → `信息不足` → 未反馈 → `基本准确`), then by task status and recency.
- Updated the spotlight banner and per-group primary action to follow the same priority order, so the page opens the item that most needs correction instead of whichever task happened to arrive first from the API.
- Added a stronger browser regression that deliberately scrambles API return order and still expects the wrong arbitration case to surface first and be opened by the priority action.
- Verified the result with `cd web && npm run build` and `cd web && AEGIS_AUTH_DISABLED=true npm run e2e -- arbitration-page.spec.ts`.

## Shared Review Priority Plan

- [x] Extract the arbitration attention ranking into a shared frontend helper instead of duplicating ordering rules per page.
- [x] Apply the same priority order to the homepage focus card and the queue page so wrong or insufficient arbitration outcomes surface first there as well.
- [x] Add focused browser checks for homepage and queue priority behavior, then rerun the affected frontend verification.

## Shared Review Priority Review

- Added a shared frontend priority helper so dashboard, queue, and arbitration surfaces all rank tasks by the same attention order instead of maintaining separate ad hoc rules.
- Updated the homepage focus area and the queue page to surface `优先纠偏` and `优先补充` cases ahead of ordinary pending work, even when the API returns a different order.
- Added focused browser coverage that scrambles queue order and still expects the wrong arbitration case to appear first on both the homepage and queue page.
- Verified the result with `cd web && npm run build` and `cd web && AEGIS_AUTH_DISABLED=true npm run e2e -- queue-page.spec.ts dashboard-priority.spec.ts`.

## README Polish Plan

- [x] Re-check the current root README, Make targets, HTTP examples, and docs entry points before rewriting.
- [x] Reorganize the root README around a clearer first-screen overview, startup path, workflow summary, and guided navigation.
- [x] Keep every capability claim aligned with the current repo and documented product boundary.
- [x] Review the updated README content and confirm referenced commands and paths still exist.

## README Polish Review

- Rewrote the root README into a higher-signal landing page with clearer hierarchy, a concise product summary, a faster startup path, and grouped doc navigation.
- Added a more polished presentation with top-level badges, a guided quick-start section for both API-only and full workspace use, and a simple workflow summary for first-time readers.
- Consolidated the most useful Make targets, key API endpoints, example scripts, and repository structure into one place so collaborators can orient themselves without opening multiple files first.
- Kept advanced deployment and provider details in a collapsed section so the README remains readable while still surfacing the important configuration boundaries.
