# Part 123 Contract

## Objective

Let LLM Chat use Agent-scoped memory so the Memory Core can support multi-Agent workflows without mixing unrelated recalled context.

## Scope

- Add optional `memory_scope` support to `POST /llm/chat`.
- Preserve existing behavior when `memory_scope` is omitted: recall from all memory scopes.
- Add a backend regression test proving scoped recall includes only the requested Agent scope.
- Extract shared frontend Agent memory scope controls.
- Reuse the control in Memory page and LLM Chat.
- Add render/source smoke coverage for LLM memory scope controls.

## Non-Goals

- No memory schema changes.
- No vector/embedding backend.
- No custom Agent execution framework.
- No credential handling changes.

## Acceptance

- Go tests pass.
- `cd frontend && npm run build` passes.
- `cd frontend && npm run render-check` passes and sees LLM memory scope controls.
- `make frontend-source-smoke` passes.
- Full no-secret acceptance passes.
- Workflow/final records mention Part 123.
