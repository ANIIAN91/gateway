# Part 108 Contract

## Objective

Split the frontend source-marker portion of the live smoke test out of `scripts/smoke.sh` so the smoke gate remains reviewable as checks accumulate.

## Scope

- Move frontend source marker checks and API base verification into `scripts/frontend-source-smoke.py`.
- Keep `scripts/smoke.sh` behavior equivalent by invoking the new helper.
- Add doctor coverage for the helper path.
- Update workflow and final audit records.

## Non-Goals

- Do not change smoke semantics or acceptance expectations.
- Do not replace render-check or browser runtime checks.
- Do not change frontend application code.

## Acceptance

- `scripts/frontend-source-smoke.py FRONTEND_URL GO_URL` passes against the local frontend.
- `make smoke CHECK_LLM=0 PYTHON=.venv/bin/python` passes.
- Full handoff passes after commit.
