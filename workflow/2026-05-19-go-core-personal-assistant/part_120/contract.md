# Part 120 Contract

## Objective

Improve the Memory and Agent usage flow by making Agent-scoped memories easy to create and search from the Memory page.

## Scope

- Pass the current Agent Registry descriptors into the Memory page.
- Add Memory page scope shortcuts:
  - Global scope.
  - One `agent:<id>` scope for each available Agent descriptor.
- Selecting a shortcut must update both the create-memory scope and the search scope filter.
- Add render-check and source-smoke coverage for the Agent scope controls.

## Non-Goals

- No backend memory schema changes.
- No Agent execution framework.
- No relaxation of Agent scanner/profile safety rules.
- No credential storage or credential display changes.

## Acceptance

- `cd frontend && npm run build` passes.
- `cd frontend && npm run render-check` passes and sees Agent scope controls.
- `make frontend-source-smoke` passes.
- Full no-secret acceptance passes.
- Workflow/final records mention Part 120.
