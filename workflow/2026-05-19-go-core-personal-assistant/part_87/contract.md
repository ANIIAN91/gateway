# Part 87 Contract

## Goal

Add non-mutating Agent scan diagnostics so users can see local profile file problems before importing them.

## Scope

- Add `GET /agents/scan` as a read-only preview.
- Keep `POST /agents/scan` as the only scan import path.
- Surface preview data in review-status and frontend Agents page.
- Preserve the descriptor-only, no-secret Agent profile file rule.

## Non-goals

- No automatic import during smoke or review-status.
- No credential scanning beyond the existing unsupported-field rejection and tracked secret scan.
- No executable Agent work routes.

## Acceptance

- Go tests cover preview and prove it does not mutate the registry.
- Frontend render check covers the Agent File Scan card.
- Smoke checks the GET preview shape without importing profiles.
- Live acceptance, secret scan, and handoff-check pass.
