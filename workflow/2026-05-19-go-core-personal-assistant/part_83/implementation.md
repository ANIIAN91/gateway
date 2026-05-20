# Part 83 Implementation

## Backend

- Added `ListArchivedAgentProfiles` and `RestoreAgentProfile` in the Go store.
- Added `GET /agents/archived`.
- Added `POST /agents/{id}/restore`.
- Added CLI `agents archived` and `agents restore`.

## Frontend

- Added `AgentProfile` API type.
- App refresh now loads archived profiles.
- Agents page now includes `Archived Agent Profiles`.
- Archived rows expose a restore icon button.

## Verification

- Render-check asserts the restore action appears for archived custom profiles.
- Smoke checks archived/restore frontend wiring markers.
