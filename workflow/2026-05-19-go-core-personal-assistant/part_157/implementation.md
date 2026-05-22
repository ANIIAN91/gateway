# Part 157 Implementation

## Changes

- `scripts/review-status.sh` now defines `TELEGRAM_BOT_PID_FILE` and prints `telegram_bot_pid` / `telegram_bot_managed`.
- `docs/ACCEPTANCE.md`, `docs/REVIEW_PACKET.md`, and `final_output.md` now state that review-status covers Telegram bot process ownership.
- `final/acceptance_audit.md` has a Part 157 acceptance row for this evidence path.

## Safety

- Only pid ownership is printed.
- No Telegram token, chat ID, or provider secret values are read or emitted by the new code path.
