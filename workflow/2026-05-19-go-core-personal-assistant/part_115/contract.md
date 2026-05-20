# Part 115 Contract

## Objective

Harden rendered frontend verification for the shared dashboard secret-field primitive.

## Scope

- Add SSR render-check assertions for the shared secret visibility buttons on LLM, Telegram Bot, and Agents/S3 settings pages.
- Keep the existing source-smoke primitive markers from Part 114.
- Preserve all current routes, labels, save payload behavior, and secret redaction boundaries.

## Non-Goals

- No frontend behavior changes.
- No new browser automation framework.
- No changes to config persistence or runtime secret handling.

## Acceptance

- `cd frontend && npm run render-check` passes.
- Full no-secret acceptance passes.
- Workflow/final records mention Part 115.
