# File Size Audit

## Rule

Keep generated and modified files under 600 lines unless an exception is documented.

## Current Watch List

- Existing `src/researchops_gateway/storage/database.py`: 363 lines, below limit.
- `Makefile`: 97 lines after Part 51.
- `scripts/doctor.sh`: 76 lines after Part 46.
- `scripts/start-local-stack.sh`: 103 lines after Part 49.
- `scripts/stop-local-stack.sh`: 64 lines after Part 46.
- `scripts/local-stack-status.sh`: 56 lines after Part 50.
- `scripts/review-status.sh`: 126 lines after Part 50.
- `scripts/workflow-doctor.sh`: 78 lines after Part 45.
- `scripts/smoke.sh`: 178 lines after Part 51.
- `docs/RUNBOOK.md`: 183 lines after Part 50.
- New Go and frontend files should be split before 500 lines.
- `go-core/internal/store/store.go`: 402 lines after Part 06 split.
- `go-core/internal/store/aggregates.go`: 35 lines after Part 10.
- `go-core/internal/store/jobs.go`: 119 lines after Part 06 split.
- `frontend/src/App.tsx`: 243 lines after Part 44.
- `frontend/src/api.ts`: 95 lines after Part 49.
- `frontend/src/components/dashboard/QueuePanel.tsx`: 80 lines.
- `frontend/src/components/dashboard/OverviewPanel.tsx`: 69 lines.
- `frontend/src/components/dashboard/TasksPanel.tsx`: 50 lines.
- `go-core/internal/queue/service.go`: 186 lines after Part 13, below limit.
- `go-core/internal/server/status.go`: 86 lines after Part 49.
- `scripts/start-go-core.sh`: 84 lines after Part 49.
- `go-core/internal/server/server.go`: 347 lines after Part 13, below limit.
- `go-core/internal/server/server_test.go`: 121 lines after Part 27.
- `go-core/internal/server/queue_test.go`: 195 lines after Part 27.
- `frontend/src/components/dashboard/TelegramPanel.tsx`: 116 lines after Part 44.
- `go-core/internal/server/status_test.go`: 207 lines after Part 49.

## Exceptions

- `docs/ORIGINAL_PLAN.md`: pre-existing 1483-line historical source document; not modified in this round.
- `frontend/package-lock.json`: generated npm lockfile, 2220 lines; kept as a reproducible dependency artifact rather than manually split.
