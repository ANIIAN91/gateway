# Part 81 Contract: Custom Agent Archive Render Proof

## Objective

Strengthen frontend verification so the custom Agent archive button is proven by rendered React output, not only by source markers.

## Scope

- Extend `frontend/scripts/render-check.mjs`.
- Directly render `AgentPanel` with one built-in Agent and one custom Agent.
- Assert custom Agent rows render an archive action.
- Assert built-in Agent rows do not render an archive action.
- Update workflow state and final audit records.

## Non-Goals

- Do not change runtime Agent archive behavior.
- Do not add a frontend test framework.
- Do not add restore/edit Agent Profile behavior.

## Acceptance Evidence

- `cd frontend && npm run render-check` passes.
- `cd frontend && npm run build` passes.
- Workflow doctor and live acceptance pass after the verification change.
