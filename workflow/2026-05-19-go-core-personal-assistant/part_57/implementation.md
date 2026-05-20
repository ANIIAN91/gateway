# Part 57 Implementation

- `frontend/src/components/dashboard/TelegramPanel.tsx` now generates:
  - `export RESEARCHOPS_TELEGRAM_TOKEN=...`
  - optional `export RESEARCHOPS_TELEGRAM_CHAT_ID=...`
  - `make telegram-check`
  - `make telegram-bot`
- `scripts/telegram-check.sh` and `scripts/telegram-bot.sh` now preserve explicitly exported Telegram token/chat variables when loading `.env`.
- `scripts/smoke.sh` now requires `make telegram-check` and `make telegram-bot` markers in the served Telegram panel source.
- Setup and review docs describe the command alignment and environment precedence.

## Verification

```bash
bash -n scripts/telegram-check.sh scripts/telegram-bot.sh scripts/smoke.sh
ENV_FILE=<empty Telegram env> RESEARCHOPS_TELEGRAM_TOKEN='123456:dummy' RESEARCHOPS_TELEGRAM_CHAT_ID='42' make telegram-check
cd frontend && npm run build
make acceptance-live CHECK_LLM=0 PYTHON=.venv/bin/python
```
