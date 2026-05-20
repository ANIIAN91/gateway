# Part 52 Contract

## Goal

Ensure the frontend development server uses the same Go API URL as the local acceptance stack.

## Scope

- Inject `VITE_GATEWAY_API_URL` from `GO_URL` when starting the frontend through local stack scripts and `make frontend-dev`.
- Extend smoke to verify the served Vite frontend API module contains the expected Go URL.
- Verify custom port local stack startup, frontend API marker, smoke, and stop.
- Update workflow and acceptance documentation.

## Non-Goals

- Do not add browser automation.
- Do not change frontend API behavior outside configuration.
- Do not mark the active goal complete before explicit user acceptance.

## Acceptance Criteria

- Default `make smoke CHECK_LLM=0 PYTHON=.venv/bin/python` passes.
- Custom-port local stack exposes the custom `GO_URL` in `/src/api.ts`.
- Custom-port local stack passes smoke and stops cleanly.
- Full `make acceptance-live CHECK_LLM=0 PYTHON=.venv/bin/python` passes.
