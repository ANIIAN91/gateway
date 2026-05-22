# Part 160 Review

## Review Notes

- The extraction reduced `local-stack-status.sh` from 130 to 89 lines and `review-status.sh` from 394 to 354 lines.
- `status-helpers.sh` is sourced, not executed directly, so doctor checks its presence rather than executable bit.
- The Telegram diagnostic fields remain visible in both status commands.

## Verification

- `bash -n scripts/status-helpers.sh scripts/local-stack-status.sh scripts/review-status.sh scripts/doctor.sh` passed.
- `make local-status PYTHON=.venv/bin/python` still reports `telegram_bot_pid_file`, `telegram_bot_pid`, `telegram_bot_managed`, `telegram_bot_log_file`, and `telegram_bot_recent_error`.
- `make review-status PYTHON=.venv/bin/python` still reports `telegram_bot_pid`, `telegram_bot_managed`, `telegram_bot_log_file`, and `telegram_bot_recent_error`.
- Synthetic `LOG_DIR=$(mktemp -d)` conflict-log check still reports `telegram_bot_recent_error: telegram getUpdates failed: Conflict...`.
- `make doctor PYTHON=.venv/bin/python`, `make workflow-doctor`, `make secret-scan`, and `git diff --check` passed.
