# Part 07 Implementation

## Implemented

- Added `Queue.Drain` for bounded batch dispatch.
- Added `Queue.RunWorker` for opt-in periodic draining.
- Added queue worker config:
  - `RESEARCHOPS_QUEUE_WORKER_ENABLED`
  - `RESEARCHOPS_QUEUE_WORKER_INTERVAL_SECONDS`
  - `RESEARCHOPS_QUEUE_WORKER_BATCH_SIZE`
- Added `POST /queue/drain`.
- Added CLI `queue drain [max]`.
- Added frontend Drain action.
- Updated docs and acceptance checklist.

## Verification

```bash
cd go-core && go test ./...
.venv/bin/python -m pytest -q
cd frontend && npm run build
```

Observed results:

- Go tests passed.
- Python tests passed: 15 passed.
- Frontend build passed.

## Live Check

Created three pending Python jobs in a temporary SQLite database, then ran:

```bash
go run ./cmd/researchops-gateway --db /tmp/researchops-drain-1779197600.sqlite --python-executor-url http://127.0.0.1:8000 queue drain 2
```

Observed result: two jobs were marked `success`; one job remained `pending`.

## Safety Decision

The automatic queue worker is opt-in by default, so pending jobs are not failed automatically if Python FastAPI is offline.
