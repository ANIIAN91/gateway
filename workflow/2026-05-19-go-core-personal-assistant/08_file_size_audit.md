# File Size Audit

## Rule

Keep generated and modified files under 600 lines unless an exception is documented.

## Current Watch List

- Existing `src/researchops_gateway/storage/database.py`: 363 lines, below limit.
- `Makefile`: 114 lines after Part 69.
- `scripts/doctor.sh`: 78 lines after Part 68.
- `scripts/handoff-check.sh`: 18 lines after Part 68.
- `scripts/start-local-stack.sh`: 103 lines after Part 52.
- `scripts/stop-local-stack.sh`: 64 lines after Part 46.
- `scripts/local-stack-status.sh`: 87 lines after Part 62.
- `scripts/review-status.sh`: 192 lines after Part 66.
- `scripts/llm-check.sh`: 39 lines after Part 59.
- `scripts/secret-scan.sh`: 9 lines after Part 67.
- `scripts/telegram-check.sh`: 33 lines after Part 57.
- `scripts/telegram-bot.sh`: 38 lines after Part 57.
- `scripts/workflow-doctor.sh`: 83 lines after Part 65.
- `scripts/smoke.sh`: 220 lines after Part 61.
- `docs/RUNBOOK.md`: 222 lines after Part 69.
- `docs/TELEGRAM_SETUP.md`: 45 lines after Part 63.
- `docs/ACCEPTANCE.md`: 114 lines after Part 69.
- `docs/REVIEW_PACKET.md`: 131 lines after Part 69.
- New Go and frontend files should be split before 500 lines.
- `go-core/internal/store/store.go`: 402 lines after Part 06 split.
- `go-core/internal/store/aggregates.go`: 35 lines after Part 10.
- `go-core/internal/store/jobs.go`: 119 lines after Part 06 split.
- `go-core/cmd/researchops-gateway/main.go`: 287 lines after Part 55.
- `go-core/internal/config/config.go`: 74 lines after Part 62.
- `go-core/internal/config/config_test.go`: 37 lines after Part 62.
- `go-core/internal/llm/client.go`: 114 lines after Part 62.
- `go-core/internal/telegram/status.go`: 37 lines after Part 63.
- `go-core/internal/telegram/status_test.go`: 36 lines after Part 63.
- `go-core/internal/llm/status.go`: 43 lines after Part 59.
- `go-core/internal/llm/status_test.go`: 36 lines after Part 59.
- `frontend/src/App.tsx`: 289 lines after Part 61.
- `frontend/src/api.ts`: 95 lines after Part 49.
- `frontend/src/components/dashboard/QueuePanel.tsx`: 80 lines.
- `frontend/src/components/dashboard/OverviewPanel.tsx`: 71 lines after Part 61.
- `frontend/src/components/dashboard/TasksPanel.tsx`: 50 lines.
- `frontend/src/components/dashboard/LLMPanel.tsx`: 93 lines after Part 60.
- `go-core/internal/queue/service.go`: 186 lines after Part 13, below limit.
- `go-core/internal/server/status.go`: 86 lines after Part 49.
- `scripts/start-go-core.sh`: 84 lines after Part 49.
- `go-core/internal/server/server.go`: 347 lines after Part 13, below limit.
- `go-core/internal/server/server_test.go`: 121 lines after Part 27.
- `go-core/internal/server/queue_test.go`: 195 lines after Part 27.
- `frontend/src/components/dashboard/TelegramPanel.tsx`: 123 lines after Part 61.
- `frontend/scripts/render-check.mjs`: 72 lines after Part 69.
- `go-core/internal/server/status_test.go`: 207 lines after Part 49.
- `workflow/2026-05-19-go-core-personal-assistant/final/acceptance_audit.md`: 53 lines after Part 69.
- `workflow/2026-05-19-go-core-personal-assistant/final/final_review.md`: 16 lines after Part 64.

## Exceptions

- `docs/ORIGINAL_PLAN.md`: pre-existing 1483-line historical source document; not modified in this round.
- `frontend/package-lock.json`: generated npm lockfile, 2220 lines; kept as a reproducible dependency artifact rather than manually split.
