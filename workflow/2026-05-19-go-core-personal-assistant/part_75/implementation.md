# Part 75 Implementation

## Go Core

- `go-core/internal/server/agents.go` adds `GET /agents`.
- The registry returns redacted `AgentDescriptor` records with id, name, kind, capability, status, tone, readiness, availability, routes, and job types.
- S3 Backup Server Agent readiness combines Go S3 config readiness with Python executor `s3-backup-check` capability.
- Executor capability failure does not fail `/agents`; the response keeps registry rows and records `executor_error`.
- Bitwarden SSH Ops Agent is returned as `planned=true` only.

## Frontend

- `frontend/src/api.ts` defines `AgentDescriptor` and `api.agents`.
- `frontend/src/App.tsx` fetches agents during refresh.
- `frontend/src/components/dashboard/AgentPanel.tsx` renders backend Agent descriptors when available and static fallback descriptors before fetch completes.

## Verification Harness

- `scripts/smoke.sh` now calls `/agents`, checks required ids, checks S3 route/job type, checks Bitwarden planned state, rejects credential field names, and confirms frontend Agents API wiring.
- `scripts/review-status.sh` prints compact Agent Registry fields for handoff diagnostics.

## Documentation

- `docs/API.md`, `docs/ACCEPTANCE.md`, `docs/RUNBOOK.md`, and `docs/REVIEW_PACKET.md` describe `/agents`.
