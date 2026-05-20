# Part 117 Contract

## Objective

Simplify repeated frontend settings-card header scaffolding while preserving page ownership and runtime behavior.

## Scope

- Add a shared `DashboardSettingsCard` primitive for the common settings-card shell, title, status badge, and content grid.
- Update LLM, Telegram Bot, S3 Backup Server Agent, and Bitwarden SSH Ops Agent settings cards to use the shared shell.
- Keep per-panel readiness calculations, status rows, save handlers, disabled states, and secret handling unchanged.
- Extend frontend source smoke so the new shared settings-card boundary is directly checked.

## Non-Goals

- No API, route, persistence, queue, Agent, or memory behavior changes.
- No changes to which page owns settings or local commands.
- No changes to credential redaction or live provider checks.

## Acceptance

- `cd frontend && npm run build` passes.
- `cd frontend && npm run render-check` passes.
- `make frontend-source-smoke` passes.
- Full no-secret acceptance passes.
- Workflow/final records mention Part 117.
