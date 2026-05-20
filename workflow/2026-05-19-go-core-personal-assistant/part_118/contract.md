# Part 118 Contract

## Objective

Simplify repeated frontend settings status-grid layout while preserving current readiness and security behavior.

## Scope

- Add a shared `DashboardStatusGrid` primitive for fixed status-row grid layouts.
- Update LLM, Telegram Bot, S3 Backup Server Agent, and Bitwarden SSH Ops Agent settings cards to use the shared grid.
- Keep status values, tones, readiness calculations, and redaction behavior local to each panel.
- Extend frontend source smoke so the new shared status-grid boundary is directly checked.

## Non-Goals

- No API, route, persistence, Agent, memory, or provider behavior changes.
- No changes to status labels, status values, or readiness calculations.
- No changes to credential handling or page ownership.

## Acceptance

- `cd frontend && npm run build` passes.
- `cd frontend && npm run render-check` passes.
- `make frontend-source-smoke` passes.
- Full no-secret acceptance passes.
- Workflow/final records mention Part 118.
