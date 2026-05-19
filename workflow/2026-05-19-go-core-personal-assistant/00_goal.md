# Goal

## Final Objective

Evolve ResearchOps Gateway Agent into a personal always-on assistant inspired by OpenClaw's local-first gateway idea, while fitting this repository's stack:

- Go owns the stable always-on gateway core.
- Python remains the automation executor, AI tool, and script-task runtime.
- SQLite is the shared durable store.
- CLI and Telegram Bot are first-class entry points.
- Add an OpenAI-compatible LLM integration.
- Keep Python FastAPI as the executor/tool backend surface.
- Add a React + TypeScript + Vite frontend using Tailwind CSS and shadcn/ui-style components.

## MAGI Cycle

Each large round follows:

1. 审视: inspect current state, expose missing pieces, ask implementation questions.
2. 执行: implement the next low-coupling vertical slice.
3. 提升: document direction, update state, and make the next slice clearer.

## Deliverables

- A Git repository initialized with a baseline commit and a feature branch for this work.
- Workflow records for this project evolution.
- A Go gateway core with API, scheduler, state machine, queue, audit log, SQLite access, CLI, Telegram Bot entry point, and OpenAI-compatible LLM client.
- Python FastAPI retained and documented as executor/AI-tool/script runtime.
- A React + TypeScript + Vite frontend with Tailwind/shadcn-style UI.
- Tests and docs that prove the implemented behavior.
- A final audit mapping every explicit user requirement to concrete evidence.

## Acceptance Criteria

- Existing Python tests still pass.
- Go core compiles and its tests pass.
- Go API can report health/readiness/status and list/create tasks through SQLite.
- Go queue and audit paths are exercised by tests or CLI/API checks.
- State transitions are centralized in Go and covered by tests.
- LLM client is OpenAI-compatible and can be configured without requiring a live key for tests.
- Telegram Bot can be started from Go when token/chat configuration exists, and remains inert otherwise.
- Frontend builds successfully and points to the Go gateway API.
- Documentation describes the hybrid architecture and operating commands.
- Feature work is committed on a non-main branch.

## Constraints

- Do not break existing Python CLI/API behavior while adding Go.
- Keep modules low-coupling: Go core must not import Python code; integration is via HTTP/CLI/process boundaries.
- Keep files under 600 lines unless documented in the file-size audit.
- Do not commit runtime data, virtualenvs, caches, node modules, logs, or local secrets.

## Non-Goals For This Slice

- Full OpenClaw parity.
- Multi-platform channel support beyond Telegram and CLI.
- Production-grade sandboxing.
- Real live LLM calls in automated tests.
- Replacing all Python internals in one step.
