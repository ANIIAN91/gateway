# Part 135 Contract

## Goal

Improve the Agent scan empty-directory workflow without changing scanner safety or Agent execution behavior.

## Scope

- Make the Agent File Scan card show an explicit empty state when preview finds no profiles.
- Add a button from that empty state to the existing Commands page where the local Agent profile template lives.
- Extract the small hash-navigation helper used by Agent action buttons.
- Add frontend render/source coverage for the empty scan action.

## Non-Goals

- Do not add custom Agent execution.
- Do not weaken scanner validation or allow credentials in profile files.
- Do not change Agent API response shapes.
- Do not create a new wizard or router.

## Acceptance

- `cd frontend && npm run build` passes.
- `cd frontend && npm run render-check` proves the empty scan state renders.
- `scripts/frontend-source-smoke.py` passes with the updated markers.
- Existing no-secret acceptance remains available.
