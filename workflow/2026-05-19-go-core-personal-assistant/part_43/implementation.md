# Part 43 Implementation

## Layer 1

Expose Telegram bot configuration safely in the user-facing console.

## Layer 2

- Go status payload.
- Frontend Telegram panel.
- Documentation and review tooling.

## Layer 3

- Added `telegram` object to `server.StatusPayload`.
- Added booleans for bot token and chat id configuration.
- Added test coverage that secret values are not exposed.
- Added `frontend/src/components/dashboard/TelegramPanel.tsx`.
- Added the `Telegram` nav tab.
- Updated `scripts/review-status.sh` to print Telegram config booleans.
- Updated docs and acceptance checklist.

## Security Decision

The frontend shows configuration status but does not accept or store the Telegram bot token. Token values remain in the shell environment or ignored `.env` file.

## Verification

```bash
cd go-core && go test ./internal/server
cd frontend && npm run build
make go-stop && make go-start
curl -fsS --max-time 5 http://127.0.0.1:18789/status
make review-status PYTHON=.venv/bin/python
make acceptance CHECK_LLM=0 PYTHON=.venv/bin/python
```

Result: passed.
