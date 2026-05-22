# Part 157 Task

## MAGI Cycle

1. 审视：Part 156 proved Telegram bot management through `local-status`, but the final handoff path relies on `review-status`, which still omitted Telegram bot pid ownership.
2. 执行：extend `review-status` with `telegram_bot_pid` and `telegram_bot_managed`.
3. 提升：make final acceptance evidence more self-contained so the user can verify all-service restart from one review command.

## Work Items

- Add `TELEGRAM_BOT_PID_FILE` to `scripts/review-status.sh`.
- Print Telegram bot pid/managed state with the existing process-status helper.
- Update docs and final acceptance evidence.
- Run focused review-status verification plus normal workflow/secret checks.
