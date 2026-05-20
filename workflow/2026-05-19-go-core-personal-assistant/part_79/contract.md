# Part 79 Contract: Agent Config Save Ownership

## Objective

Fix the settings ownership issue raised in user review: Telegram settings were duplicated across pages, and LLM/Telegram runtime values could not be saved from the web UI.

## Scope

- Add Go local config endpoints for LLM Runtime Agent and Telegram Interface Agent.
- Persist settings to the ignored `.env` when `RESEARCHOPS_ENV_FILE` is configured.
- Update runtime Go config after save.
- Add frontend save controls under `/#agents` for LLM base URL, API key, model, Telegram Bot Token, and Chat ID.
- Remove duplicate Telegram settings from Overview and Telegram Bot pages.
- Update Agent Registry config routes, smoke/render checks, docs, and workflow state.

## Non-Goals

- Do not return API keys or Bot tokens in read responses.
- Do not add remote/authenticated settings service.
- Do not move S3/Bitwarden settings out of Agents.
- Do not start Telegram polling from the web UI.

## Acceptance Evidence

- Go tests cover LLM/Telegram save endpoints, `.env` persistence, runtime update, redaction, and local-origin restriction.
- Frontend build/render checks prove settings live under `/#agents` and Telegram Settings is absent from Overview/Telegram pages.
- Smoke validates Agent config routes and frontend save markers.
