# Part 125 Implementation

- Added `Store.ForgetMemory`, which deletes a memory in a transaction and writes `forget_memory` audit evidence.
- Added `DELETE /memory/{memory_id}` with local-origin protection.
- Added store and server tests for forgetting memory.
- Added frontend `api.forgetMemory`, dashboard hook wiring, and `MemoryPanel` props.
- Added a two-step `Forget` / `Confirm` row control to reduce accidental deletion.
- Added render/source smoke markers for the Forget lifecycle.

## Verification So Far

```bash
cd go-core && go test ./internal/store ./internal/server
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
