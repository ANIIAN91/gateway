# Part 120 Implementation

- Added an `agents` prop to `MemoryPanel`.
- Added `Agent Scope` shortcut buttons that derive `agent:<id>` values from current Agent descriptors.
- Kept the existing free-form Scope and Scope Filter fields for extensibility.
- Shortcut selection updates both create scope and search scope so users can immediately write and search Agent-local memory.
- Added render-check coverage for both the App Memory tab and a direct `MemoryPanel` render with built-in and custom Agent descriptors.
- Extended frontend source smoke to require the Memory Agent scope boundary.

## Verification So Far

```bash
cd frontend && npm run build
# passed

cd frontend && npm run render-check
# passed

make frontend-source-smoke PYTHON=.venv/bin/python
# passed

make acceptance-live CHECK_LLM=0 PYTHON=.venv/bin/python
# passed
```
