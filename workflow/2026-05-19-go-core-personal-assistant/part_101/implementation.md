# Part 101 Implementation

- Added `memories` SQLite schema and `store.MemoryEntry` CRUD/search/stats helpers.
- Added `GET/POST /memory`, `GET /memory/search`, `GET /memory/context`, and `GET /memory/{id}`.
- Added Memory stats to `/status` and a `Memory Core Agent` descriptor in `/agents`.
- Added default `/llm/chat` memory recall for user prompts, plus `include_memory:false` opt-out.
- Added `memory list/add/search/get/context` CLI commands.
- Added frontend Memory navigation, `MemoryPanel`, API client methods, dashboard state/actions, command markers, smoke markers, and render-check coverage.
- Updated start-go-core stale-route handling so managed old Go processes restart when missing `/memory`.

## Verification So Far

```bash
cd go-core && go test ./...
# passed

npm run build
# passed

npm run render-check
# passed

make smoke CHECK_LLM=0 PYTHON=.venv/bin/python
# passed

make workflow-doctor
# passed

git diff --check
# passed

make handoff-check CHECK_LLM=0 PYTHON=.venv/bin/python
# passed
```
