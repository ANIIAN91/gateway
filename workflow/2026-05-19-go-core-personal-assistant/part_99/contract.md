# Part 99 Contract

## Objective

Simplify frontend dashboard action code while preserving current behavior, safety boundaries, and extensibility.

## Scope

- Reduce duplicated busy/error/try-finally control flow in `useGatewayDashboard`.
- Keep dashboard data loading separate from action execution wrappers.
- Preserve existing error semantics:
  - save/config and Agent lifecycle actions still reject so child components can show local failures.
  - ordinary button actions still surface the global error and do not reject to the UI.
- Record the simplification in workflow and final audit files.

## Non-Goals

- Do not change API routes, payload shapes, or page ownership.
- Do not change secret handling, persistence, or redaction behavior.
- Do not introduce a state-management library or broader frontend refactor.

## Acceptance

- `npm run build` passes.
- `npm run render-check` passes.
- `make workflow-doctor` passes.
- Full `make handoff-check CHECK_LLM=0 PYTHON=.venv/bin/python` passes after commit.
