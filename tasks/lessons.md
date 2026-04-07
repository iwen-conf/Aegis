# Lessons

## 2026-04-02

- When reorganizing this repository's documentation, prefer Chinese names with a two-digit prefix such as `00-业务与范围` instead of English folder names.

## 2026-04-04

- When starting this workspace in local dev, do not prefill `VITE_AEGIS_BASE_URL` with `http://127.0.0.1:8080` or `http://localhost:8080`; the app is designed to use the Vite proxy when the service address is blank, otherwise the browser will hit CORS on authenticated requests.
- When the user explicitly requires `Vue + Element Plus`, do not optimize the UI stack away into custom primitives; preserve Element Plus as the visible base component system and only customize around it.
- When the user says the UI has too many rounded corners, reduce radius from both sides at once: lower the Element Plus global radius tokens and tighten any page-level hard-coded `rounded-*` classes instead of only tweaking one or two cards.
- When the user asks for functionality only, do not silently expand scope into OpenAPI or YAML contract work unless they explicitly ask for API-spec updates.

## 2026-04-05

- When the user calls out missing backend foundations, stop spending cycles on frontend polish or documentation and first close the architecture gaps with tests, runnable workflow code, and persistence that follows the framework's native recovery path.
- When the repository claims multi-agent behavior, verify the live runtime path actually uses tool-capable agents or arbitration logic; do not mistake parallel prompt variants for real agent execution.
- Do not hardcode business-owned prompts in Go source when the product requires frequent policy tuning. Move them into runtime-managed settings with an admin editing surface before calling the system production-ready.
- Before calling the retrieval layer production-ready, check for context budgeting, selection limits, and ranking behavior. Simple snippet stuffing is not enough for large legal corpora.
- Treat external LLM availability as a reliability problem, not just a timeout knob. Production paths need retry, backoff, rate limiting, and a defined degradation mode.
- When a product document defines a hard upload boundary, implement it as a layered guardrail: transport headroom for legitimate requests, business-rule validation for the exact file limit, and customer-facing error copy that hides raw framework failures.
- When a delivery checklist doubles as audit evidence, update its `[ ]` and `[x]` state in the same change as the implementation. A stale checklist erodes trust even when the code is already correct.
- Before marking an architecture feature complete, trace it from the HTTP entrypoint through the workflow port and the default runtime configuration to the concrete implementation that actually executes in production.

## 2026-04-06

- When a configuration panel shows advanced fields only under specific selections, add explicit in-product guidance for how to reveal those fields; do not assume users will infer hidden conditions like “switch to vector retrieval first”.
- Do not place a dense multi-column data table into a narrow dashboard side rail. For overview surfaces, switch to a compact preview pattern or widen the content area instead of forcing a full table into insufficient width.
- When the user says a dashboard improvement is still not enough, stop iterating on spacing tweaks and revisit the information hierarchy. A primary workflow area should be promoted structurally, not just widened visually.
- When the user keeps asking to continue on a workbench UI, stop polishing isolated blocks and systematically reduce shell chrome, glow, and decorative gradients; mature workbench feeling comes from restraint across the whole frame, not one hero panel.
