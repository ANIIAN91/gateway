# Part 01 Contract: Runtime Readiness Update

## Position

This is the only implementation Part for the current project update.

## Responsibilities

- Add a storage-owned SQLite readiness check.
- Add a shared readiness report builder for API and CLI use.
- Add `GET /ready` while preserving `GET /health`.
- Add CLI `health`.
- Add `.env.example`.
- Update README/API/acceptance docs.
- Add focused tests.

## Required Inputs

- `00_goal.md`
- `01_global_plan.md`
- `02_global_research.md`
- `03_outline.md`
- Current project source and tests

## Required Outputs

- Code and docs changes.
- Passing test evidence.
- `task.md`, `local_research.md`, `implementation.md`, `review.md`, and `summary.md`.

## Allowed Dependencies

- Existing standard library modules.
- Existing project modules.
- Existing FastAPI/Pydantic stack.

## Disallowed Dependencies

- New runtime services.
- A broad config migration.
- Changes to task state machine semantics.

## Acceptance Criteria

- `/health` remains a lightweight liveness response.
- `/ready` returns readiness details and fails with HTTP 503 when storage is unhealthy.
- `python -m researchops_gateway health` prints JSON and exits nonzero if readiness fails.
- `.env.example` matches currently supported env vars.
- Tests pass.

## Handoff Requirements

Summarize changed files, verification commands, and any remaining risk.

