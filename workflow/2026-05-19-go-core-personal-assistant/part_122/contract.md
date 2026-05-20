# Part 122 Contract

## Objective

Align the Command page Memory workflow with Agent-scoped memory support.

## Scope

- Add an Agent-scoped memory search example to the `Memory Command` block.
- Add an Agent-scoped memory create example using `scope:"agent:s3-backup-server"`.
- Add render-check and source-smoke coverage for the scoped memory marker.

## Non-Goals

- No memory API changes.
- No CLI argument expansion.
- No Agent execution changes.
- No credential examples.

## Acceptance

- `cd frontend && npm run build` passes.
- `cd frontend && npm run render-check` passes and sees the scoped memory command.
- `make frontend-source-smoke` passes.
- Full no-secret acceptance passes.
- Workflow/final records mention Part 122.
