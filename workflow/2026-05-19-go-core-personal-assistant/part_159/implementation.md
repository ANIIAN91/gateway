# Part 159 Implementation

## Changes

- `scripts/local-stack-status.sh` now prints `telegram_bot_log_file` and `telegram_bot_recent_error`.
- `scripts/review-status.sh` prints the same fields in the normal handoff path.
- Docs and final acceptance audit now mention the no-reply diagnostics.

## Safety

- Output is capped at 300 characters.
- The code only searches for operational failure markers and does not print token or chat ID configuration values.
