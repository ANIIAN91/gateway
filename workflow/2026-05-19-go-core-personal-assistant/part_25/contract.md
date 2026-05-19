# Part 25 Contract

## Name

Unified verify target.

## MAGI Position

- 审视: `doctor`, `test-all`, and `smoke` exist, but there is no single no-service verification command.
- 执行: Add `make verify` that runs doctor and the full test/build suite.
- 提升: Separate offline verification from live-stack smoke in a clear way.

## Responsibilities

- Add `make verify`.
- Update README/RUNBOOK/acceptance.
- Verify `make verify PYTHON=.venv/bin/python`.
- Update workflow.

## Boundaries

- No service behavior changes.
- `verify` should not require running local services.
- `smoke` remains the live-stack check.

## Acceptance Criteria

- `make verify PYTHON=.venv/bin/python` passes.
- Feature branch receives a new commit.
