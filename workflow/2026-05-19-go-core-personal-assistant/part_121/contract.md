# Part 121 Contract

## Objective

Improve the local Agent creation and scan workflow by exposing the existing safe profile-template path in the Web Command page.

## Scope

- Add a copyable `Agent Profile Template Command` to the Command page.
- The command must create an ignored `agents/*.local.json` descriptor with only allowed non-secret fields.
- The command must run scan preview/import/status commands against the existing Agent scan API.
- Add render-check and source-smoke coverage for the new command markers.

## Non-Goals

- No scanner allowlist changes.
- No new Agent execution capability.
- No credential fields in Agent profile examples.
- No backend schema changes.

## Acceptance

- `cd frontend && npm run build` passes.
- `cd frontend && npm run render-check` passes and sees the template command.
- `make frontend-source-smoke` passes.
- Full no-secret acceptance passes.
- Workflow/final records mention Part 121.
