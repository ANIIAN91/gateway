# Part 106 Contract

## Objective

Simplify the memory LLM server tests after Part 105 while preserving the same regression coverage and safety assertions.

## Scope

- Extract repeated fake LLM/App server setup from memory chat tests into one helper.
- Keep injection and opt-out assertions unchanged.
- Update file-size audit and workflow records.

## Non-Goals

- Do not change production code, API behavior, or test coverage intent.
- Do not broaden frontend or memory features in this Part.

## Acceptance

- `go test ./internal/server` passes.
- Workflow doctor passes.
- Full handoff passes after commit.
