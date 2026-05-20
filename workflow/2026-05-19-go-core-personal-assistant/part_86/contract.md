# Part 86 Contract

## Goal

Make `Scan Agents` more than a UI refresh by allowing the Go core to scan local non-secret Agent profile definition files and import them into the Agent Registry.

## Scope

- Add a local Agent profile scan directory controlled by `RESEARCHOPS_AGENT_PROFILE_DIR`.
- Support `POST /agents/scan` and CLI `agents scan [DIR]`.
- Import only non-secret descriptor fields: `id`, `name`, `kind`, and `capability`.
- Upsert scanned profiles into SQLite so repeated scans update instead of duplicating.
- Wire the frontend `Scan Agents` button to the scan endpoint.
- Document how users can create a local profile file and scan it.

## Non-goals

- No execution routes for scanned Agents.
- No credentials in profile files.
- No automatic scan during smoke or acceptance that could mutate user local profiles.

## Acceptance

- Go tests cover scanner parsing, unsupported field rejection, store upsert, and server scan import.
- Frontend build and render check pass.
- CLI `agents scan` imports a temp JSON profile.
- Live acceptance passes after restarting the local stack.
