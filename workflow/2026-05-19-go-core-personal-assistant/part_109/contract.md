# Part 109 Contract

## Objective

Promote the frontend source smoke helper from an implementation detail to a first-class verification command with executable-bit protection.

## Scope

- Add a `make frontend-source-smoke` target.
- Ensure `scripts/frontend-source-smoke.py` is tracked as executable and checked by doctor.
- Update workflow and final audit records.

## Non-Goals

- Do not change frontend source smoke semantics.
- Do not change application code or runtime behavior.
- Do not replace `make smoke`; keep it as the integrated live smoke gate.

## Acceptance

- `make frontend-source-smoke PYTHON=.venv/bin/python` passes.
- `make doctor PYTHON=.venv/bin/python` passes and checks the helper executable bit.
- `make smoke CHECK_LLM=0 PYTHON=.venv/bin/python` passes.
- Full handoff passes after commit.
