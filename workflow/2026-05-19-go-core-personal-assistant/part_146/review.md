# Part 146 Review

## Findings

- The new check answers whether Telegram's server-side command menu currently matches the application menu.
- It preserves the existing local `telegram check` as the no-network config preflight.
- Command menu mismatch tests cover missing and unexpected server-side commands.

## Residual Risk

- Telegram clients can cache command menus even when `getMyCommands` is correct; docs now call out reopening the chat or waiting for refresh.

## Verification

- `cd go-core && go test ./cmd/researchops-gateway ./internal/telegram ./internal/server ./internal/store`
- `make telegram-menu-check`
- `make workflow-doctor`
- `make secret-scan`
- `git diff --check && git diff --cached --check`
- `make acceptance-live CHECK_LLM=0 PYTHON=.venv/bin/python`
