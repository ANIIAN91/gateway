# Part 76 Contract: Queue Safety Controls

## Objective

Close the operational safety gap exposed by stale pending `s3-backup-check` jobs: prevent the S3 evidence page from creating missing-config jobs and provide a safe way to cancel pending jobs without dispatching them.

## Scope

- Add a Go queue cancel operation for `pending` jobs only.
- Add HTTP `POST /queue/jobs/{id}/cancel`.
- Add CLI `queue cancel <id> [reason...]`.
- Add Queue page pending-row cancel controls.
- Disable S3 Backup evidence enqueue until the S3 Backup Server Agent is ready.
- Update queue status keys to include `canceled`.
- Extend tests, render/smoke markers, docs, and workflow state.

## Non-Goals

- Do not delete job records.
- Do not cancel running/success/failed jobs.
- Do not automatically cancel existing live pending jobs without an explicit operator action.
- Do not dispatch stale S3 jobs while S3 credentials are missing.

## Acceptance Evidence

- Go queue service tests prove pending jobs can be canceled and non-pending jobs cannot.
- Go server tests prove the cancel endpoint returns canceled jobs and conflict for non-pending jobs.
- Frontend build/render checks pass with Queue action column.
- Smoke checks `queue.by_status.canceled` and Queue cancel UI markers.
- Full no-secret acceptance passes without executing stale S3 jobs.
