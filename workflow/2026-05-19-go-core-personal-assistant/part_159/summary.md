# Part 159 Summary

## Result

Telegram no-reply diagnostics are visible from both local and review status commands.

## Handoff

Run:

```bash
make local-status PYTHON=.venv/bin/python
make review-status PYTHON=.venv/bin/python
```

Look for `telegram_bot_log_file` and `telegram_bot_recent_error`.
