# Part 48 Contract

## Goal

Make local stack endpoint overrides internally consistent across Makefile targets.

## Scope

- Derive default Go, Python executor, and frontend URLs from host/port variables.
- Pass `RESEARCHOPS_GO_ADDR` alongside `GO_URL` when starting Go services.
- Let foreground service targets use the same host/port variables as the local stack.
- Document endpoint override behavior.

## Non-Goals

- Do not change default ports or URLs.
- Do not add external configuration dependencies.
- Do not mark the active goal complete without explicit user acceptance.

## Acceptance Criteria

- `make local-status PYTHON_EXECUTOR_PORT=... FRONTEND_PORT=... GO_PORT=...` reports URLs using those ports.
- An isolated local stack can start, smoke, and stop when only ports are overridden.
- `make acceptance-live CHECK_LLM=0 PYTHON=.venv/bin/python` still passes on default URLs.
