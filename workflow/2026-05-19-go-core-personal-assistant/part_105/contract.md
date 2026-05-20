# Part 105 Contract

## Objective

Harden memory recall and filtering behavior after the Web memory controls were added, keeping the API contract stable and improving regression coverage.

## Scope

- Normalize memory `kind` filters the same way memory creation normalizes `kind`.
- Add a store test proving mixed-case kind filters still match saved memories.
- Add a server test proving `include_memory:false` suppresses memory injection and returns no recalled memories.
- Update workflow and final audit records for the new Part.

## Non-Goals

- Do not change memory schema, API response shapes, or LLM provider behavior.
- Do not add new frontend controls in this Part.
- Do not add vector search or embedding dependencies.

## Acceptance

- Targeted Go tests for `internal/store` and `internal/server` pass.
- Workflow doctor passes after Part 105 records are added.
- Full handoff passes after commit.
