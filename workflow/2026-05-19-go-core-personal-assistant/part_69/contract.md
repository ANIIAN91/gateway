# Part 69 Contract

## Objective

Add a rendered frontend check that proves the Overview and Telegram routes actually render the Telegram Bot settings surface.

## Scope

- Add a no-new-dependency frontend render check using the existing Vite and React stack.
- Cover root Overview plus `#telegram` and `?tab=telegram` entry points.
- Wire the check into the normal frontend/test-all verification path.
- Update acceptance and workflow evidence.

## Out Of Scope

- Browser token storage.
- Live Telegram network validation.
- A full browser automation dependency.

## Acceptance

- `npm run render-check` passes in `frontend/`.
- `make test-frontend` runs build plus rendered UI assertions.
- `make acceptance-live CHECK_LLM=0 PYTHON=.venv/bin/python` passes.
