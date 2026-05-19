# Part 01 Contract

## Name

Hybrid architecture and Go core.

## Position

First implementation slice for the active objective. It creates the stable gateway foundation that later Python executor and frontend work can integrate with.

## Responsibilities

- Create a Go module for the always-on gateway core.
- Implement SQLite-backed readiness, tasks, state transitions, queue/jobs, audit logs, scheduler scan, CLI commands, HTTP API, Telegram Bot entry point, and OpenAI-compatible LLM client.
- Keep the existing Python schema compatible.
- Add Go tests for state, storage/API, queue/audit, LLM client with mocked HTTP.
- Update docs with Go core usage.

## Required Inputs

- `00_goal.md`
- `01_global_plan.md`
- `02_global_research.md`
- `03_outline.md`
- Existing Python source and SQLite schema.

## Required Outputs

- Go source under a dedicated module.
- Passing Go tests.
- Documentation updates.
- `implementation.md`, `review.md`, and `summary.md`.

## Boundaries

- Do not remove or rewrite existing Python behavior.
- Do not require live Telegram or LLM credentials for tests.
- Do not add frontend code in this Part except API contract notes.

## Acceptance Criteria

- `go test ./...` passes in the Go module.
- Existing Python tests still pass.
- Go API and CLI can operate against temporary SQLite in tests.
- Files remain under 600 lines.
