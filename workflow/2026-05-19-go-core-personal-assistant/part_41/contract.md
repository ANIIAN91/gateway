# Part 41 Contract

## Name

Quick review status command.

## MAGI Position

- 审视: The user review packet explains what to run, but there is no quick command for current review state.
- 执行: Add a read-only `review-status` command that summarizes branch, commit, worktree, Go readiness, task/queue counts, and the acceptance command.
- 提升: Give the user a fast preflight before running full acceptance.

## Responsibilities

- Add `scripts/review-status.sh`.
- Add `make review-status`.
- Add doctor executable/mode coverage.
- Link the command from README, RUNBOOK, REVIEW_PACKET, and ACCEPTANCE.
- Keep output free of secret values.

## Boundaries

- Read-only status command only.
- No product behavior changes.
- No `update_goal` call before user acceptance.

## Acceptance Criteria

- `make review-status PYTHON=.venv/bin/python` runs.
- `make acceptance CHECK_LLM=0 PYTHON=.venv/bin/python` passes.
- Script is tracked as executable.
