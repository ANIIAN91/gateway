# Part 116 Contract

## Objective

Simplify repeated frontend settings-section scaffolding while preserving current save behavior and secret boundaries.

## Scope

- Add a shared `DashboardConfigSection` primitive for the bordered runtime-config area, inline save state, and `Save Config` button.
- Update LLM, Telegram Bot, and S3 Backup Server Agent settings cards to use the shared section.
- Align frontend source smoke with the new split boundary: panels prove they use the shared section, and the primitive proves it owns `Save Config`.

## Non-Goals

- No route, API, payload, or persistence changes.
- No changes to which page owns LLM, Telegram Bot, S3, or Command settings.
- No changes to secret redaction, password masking, or runtime credential handling.

## Acceptance

- `cd frontend && npm run build` passes.
- `cd frontend && npm run render-check` passes.
- `make frontend-source-smoke` passes.
- Full no-secret acceptance passes.
- Workflow/final records mention Part 116.
