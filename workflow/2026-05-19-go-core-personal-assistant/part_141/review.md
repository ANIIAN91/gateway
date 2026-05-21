# Part 141 Review

## Findings

- No credential exposure found. Bot token stays only in the request URL and is not logged by new code.
- Menu registration failures now return startup errors, making invalid command payloads visible in logs.
- `/tools` uses a 3 second context timeout so Telegram replies do not block indefinitely on an unavailable executor.

## Residual Risk

- Telegram clients may cache command menus. After restart, users may need to reopen the chat or wait for Telegram client refresh even when `setMyCommands` succeeds.

## Verification

- `cd go-core && go test ./cmd/researchops-gateway ./internal/telegram ./internal/server`
- `make workflow-doctor`
- `make secret-scan`
- `make acceptance-live CHECK_LLM=0 PYTHON=.venv/bin/python`
