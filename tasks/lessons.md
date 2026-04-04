# Lessons

## 2026-04-02

- When reorganizing this repository's documentation, prefer Chinese names with a two-digit prefix such as `00-业务与范围` instead of English folder names.

## 2026-04-04

- When starting this workspace in local dev, do not prefill `VITE_AEGIS_BASE_URL` with `http://127.0.0.1:8080` or `http://localhost:8080`; the app is designed to use the Vite proxy when the service address is blank, otherwise the browser will hit CORS on authenticated requests.
- When the user explicitly requires `Vue + Element Plus`, do not optimize the UI stack away into custom primitives; preserve Element Plus as the visible base component system and only customize around it.
- When the user says the UI has too many rounded corners, reduce radius from both sides at once: lower the Element Plus global radius tokens and tighten any page-level hard-coded `rounded-*` classes instead of only tweaking one or two cards.
- When the user asks for functionality only, do not silently expand scope into OpenAPI or YAML contract work unless they explicitly ask for API-spec updates.
