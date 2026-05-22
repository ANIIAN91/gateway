# Part 159 Task

## MAGI Cycle

1. 审视：Telegram polling errors are written to `logs/telegram-bot.log`, but the normal status commands do not point users to the log or show the latest relevant error.
2. 执行：add `telegram_bot_log_file` and `telegram_bot_recent_error` to local and review status output.
3. 提升：make no-reply diagnosis possible from the same验收 commands users already run.

## Work Items

- Add a small recent-log-error helper to the two status scripts.
- Keep output redacted and bounded.
- Update docs and final acceptance evidence.
- Verify normal and synthetic-error paths.
