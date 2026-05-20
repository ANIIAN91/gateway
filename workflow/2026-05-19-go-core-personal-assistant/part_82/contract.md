# Part 82 Contract: Custom Agent Profile Edit

## Objective

Make local custom Agent Profiles maintainable after creation by allowing operators to edit their non-secret descriptor fields.

## Scope

- Add store support to update enabled custom Agent Profiles.
- Add Go API support for `POST /agents/{id}`.
- Add CLI support for `agents update ID NAME [KIND] [CAPABILITY]`.
- Add frontend edit controls on custom Agent rows only.
- Update smoke/render checks, docs, workflow state, and final audit.

## Non-Goals

- Do not edit built-in Agent descriptors.
- Do not store secrets in Agent Profiles.
- Do not add execution routes or operational powers to custom Agent Profiles.
- Do not add restore behavior for archived profiles.

## Acceptance Evidence

- Go tests cover store update, API update, built-in update rejection, and remote-origin write rejection.
- CLI temp DB lifecycle verifies add, update, list, and archive.
- Frontend build and render-check pass, including custom-only edit/action markers.
- Live no-secret acceptance passes before commit.
