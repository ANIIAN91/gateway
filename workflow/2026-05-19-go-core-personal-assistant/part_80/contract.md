# Part 80 Contract: Custom Agent Profile Archive

## Objective

Close the lifecycle gap for local custom Agent Profiles by allowing operators to archive profiles without deleting their audit trail.

## Scope

- Add store support to disable an enabled custom Agent Profile and mark it archived.
- Add Go API support for `POST /agents/{id}/archive`.
- Add CLI support for `agents archive ID [REASON]`.
- Add a frontend archive action for custom Agent rows only.
- Update tests, smoke checks, docs, workflow state, and acceptance audit.

## Non-Goals

- Do not physically delete Agent Profile rows.
- Do not allow built-in Agent descriptors to be archived.
- Do not add execution/work routes for custom Agent Profiles.
- Do not expose or store any secret material in Agent Profiles.

## Acceptance Evidence

- Go store and server tests cover custom profile archive, built-in archive rejection, and local-origin write restrictions.
- Frontend build and render checks pass.
- CLI lifecycle check creates, archives, and confirms an archived profile is hidden from active list output.
- Full no-secret live acceptance and secret scan pass before handoff.
