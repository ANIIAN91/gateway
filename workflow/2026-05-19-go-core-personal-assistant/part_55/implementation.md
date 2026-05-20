# Part 55 Implementation

- Added `go-core/internal/telegram/status.go` with `CheckConfig`.
- Added tests for missing, recognizable, and unrecognized token formats.
- Added CLI handling for `researchops-gateway telegram check` before app/database initialization.
- Updated Telegram setup docs and frontend generated command so users run the check before long polling.
- Extended smoke to require the Telegram settings panel to include the `telegram check` marker.

## Verification

```bash
cd go-core && go test ./...
cd go-core && go run ./cmd/researchops-gateway telegram check
cd go-core && RESEARCHOPS_TELEGRAM_TOKEN='123456:dummy' RESEARCHOPS_TELEGRAM_CHAT_ID='42' go run ./cmd/researchops-gateway telegram check
cd frontend && npm run build
make smoke CHECK_LLM=0 PYTHON=.venv/bin/python
```
