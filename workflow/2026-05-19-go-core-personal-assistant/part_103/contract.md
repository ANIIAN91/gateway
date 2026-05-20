# Part 103 Contract

## Objective

Make the Part 101 memory recall behavior controllable and visible in the Web LLM chat, preserving the backend default while giving the operator per-request control.

## Scope

- Add a frontend `include_memory` toggle for LLM chat requests.
- Preserve default memory recall behavior.
- Display recalled memory entries returned by `/llm/chat`.
- Add render-check coverage proving the toggle and recalled-memory surface render.
- Update workflow and final audit records for the new Part.

## Non-Goals

- Do not change backend LLM recall defaults.
- Do not add memory editing, deletion, vector search, or provider calls.
- Do not move LLM settings or memory settings to another page.

## Acceptance

- Frontend build passes.
- Frontend render-check proves `Use Memory` and recalled memory markers render.
- Full handoff passes after commit.
