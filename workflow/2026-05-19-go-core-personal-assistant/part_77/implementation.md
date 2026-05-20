# Part 77 Implementation

## Go Core

- Added `go-core/internal/ops` with `CheckBitwardenSSHConfig`.
- Added config fields for `RESEARCHOPS_SSH_AUTH_SOCK` / `SSH_AUTH_SOCK` and `RESEARCHOPS_BW_SESSION` / `BW_SESSION`.
- Added `ops.bitwarden` to `/status` with redacted readiness flags.
- Updated `GET /agents` so `bitwarden-ssh-ops` reports SSH agent readiness and keeps `planned=true` until a real ops work route exists.
- Added CLI `bitwarden check`.

## Scripts

- Added `scripts/bitwarden-check.sh`.
- Added `make bitwarden-check`.
- Added Bitwarden SSH readiness fields to `make review-status`.
- Extended smoke to assert `ops.bitwarden` status paths and the new Agent descriptor boundary.

## Frontend

- Added `frontend/src/components/dashboard/OpsPanel.tsx`.
- Rendered `Bitwarden SSH Ops Agent` under the Agents page with socket/session/CLI readiness flags and a copyable `make bitwarden-check` command.
- Extended TypeScript API types and render checks.

## Documentation

- Updated README, API, RUNBOOK, ACCEPTANCE, REVIEW_PACKET, `.env.example`, workflow state, and acceptance audit.
