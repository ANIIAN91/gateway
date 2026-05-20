# Part 123 Implementation

- Added optional `memory_scope` to `/llm/chat`.
- Updated memory context retrieval to pass an optional scope into `SearchMemories`.
- Kept omitted/blank `memory_scope` as all-scope recall, preserving current default behavior.
- Added a Go regression test for `agent:s3-backup-server` scoped LLM memory recall.
- Extracted `AgentMemoryScopeButtons` / `agentMemoryScopeOptions` into a shared dashboard component.
- Reused the shared control in Memory page and LLM Chat.
- LLM Chat now sends `memory_scope` only when a scope is selected.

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
