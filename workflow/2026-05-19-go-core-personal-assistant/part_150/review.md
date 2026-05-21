# Part 150 Review

## Findings

- The S3 Agent row now points to the S3 config card on Agents instead of sending users to Command.
- The Bitwarden Agent row now points to its local SSH readiness card on Agents.
- LLM render coverage explicitly blocks `Memory Scope` and `Agent Scope` on the LLM page.
- Local Codex 401 guidance now identifies Codex CLI credentials as the likely fix.

## Residual Risk

- The in-page scroll is browser-only and is not exercised by SSR render-check; render-check verifies routing and visible content.

## Verification

- `cd frontend && npm run build`
- `cd frontend && npm run render-check`
