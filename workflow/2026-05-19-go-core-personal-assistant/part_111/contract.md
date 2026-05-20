# Part 111 Contract

## Objective

Continue the simplification pass by sharing the repeated dashboard secret-input pattern used by LLM, Telegram Bot, and S3 settings.

## Scope

- Add a shared password/visibility-toggle primitive to `DashboardPrimitives.tsx`.
- Replace local secret field visibility state and Eye/EyeOff button markup in LLM, Telegram, and S3 panels.
- Preserve labels, placeholders, password default behavior, `autoComplete="off"`, aria labels, save payloads, and secret redaction boundaries.

## Non-Goals

- No backend configuration changes.
- No changes to stored `.env` keys or API response shapes.
- No visual redesign beyond removing duplicate local markup.

## Acceptance

- Frontend build and render-check pass.
- Frontend source smoke still finds LLM, Telegram, and S3 settings markers.
- Full no-secret acceptance passes.
- Workflow/final records mention Part 111.
