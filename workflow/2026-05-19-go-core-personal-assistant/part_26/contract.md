# Part 26 Contract

## Name

Smoke array type assertion.

## MAGI Position

- 审视: Smoke capabilities check verifies length, but would also accept a non-empty JSON object.
- 执行: Make the array length helper require an actual JSON array.
- 提升: Avoid accepting malformed capabilities response shape.

## Responsibilities

- Tighten `json_array_length` in smoke script.
- Verify live smoke.
- Update workflow.

## Boundaries

- No service behavior changes.
- No new dependencies.

## Acceptance Criteria

- `make smoke CHECK_LLM=1 PYTHON=.venv/bin/python` passes.
- Feature branch receives a new commit.
