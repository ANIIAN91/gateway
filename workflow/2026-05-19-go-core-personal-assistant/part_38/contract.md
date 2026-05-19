# Part 38 Contract

## Name

Unified acceptance make target.

## MAGI Position

- 审视: Verification was split between `make verify` and `make smoke`.
- 执行: Add a single `make acceptance` target that runs both.
- 提升: Give the user a compact command for review-time validation.

## Responsibilities

- Add `acceptance` to Makefile.
- Keep `CHECK_LLM` configurable for live LLM smoke.
- Document the command in README, runbook, and acceptance checklist.
- Run the target.

## Boundaries

- Makefile and docs only.
- No new runtime behavior.

## Acceptance Criteria

- `make acceptance CHECK_LLM=0 PYTHON=.venv/bin/python` passes.
- Documentation lists the target.
