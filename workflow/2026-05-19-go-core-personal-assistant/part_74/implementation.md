# Part 74 Implementation

## Frontend

- `frontend/src/components/dashboard/AgentPanel.tsx` adds the new `Agents` page.
- The Agent Registry lists:
  - `Core Gateway Agent`
  - `LLM Runtime Agent`
  - `Telegram Interface Agent`
  - `S3 Backup Server Agent`
  - `Bitwarden SSH Ops Agent` as planned, not implemented
- `frontend/src/components/dashboard/BackupPanel.tsx` now separates:
  - `S3BackupAgentSettingsCard` for global Agent config and `Save Config`
  - `S3BackupEvidenceCard` for `s3-backup-check` enqueue only
- `frontend/src/App.tsx` adds the `Agents` nav tab and routes S3 config save only through that page.
- `frontend/src/api.ts` uses `/agent/config/s3` for S3 config reads and writes.

## Go Core

- `go-core/internal/server/server.go` registers `/agent/config/s3` to the existing S3 config handler.
- `/config/s3` remains available for compatibility.
- Existing redaction, `.env` write, runtime status update, executor sync, and Origin guard behavior are reused.

## Verification Harness

- `frontend/scripts/render-check.mjs` now renders `/#agents`, `?tab=agents`, and the evidence-only `#backup`.
- `scripts/smoke.sh` checks `/agent/config/s3` redaction plus Agents/S3 evidence frontend markers.

## Documentation

- `docs/ACCEPTANCE.md`, `docs/RUNBOOK.md`, `docs/REVIEW_PACKET.md`, and `docs/API.md` now describe the Agent-owned S3 config path.
