# Part 114 Contract

## Objective

Harden the frontend source smoke after the dashboard primitive refactors by directly checking the shared primitive module.

## Scope

- Add `DashboardPrimitives.tsx` to `scripts/frontend-source-smoke.py` source fetching.
- Require markers for shared text field, status row, secret field, and inline state primitives.
- Preserve all existing page ownership and route marker checks.

## Non-Goals

- No frontend behavior changes.
- No new browser test framework.
- No changes to `make smoke` orchestration beyond the helper's marker coverage.

## Acceptance

- `make frontend-source-smoke` passes.
- Full no-secret acceptance passes.
- Workflow/final records mention Part 114.
