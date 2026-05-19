# Part 06 Implementation

## Implemented

- Added `go-core/internal/store/jobs.go`.
- Moved `Job`, job CRUD, pending-claim, running, finish, and `scanJob` into `jobs.go`.
- Preserved method names and package boundary.
- Updated file-size audit.

## Verification

```bash
cd go-core && go test ./...
.venv/bin/python -m pytest -q
```

Observed results:

- Go tests passed.
- Python tests passed: 15 passed.

## File Size Result

- `go-core/internal/store/store.go`: 402 lines.
- `go-core/internal/store/jobs.go`: 119 lines.
