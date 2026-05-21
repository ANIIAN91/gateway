# File Size Audit

## Rule

Keep generated and modified files under 600 lines unless an exception is documented.

## Current Watch List

- Existing `src/researchops_gateway/storage/database.py`: 363 lines, below limit.
- `Makefile`: 123 lines after Part 134.
- `scripts/doctor.sh`: 79 lines after Part 109.
- `scripts/handoff-check.sh`: 18 lines after Part 68.
- `scripts/start-local-stack.sh`: 137 lines after Part 71.
- `scripts/stop-local-stack.sh`: 64 lines after Part 46.
- `scripts/local-stack-status.sh`: 90 lines after Part 91.
- `scripts/review-status.sh`: 347 lines after Part 101.
- `scripts/llm-check.sh`: 39 lines after Part 59.
- `scripts/s3-check.sh`: 43 lines after Part 70.
- `scripts/secret-scan.sh`: 9 lines after Part 70.
- `scripts/telegram-check.sh`: 33 lines after Part 57.
- `scripts/telegram-bot.sh`: 38 lines after Part 57.
- `scripts/workflow-doctor.sh`: 118 lines after Part 107.
- `README.md`: 317 lines after Part 89.
- `agents/README.md`: 30 lines after Part 89.
- `docs/API.md`: 203 lines after Part 138.
- `docs/HYBRID_ARCHITECTURE.md`: 129 lines after Part 139.
- `docs/RUNBOOK.md`: 360 lines after Part 139.
- `docs/TELEGRAM_SETUP.md`: 46 lines after Part 139.
- `docs/ACCEPTANCE.md`: 145 lines after Part 91.
- `docs/REVIEW_PACKET.md`: 169 lines after Part 139.
- New Go and frontend files should be split before 500 lines.
- `src/researchops_gateway/config.py`: 147 lines after Part 71.
- `src/researchops_gateway/executor/local_executor.py`: 264 lines after Part 71.
- `src/researchops_gateway/executor/s3_backup.py`: 252 lines after Part 71.
- `src/researchops_gateway/api.py`: 194 lines after Part 73.
- `tests/test_s3_backup_executor.py`: 131 lines after Part 71.
- `tests/test_executor_api.py`: 130 lines after Part 73.
- `go-core/internal/store/store.go`: 429 lines after Part 101.
- `go-core/internal/store/memory.go`: 270 lines after Part 102.
- `go-core/internal/store/memory_test.go`: 71 lines after Part 105.
- `go-core/internal/store/aggregates.go`: 35 lines after Part 10.
- `go-core/internal/store/jobs.go`: 119 lines after Part 06 split.
- `go-core/cmd/researchops-gateway/main.go`: 318 lines after Part 139 split.
- `go-core/cmd/researchops-gateway/agents.go`: 105 lines after Part 137 split.
- `go-core/cmd/researchops-gateway/telegram.go`: 67 lines after Part 139 split.
- `go-core/cmd/researchops-gateway/telegram_test.go`: 86 lines after Part 139.
- `go-core/cmd/researchops-gateway/memory.go`: 86 lines after Part 101.
- `go-core/cmd/researchops-gateway/main_test.go`: 70 lines after Part 89.
- `go-core/internal/config/config.go`: 94 lines after Part 86.
- `go-core/internal/config/config_test.go`: 63 lines after Part 73.
- `go-core/internal/config/localenv.go`: 84 lines after Part 73.
- `go-core/internal/config/localenv_test.go`: 43 lines after Part 73.
- `go-core/internal/backup/status.go`: 58 lines after Part 70.
- `go-core/internal/backup/status_test.go`: 34 lines after Part 70.
- `go-core/internal/llm/client.go`: 114 lines after Part 62.
- `go-core/internal/telegram/status.go`: 37 lines after Part 63.
- `go-core/internal/telegram/status_test.go`: 36 lines after Part 63.
- `go-core/internal/llm/status.go`: 43 lines after Part 59.
- `go-core/internal/llm/status_test.go`: 36 lines after Part 59.
- `go-core/internal/agentscan/scanner.go`: 144 lines after Part 87.
- `go-core/internal/agentscan/scanner_test.go`: 50 lines after Part 87.
- `go-core/internal/store/agents.go`: 258 lines after Part 86.
- `go-core/internal/server/agents.go`: 262 lines after Part 132 split.
- `go-core/internal/server/agents_registry.go`: 248 lines after Part 132 split.
- `go-core/internal/server/agents_test.go`: 194 lines after Part 101.
- `go-core/internal/server/agents_profiles_test.go`: 362 lines after Part 94.
- `frontend/src/App.tsx`: 251 lines after Part 103.
- `frontend/src/hooks/useGatewayDashboard.ts`: 278 lines after Part 104.
- `frontend/src/api.ts`: 352 lines after Part 104.
- `frontend/src/components/dashboard/QueuePanel.tsx`: 80 lines.
- `frontend/src/components/dashboard/OverviewPanel.tsx`: 115 lines after Part 85.
- `frontend/src/components/dashboard/TasksPanel.tsx`: 50 lines.
- `frontend/src/components/dashboard/DashboardPrimitives.tsx`: 178 lines after Part 118.
- `frontend/src/components/dashboard/LLMPanel.tsx`: 173 lines after Part 118.
- `frontend/src/components/dashboard/AgentPanel.tsx`: 195 lines after Part 135.
- `frontend/src/components/dashboard/AgentFileScanCard.tsx`: 85 lines after Part 135.
- `frontend/src/components/dashboard/AgentProfileCards.tsx`: 215 lines after Part 135.
- `frontend/src/components/dashboard/dashboardNavigation.ts`: 4 lines after Part 135.
- `frontend/src/components/dashboard/CommandPanel.tsx`: 117 lines after Part 113.
- `frontend/src/components/dashboard/MemoryPanel.tsx`: 145 lines after Part 112.
- `frontend/src/components/dashboard/S3AgentSettingsCard.tsx`: 118 lines after Part 118.
- `go-core/internal/queue/service.go`: 186 lines after Part 13, below limit.
- `go-core/internal/server/status.go`: 121 lines after Part 101.
- `go-core/internal/server/memory.go`: 175 lines after Part 138.
- `go-core/internal/server/memory_test.go`: 310 lines after Part 138.
- `go-core/internal/server/s3_config.go`: 175 lines after Part 73.
- `scripts/start-go-core.sh`: 112 lines after Part 101.
- `go-core/internal/server/server.go`: 427 lines after Part 139, below limit.
- `go-core/internal/server/status_test.go`: 356 lines after Part 91.
- `go-core/internal/server/server_test.go`: 460 lines after Part 90.
- `go-core/internal/server/queue_test.go`: 195 lines after Part 27.
- `frontend/src/components/dashboard/TelegramPanel.tsx`: 90 lines after Part 118.
- `frontend/src/components/dashboard/OpsPanel.tsx`: 47 lines after Part 117.
- `frontend/scripts/render-check.mjs`: 275 lines after Part 136 split.
- `frontend/scripts/render-check-fixtures.mjs`: 223 lines after Part 136 split.
- `scripts/local-stack-status.sh`: 90 lines after Part 91.
- `scripts/review-status.sh`: 347 lines after Part 101.
- `scripts/smoke.sh`: 339 lines after Part 134.
- `scripts/frontend-source-smoke.py`: 193 lines after Part 135.
- `workflow/2026-05-19-go-core-personal-assistant/final/acceptance_audit.md`: 128 lines after Part 138.
- `workflow/2026-05-19-go-core-personal-assistant/final/final_output.md`: 178 lines after Part 138.
- `workflow/2026-05-19-go-core-personal-assistant/final/verification_evidence.md`: 448 lines after Part 138.
- `workflow/2026-05-19-go-core-personal-assistant/final/integration.md`: 162 lines after Part 138.
- `workflow/2026-05-19-go-core-personal-assistant/final/final_review.md`: 16 lines after Part 64.

## Exceptions

- `docs/ORIGINAL_PLAN.md`: pre-existing 1483-line historical source document; not modified in this round.
- `frontend/package-lock.json`: generated npm lockfile, 2220 lines; kept as a reproducible dependency artifact rather than manually split.
