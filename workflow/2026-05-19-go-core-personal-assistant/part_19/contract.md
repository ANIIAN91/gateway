# Part 19 Contract

## Name

Repeatable smoke command.

## MAGI Position

- 审视: Live smoke checks passed, but they are still manual commands in workflow records.
- 执行: Add a reusable smoke script and Make target for local acceptance.
- 提升: Make future acceptance checks repeatable and less error-prone.

## Responsibilities

- Add `scripts/smoke.sh`.
- Add `make smoke`.
- Keep LLM smoke optional.
- Update README/RUNBOOK/workflow.
- Verify smoke command.

## Boundaries

- No secrets in script.
- No schema changes.
- No dependency changes.

## Acceptance Criteria

- `make smoke CHECK_LLM=1` passes against the current local stack.
- Feature branch receives a new commit.
