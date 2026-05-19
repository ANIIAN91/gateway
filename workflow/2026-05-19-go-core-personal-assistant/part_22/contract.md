# Part 22 Contract

## Name

Local doctor command.

## MAGI Position

- 审视: Verification now has tests and smoke, but there is no quick no-side-effect environment check.
- 执行: Add a local doctor script and Make target for tool, file, script, branch, and tracked-secret sanity checks.
- 提升: Give acceptance a fast preflight before running services or side-effecting smoke.

## Responsibilities

- Add `scripts/doctor.sh`.
- Add `make doctor`.
- Check required tools and repository structure.
- Check smoke script is executable.
- Check tracked files do not contain obvious API keys.
- Update docs/workflow.

## Boundaries

- No service behavior changes.
- No secrets.
- Doctor should not require running services.

## Acceptance Criteria

- `make doctor` passes.
- Feature branch receives a new commit.
