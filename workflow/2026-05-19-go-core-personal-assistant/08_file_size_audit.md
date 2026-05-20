# File Size Audit

## Rule

Keep generated and modified files under 600 lines unless an exception is documented.

## Current Watch List

- Existing `src/researchops_gateway/storage/database.py`: 363 lines, below limit.
- `Makefile`: 94 lines after Part 46.
- `scripts/doctor.sh`: 76 lines after Part 46.
- `scripts/start-local-stack.sh`: 101 lines after Part 46.
- `scripts/stop-local-stack.sh`: 64 lines after Part 46.
- `scripts/local-stack-status.sh`: 23 lines after Part 46.
- `scripts/review-status.sh`: 90 lines after Part 47.
- `scripts/workflow-doctor.sh`: 78 lines after Part 45.
- `scripts/smoke.sh`: 175 lines after Part 44.
- `docs/RUNBOOK.md`: 117 lines after Part 25.
- New Go and frontend files should be split before 500 lines.
- `go-core/internal/store/store.go`: 402 lines after Part 06 split.
- `go-core/internal/store/aggregates.go`: 35 lines after Part 10.
- `go-core/internal/store/jobs.go`: 119 lines after Part 06 split.
- `frontend/src/App.tsx`: 243 lines after Part 44.
- `frontend/src/api.ts`: 90 lines after Part 12.
- `frontend/src/components/dashboard/QueuePanel.tsx`: 80 lines.
- `frontend/src/components/dashboard/OverviewPanel.tsx`: 69 lines.
- `frontend/src/components/dashboard/TasksPanel.tsx`: 50 lines.
- `go-core/internal/queue/service.go`: 186 lines after Part 13, below limit.
- `go-core/internal/server/status.go`: 74 lines after Part 11.
- `go-core/internal/server/server.go`: 347 lines after Part 13, below limit.
- `go-core/internal/server/server_test.go`: 121 lines after Part 27.
- `go-core/internal/server/queue_test.go`: 195 lines after Part 27.
- `frontend/src/components/dashboard/TelegramPanel.tsx`: 116 lines after Part 44.
- `go-core/internal/server/status_test.go`: 167 lines after Part 43.

## Exceptions

- `docs/ORIGINAL_PLAN.md`: pre-existing 1483-line historical source document; not modified in this round.
- `frontend/package-lock.json`: generated npm lockfile, 2220 lines; kept as a reproducible dependency artifact rather than manually split.
