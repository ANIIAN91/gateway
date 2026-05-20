# Part 78 Contract: Custom Agent Profiles

## Objective

Move the Agent model from fixed built-in rows toward user-extensible multi-Agent management by adding local custom Agent Profiles.

## Scope

- Add a SQLite-backed `agent_profiles` table.
- Add store methods and tests for creating/listing profiles.
- Add `POST /agents` to create custom profiles and merge them into `GET /agents`.
- Add CLI `agents list` and `agents add`.
- Add a frontend `Create Agent Profile` form under `/#agents`.
- Update smoke/render/docs/workflow.

## Non-Goals

- Do not execute custom Agent work.
- Do not store secrets or credential fields in Agent Profiles.
- Do not add delete/edit lifecycle yet.
- Do not turn custom profiles into autonomous workers.

## Acceptance Evidence

- Store and server tests cover profile persistence and `/agents` merge behavior.
- Frontend build/render checks include the create form.
- Smoke checks frontend markers for custom Agent creation.
- Docs clarify that custom profiles are registry descriptors only.
