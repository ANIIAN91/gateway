# Part 136 Contract

## Goal

Keep frontend render-check coverage reviewable before the script crosses the 500-line split target.

## Scope

- Move large SSR fixture payloads out of `frontend/scripts/render-check.mjs`.
- Keep all existing rendered marker assertions.
- Add a focused fixture module owned by render-check.
- Update workflow and file-size evidence.

## Non-Goals

- Do not change frontend runtime components.
- Do not reduce render-check coverage.
- Do not introduce a new test runner.

## Acceptance

- `cd frontend && npm run render-check` passes.
- `render-check.mjs` returns below the file-size watch threshold.
- Workflow doctor passes after documentation updates.
