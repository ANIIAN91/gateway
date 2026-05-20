# Part 104 Implementation

- Added `MemorySearchFilters` to the frontend API client.
- Updated `api.searchMemories` to send optional `scope` and `kind` query parameters.
- Updated `useGatewayDashboard.searchMemories` to pass filter options through.
- Added Memory creation scope input.
- Added Memory search scope/kind filter inputs.
- Extended render-check markers for the new filter controls.

## Verification So Far

```bash
cd frontend && npm run build
# passed

cd frontend && npm run render-check
# passed

make workflow-doctor
# passed

make acceptance-live CHECK_LLM=0 PYTHON=.venv/bin/python
# passed

make secret-scan
# passed

git diff --check
# passed
```
