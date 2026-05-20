# Part 119 Contract

## Objective

Improve Agent Registry usage flow by giving built-in Agents direct UI entry points while preserving custom Agent safety boundaries.

## Scope

- Add non-executing action buttons for built-in Agent rows:
  - Memory Core Agent opens the Memory page.
  - LLM Runtime Agent opens the LLM page.
  - Telegram Interface Agent opens the Telegram Bot page.
  - S3 Backup Server Agent and Bitwarden SSH Ops Agent open the Command page for local checks.
- Keep custom Agent Profiles registry-only: no work route, no command execution, no generated action button.
- Render-check and source-smoke must cover the new Agent usage entry points.

## Non-Goals

- No backend Agent execution framework.
- No changes to Agent profile schema, scanner security, or allowed JSON fields.
- No changes to memory storage, provider calls, credentials, or command execution.

## Acceptance

- `cd frontend && npm run build` passes.
- `cd frontend && npm run render-check` passes and sees the new Agent entry points.
- `make frontend-source-smoke` passes.
- Full no-secret acceptance passes.
- Workflow/final records mention Part 119.
