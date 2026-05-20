# Part 78 Implementation

## Store

- Added `agent_profiles` to the SQLite schema and health table list.
- Added `AgentProfile`, `CreateAgentProfile`, `GetAgentProfile`, and `ListAgentProfiles`.
- Profile creation records an audit log entry.

## Go API and CLI

- `GET /agents` appends custom profile descriptors to built-in Agent descriptors.
- `POST /agents` creates a custom profile from `name`, `kind`, and `capability`.
- Custom descriptors use `custom=true`, `configured=true`, `planned=true`, `ready=false`, and `available=false`.
- CLI adds `agents list` and `agents add NAME [KIND] [CAPABILITY]`.

## Frontend

- `frontend/src/api.ts` adds `createAgent`.
- `App` refreshes registry state after profile creation.
- `AgentPanel` adds `Create Agent Profile` with name/kind/capability fields and an `Add Agent` action.

## Verification Harness

- Render check now asserts custom Agent Profile form markers.
- Smoke checks custom Agent profile UI and API wiring markers without mutating the live acceptance database.
