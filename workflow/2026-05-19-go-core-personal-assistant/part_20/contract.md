# Part 20 Contract

## Name

Structured smoke assertions.

## MAGI Position

- 审视: `scripts/smoke.sh` uses text matching for JSON keys, which is a weak acceptance signal.
- 执行: Replace key grep checks with Python-backed JSON path assertions and exact value checks.
- 提升: Make smoke verification prove the expected response shape more directly.

## Responsibilities

- Add JSON path helper functions to smoke script.
- Assert readiness `ok=true`.
- Assert status queue status and worker fields by JSON path.
- Assert executor capabilities is non-empty.
- Preserve conservative drain behavior.
- Verify `make smoke CHECK_LLM=1`.

## Boundaries

- No service behavior changes.
- No new dependencies beyond the configured Python.
- No secrets.

## Acceptance Criteria

- `make smoke CHECK_LLM=1 PYTHON=.venv/bin/python` passes.
- Feature branch receives a new commit.
