# Part 97 Contract

## Objective

Split frontend dashboard data orchestration out of `App.tsx` so the app shell stays focused on navigation and page composition.

## Scope

- Create a dashboard state/action hook for API loading and mutations.
- Keep `App.tsx` responsible for tab routing, nav, header, and panel composition.
- Preserve current UI behavior and render markers.
- Update workflow file-size and final handoff records.

## Non-Goals

- Do not change API contracts.
- Do not redesign the UI.
- Do not split individual dashboard panels in this Part.

## Acceptance

- `App.tsx` and the new hook are below 500 lines.
- `npm run build` passes.
- `npm run render-check` passes.
