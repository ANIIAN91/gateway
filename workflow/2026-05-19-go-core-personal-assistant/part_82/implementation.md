# Part 82 Implementation

## Backend

- Added `UpdateAgentProfile` in `go-core/internal/store/agents.go`.
- Added `POST /agents/{id}` handling in `go-core/internal/server/agents.go`.
- The API accepts descriptor IDs with the `custom-` prefix and raw profile IDs.
- Built-in Agent IDs return not found because only SQLite-backed custom profiles are mutable.
- Added CLI `agents update ID NAME [KIND] [CAPABILITY]`.

## Frontend

- Added `api.updateAgent` and `updateAgent` refresh handler in `App`.
- Added custom-only edit controls in `AgentPanel`.
- Inline editing updates name, kind, and capability.
- Built-in Agent rows do not render edit or archive buttons.

## Verification

- Extended render-check to assert custom Agent rows render edit/archive markers and built-in Agent rows do not.
- Extended smoke source markers to require update wiring.
