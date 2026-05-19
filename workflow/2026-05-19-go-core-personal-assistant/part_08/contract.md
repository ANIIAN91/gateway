# Part 08 Contract

## Name

Split frontend dashboard views.

## MAGI Position

- 审视: `frontend/src/App.tsx` reached 481 lines and contains all dashboard views.
- 执行: Extract view components without changing behavior.
- 提升: Keep frontend growth reviewable before adding sessions, memory, or worker observability.

## Responsibilities

- Extract reusable task tone helper.
- Extract Overview, Tasks, Queue, Audit, and LLM panels.
- Keep `App.tsx` as state/navigation orchestrator.
- Preserve current API calls and UI behavior.
- Run frontend build.

## Boundaries

- No Go/Python behavior changes.
- No design restyle beyond mechanical component extraction.
- No generated build artifacts committed.

## Acceptance Criteria

- `npm run build` passes.
- `App.tsx` is below 300 lines.
- Extracted files remain below 300 lines each.
- Feature branch receives a new commit.
