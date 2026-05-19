# Part 23 Contract

## Name

Configurable doctor branch check.

## MAGI Position

- 审视: `scripts/doctor.sh` hard-codes the current feature branch, which is useful now but brittle after branch renames or review branches.
- 执行: Make the expected branch configurable while preserving the current default.
- 提升: Keep the doctor command useful beyond this exact branch name.

## Responsibilities

- Add `EXPECTED_BRANCH` to Makefile.
- Read `EXPECTED_BRANCH` in doctor script.
- Update docs/workflow.
- Verify default doctor behavior.

## Boundaries

- No service behavior changes.
- No secret changes.

## Acceptance Criteria

- `make doctor PYTHON=.venv/bin/python` passes.
- Feature branch receives a new commit.
