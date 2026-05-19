# Part 11 Implementation

## Implemented

- Added `server.StatusPayload` and option structs.
- Added `App.Status` as the single status payload builder.
- Updated HTTP `/status` to call `App.Status` with config included.
- Updated CLI and Telegram `/status` path to call `App.Status` with health included.
- Added tests for payload options and HTTP field preservation.

## Verification

```bash
cd go-core && go test ./...
.venv/bin/python -m pytest -q
cd frontend && npm run build
cd go-core && go run ./cmd/researchops-gateway --db /tmp/researchops-shared-status.sqlite status
```

Observed result: all tests/builds passed, and CLI status returned health plus task/queue status fields from the shared builder.

## File Size Result

- `go-core/internal/server/status.go`: 74 lines.
- `go-core/internal/server/server.go`: 335 lines.
- `go-core/cmd/researchops-gateway/main.go`: 280 lines.
- `go-core/internal/server/server_test.go`: 326 lines.
