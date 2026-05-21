# Part 132 Contract

## Objective

Split Agent route handling from Agent Registry descriptor construction before `agents.go` grows past reviewable size.

## Scope

- Move Agent Registry assembly and descriptor helper functions into `agents_registry.go`.
- Keep HTTP route handlers, scan/import, and profile lifecycle handlers in `agents.go`.
- Preserve all API behavior and tests.
- Update file-size audit and workflow/final records.

## Non-Goals

- No Agent API changes.
- No frontend changes.
- No scanner or store behavior changes.
- No custom Agent execution changes.

## Acceptance

- Go server tests pass.
- No-secret acceptance passes.
- `make handoff-check CHECK_LLM=0 PYTHON=.venv/bin/python` passes after commit.
- Workflow/final records mention Part 132.
