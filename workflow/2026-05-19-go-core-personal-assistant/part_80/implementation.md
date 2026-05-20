# Part 80 Implementation

## Store

- Added `ArchiveAgentProfile(ctx, id, reason)` in `go-core/internal/store/agents.go`.
- The method sets `enabled=0`, `status=Archived`, and `tone=info` for enabled profiles.
- The method writes an `archive_agent_profile` audit record and returns the archived row.
- `ListAgentProfiles` continues to return enabled profiles only.

## API And CLI

- Added `POST /agents/{id}/archive` through the Go server.
- The route accepts both raw profile IDs and frontend descriptor IDs with the `custom-` prefix.
- Built-in Agent IDs are rejected with not-found semantics because they are not SQLite custom profiles.
- Agent write routes use the same local-origin guard as other local config writes.
- Added CLI `agents archive ID [REASON]`.

## Frontend

- Added `api.archiveAgent`.
- Added a custom-row archive icon action on `/#agents`.
- Built-in Agent rows do not render the archive button.
- The action refreshes the registry after archive.

## Docs And Smoke

- Added API/runbook/acceptance/review packet references for custom Agent Profile archive.
- Extended smoke source markers to require frontend archive wiring.
