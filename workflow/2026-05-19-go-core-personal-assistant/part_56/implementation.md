# Part 56 Implementation

- Added `scripts/telegram-check.sh` to load `.env` and run the redacted Go Telegram preflight.
- Added `scripts/telegram-bot.sh` to load `.env`, normalize `RESEARCHOPS_DB_PATH`, and start the Go Telegram long-polling process in the foreground.
- Added `make telegram-check` and `make telegram-bot`.
- Updated `make acceptance` so it runs `telegram-check` between offline verification and live smoke.
- Updated doctor script executable checks for the new operational scripts.
- Updated README, Telegram setup docs, runbook, acceptance checklist, and review packet.

## Verification

```bash
bash -n scripts/telegram-check.sh scripts/telegram-bot.sh scripts/doctor.sh
ENV_FILE=/tmp/researchops-missing-env make telegram-check
ENV_FILE=/tmp/researchops-missing-env RESEARCHOPS_TELEGRAM_TOKEN='123456:dummy' RESEARCHOPS_TELEGRAM_CHAT_ID='42' make telegram-check
make acceptance-live CHECK_LLM=0 PYTHON=.venv/bin/python
```
