# Part 128 Implementation

- Added full Memory ID display to each Memory row.
- Added a copy-ID icon button using the browser Clipboard API.
- Reused `DashboardInlineStateText` for copied/failed feedback.
- Updated render-check and frontend source smoke markers for the new control.
- Updated review packet wording so API/CLI Forget flows point back to copyable IDs.

## Verification So Far

```bash
cd frontend && npm run build
# passed

cd frontend && npm run render-check
# passed

make frontend-source-smoke PYTHON=.venv/bin/python
# passed

make workflow-doctor
# passed

make acceptance-live CHECK_LLM=0 PYTHON=.venv/bin/python
# passed
```
