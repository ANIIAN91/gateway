# Part 63 Implementation

- `go-core/internal/telegram/status.go` now sets `ready=true` only when a token exists and `bot_token_format` is `looks_valid`.
- `go-core/internal/telegram/status_test.go` now expects unrecognized token formats to be not ready.
- `scripts/review-status.sh` prints `telegram_next_step` for missing, unrecognized, or unknown local Telegram preflight states.
- `docs/TELEGRAM_SETUP.md`, `docs/RUNBOOK.md`, `docs/REVIEW_PACKET.md`, and `docs/ACCEPTANCE.md` document the strict local preflight behavior.

## Verification

```bash
cd go-core && go test ./internal/telegram
ENV_FILE=/tmp/researchops-missing-env RESEARCHOPS_TELEGRAM_TOKEN='not-a-telegram-token' make telegram-check
make review-status PYTHON=.venv/bin/python
```
