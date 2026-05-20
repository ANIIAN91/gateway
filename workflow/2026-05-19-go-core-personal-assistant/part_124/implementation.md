# Part 124 Implementation

- Added `MemoryScope` / `memory_scope` to `AgentDescriptor`.
- Built-in Agents and custom Agent Profiles now expose `memory_scope:"agent:<descriptor-id>"`.
- Frontend `AgentDescriptor` type includes optional `memory_scope`.
- Shared `agentMemoryScopeOptions` now uses `agent.memory_scope` first, then falls back to `agent:<id>`.
- Smoke and review-status now check/report representative Agent memory scope values.
- Local Go startup now treats missing representative Agent `memory_scope` values as stale core drift and restarts managed Go core.
- Docs now state that `memory_scope` is a non-secret registry field used by Memory and LLM Chat controls.

## Verification So Far

```bash
cd go-core && go test ./internal/server
# passed

cd frontend && npm run build
# passed

cd frontend && npm run render-check
# passed

make frontend-source-smoke PYTHON=.venv/bin/python
# passed

make acceptance-live CHECK_LLM=0 PYTHON=.venv/bin/python
# passed
```
