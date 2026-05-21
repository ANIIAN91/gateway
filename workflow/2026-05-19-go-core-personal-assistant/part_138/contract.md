# Part 138 Contract

## Goal

Align HTTP memory context filtering with existing Memory search and CLI context filtering.

## Scope

- Make `GET /memory/context` accept optional `kind`.
- Preserve existing scope filtering and default LLM recall behavior.
- Add a server regression test for kind-filtered context output.
- Update API and workflow documentation.

## Non-Goals

- Do not add LLM `memory_kind` selection.
- Do not change memory schema or search ranking.
- Do not change CLI memory behavior.

## Acceptance

- `cd go-core && go test ./internal/server` passes.
- API docs mention `kind` for memory context.
- Workflow doctor passes after documentation updates.
