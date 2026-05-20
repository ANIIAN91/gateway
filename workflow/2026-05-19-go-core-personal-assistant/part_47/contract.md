# Part 47 Contract

## Goal

Make review status useful before services are running and align review handoff docs with the current self-starting acceptance path.

## Scope

- Prevent `scripts/review-status.sh` from failing when Go core is unreachable.
- Keep service readiness visible for Go core, Python executor, and frontend.
- Keep the recommended acceptance command aligned with `make acceptance-live`.
- Update workflow records and final evidence.

## Non-Goals

- Do not start services from `review-status`; it should report state only.
- Do not remove the lower-level `make acceptance` target.
- Do not mark the active goal complete without explicit user acceptance.

## Acceptance Criteria

- `make review-status PYTHON=.venv/bin/python` passes when services are running.
- `scripts/review-status.sh` exits successfully and reports false/unknown fields when service URLs are intentionally unreachable.
- `make acceptance-live CHECK_LLM=0 PYTHON=.venv/bin/python` passes.
