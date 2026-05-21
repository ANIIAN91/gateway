# Part 125 Contract

## Objective

Add an audited local "forget memory" lifecycle so stale or incorrect memories can be removed before they pollute future Agent-scoped recall.

## Scope

- Add store support for deleting a memory by ID with a `forget_memory` audit log.
- Add `DELETE /memory/{memory_id}` guarded by the same local-origin policy as memory writes.
- Add frontend API/hook wiring for forgetting memory.
- Add two-step Forget controls in the Memory page.
- Add backend and frontend render/source coverage.

## Non-Goals

- No schema migration or soft-delete field.
- No bulk memory deletion.
- No remote Agent execution.
- No credential handling changes.

## Acceptance

- Go store/server tests pass.
- Frontend build/render/source smoke pass.
- Full no-secret acceptance passes.
- `make handoff-check CHECK_LLM=0 PYTHON=.venv/bin/python` passes after commit.
- Workflow/final records mention Part 125.
