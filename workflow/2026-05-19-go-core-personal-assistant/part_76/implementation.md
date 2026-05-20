# Part 76 Implementation

## Go Core

- `go-core/internal/queue/service.go` adds `StatusCanceled` and `CancelPending`.
- `go-core/internal/store/jobs.go` adds `CancelJob`.
- `go-core/internal/server/server.go` adds `POST /queue/jobs/{id}/cancel`.
- `go-core/cmd/researchops-gateway/main.go` adds `queue cancel <id> [reason...]`.
- Queue summaries now include `canceled`.

## Frontend

- `frontend/src/api.ts` adds `cancelJob`.
- `frontend/src/App.tsx` wires `cancelJob` into `QueuePanel`.
- `frontend/src/components/dashboard/QueuePanel.tsx` adds an action column and cancel icon button for pending rows.
- `frontend/src/components/dashboard/BackupPanel.tsx` disables `Enqueue Evidence Check` unless S3 runtime status is ready.

## Verification Harness

- Queue and server tests cover pending-only cancellation.
- Render check covers Queue action column.
- Smoke checks `queue.by_status.canceled` and source markers for cancel controls.

## Runtime Note

The two existing pending `s3-backup-check` jobs were inspected but not canceled automatically. Canceling them is now an explicit Queue page/API action.
