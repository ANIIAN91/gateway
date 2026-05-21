# Part 150 Implementation

## Changes

- `openDashboardHash` now accepts optional section suffixes such as `agents:s3-config` and scrolls to matching `data-dashboard-section` elements.
- `App.tsx` reads the tab portion before `:` so existing hash routing can host section targets.
- `AgentPanel` wraps S3 and Bitwarden cards with section markers and changes their built-in actions to `Open S3 Config` and `Open SSH Status`.
- `api.ts` maps Local Codex unauthorized output to a Codex-specific credential hint.
- `render-check.mjs` verifies the new Agent subroute and that the LLM page does not render Memory Scope or Agent Scope controls.

## Safety

- No backend route, storage schema, or secret persistence behavior changed.
- Custom Agent profiles remain registry-only and non-executing.
- Command page local checks remain available for operators.
