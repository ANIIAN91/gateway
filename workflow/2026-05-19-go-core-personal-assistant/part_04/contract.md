# Part 04 Contract

## Name

Go-to-Python executor dispatch bridge.

## MAGI Position

- 审视: Go queue and Python executor both exist, but no dispatch bridge connects them.
- 执行: Add a narrow bridge that sends pending Go jobs to Python FastAPI executor and records results.
- 提升: Make queue ownership clearer and prepare for future sandboxed execution.

## Responsibilities

- Add Go configuration for the Python executor backend URL.
- Add a Go executor client for `POST /executor/run`.
- Add store methods to claim and update jobs.
- Add queue dispatch service logic.
- Expose dispatch through Go API and CLI.
- Add frontend dispatch control.
- Add tests using mocked Python executor HTTP.
- Update docs and workflow state.

## Boundaries

- Do not move Python executor internals into Go.
- Do not require a live Python server in tests.
- Do not change the existing SQLite schema in an incompatible way.
- Do not execute arbitrary shell commands.

## Acceptance Criteria

- Go tests cover successful and failed dispatch.
- Python tests still pass.
- Frontend build still passes.
- API/CLI docs mention queue dispatch.
- Feature branch receives a new commit.
