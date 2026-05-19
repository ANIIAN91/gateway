# Part 24 Contract

## Name

Doctor generated-artifact hygiene.

## MAGI Position

- 审视: Manual hygiene scan shows generated artifacts are ignored and not tracked, but doctor does not enforce that.
- 执行: Add a doctor check that fails if common generated/runtime artifacts are tracked.
- 提升: Keep future commits clean as builds and live runs continue.

## Responsibilities

- Add tracked generated-artifact check to `scripts/doctor.sh`.
- Verify default doctor.
- Update workflow.

## Boundaries

- No service behavior changes.
- No destructive cleanup.
- No changes to ignored local files.

## Acceptance Criteria

- `make doctor PYTHON=.venv/bin/python` passes.
- Feature branch receives a new commit.
