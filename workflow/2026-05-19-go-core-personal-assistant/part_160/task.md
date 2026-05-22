# Part 160 Task

## MAGI Cycle

1. 审视：Part 159 duplicated pid ownership and recent Telegram log parsing in both status scripts.
2. 执行：extract those helpers into `scripts/status-helpers.sh` and source them from both callers.
3. 提升：future service diagnostics can be extended in one place without output drift.

## Work Items

- Add shared helper script.
- Preserve status output field names.
- Add doctor coverage for the helper file.
- Run focused status checks and full handoff.
