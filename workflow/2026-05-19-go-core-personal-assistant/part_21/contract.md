# Part 21 Contract

## Name

Exact smoke endpoint assertions.

## MAGI Position

- 审视: Smoke JSON checks are structured, but frontend and LLM checks still rely on text matching.
- 执行: Assert frontend HTTP status exactly and assert LLM JSON message exactly.
- 提升: Make live smoke less likely to pass on incidental output.

## Responsibilities

- Replace frontend header grep with exact HTTP status code check.
- Replace LLM text grep with JSON `message == API_OK`.
- Verify `make smoke CHECK_LLM=1`.
- Update workflow records.

## Boundaries

- No service behavior changes.
- No secrets.
- No new dependencies.

## Acceptance Criteria

- `make smoke CHECK_LLM=1 PYTHON=.venv/bin/python` passes.
- Feature branch receives a new commit.
