# Part 88 Contract

## Goal

Make the frontend Agent scan preview show which local Agent files will be imported, not just aggregate counts.

## Scope

- Render detected profile names, kinds, capabilities, and source files from `GET /agents/scan`.
- Keep scan preview read-only and keep import under `POST /agents/scan`.
- Extend frontend render verification for the detected profile list.
- Update workflow and acceptance records.

## Non-goals

- No new Agent execution route.
- No schema expansion beyond the existing preview payload.
- No secret-bearing Agent profile fields.

## Acceptance

- `Agent File Scan` shows `Detected Profiles` when preview profiles exist.
- Render check proves detected profile names and source files are present.
- Frontend build, workflow doctor, live acceptance, secret scan, and handoff-check pass.
