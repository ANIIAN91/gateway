# Part 45 Contract

## Goal

Convert workflow integrity from a manual review habit into an automated gate.

## Scope

- Add a workflow doctor script that checks required global files, final files, Part continuity, Part handoff files, and line limits.
- Wire the workflow doctor into `make doctor` and expose a direct Makefile target.
- Refresh workflow state so it reflects the latest Part instead of stale commit-preparation text.
- Update acceptance-facing docs to mention that workflow integrity is now covered by the doctor gate.

## Non-Goals

- Do not change product behavior in Go, Python, or the frontend.
- Do not mark the active goal complete without explicit user acceptance.
- Do not add external dependencies for the workflow check.

## Acceptance Criteria

- `./scripts/workflow-doctor.sh` passes.
- `make doctor PYTHON=.venv/bin/python` passes after staging executable metadata.
- `make acceptance CHECK_LLM=0 PYTHON=.venv/bin/python` passes.
- The worktree remains on `feature/go-core-personal-assistant`.
