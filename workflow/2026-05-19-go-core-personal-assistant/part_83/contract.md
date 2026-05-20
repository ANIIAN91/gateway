# Part 83 Contract: Archived Agent Profile Restore

## Objective

Complete the soft-archive lifecycle for custom Agent Profiles by making archived profiles visible and restorable.

## Scope

- Add store support to list archived profiles and restore archived profiles.
- Add Go API support for `GET /agents/archived` and `POST /agents/{id}/restore`.
- Add CLI support for `agents archived` and `agents restore ID [REASON]`.
- Add frontend Archived Agent Profiles panel with restore action.
- Update smoke/render checks, docs, workflow state, and final audit.

## Non-Goals

- Do not physically delete profiles.
- Do not restore or mutate built-in Agent descriptors.
- Do not add execution/work routes to custom profiles.
- Do not expose secrets in profile list responses.

## Acceptance Evidence

- Go tests cover archived list, restore, built-in restore rejection, and remote-origin restore rejection.
- CLI temp DB lifecycle verifies add, update, archive, archived list, restore, and active list.
- Frontend build/render checks cover Archived Agent Profiles and restore marker.
- Live no-secret acceptance passes after restarting the local stack.
