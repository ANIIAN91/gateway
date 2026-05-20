# Part 88 Implementation

- Updated `AgentFileScanCard` to show total files, detected profile count, profile name, kind/capability, and source file path from `scanPreview.profiles`.
- Kept all data sourced from the existing `GET /agents/scan` preview response.
- Extended `frontend/scripts/render-check.mjs` to render a preview profile and assert the profile name and source filename appear.

## Verification So Far

```bash
cd frontend && npm run build
# passed

cd frontend && npm run render-check
# frontend render check ok

make workflow-doctor
# workflow doctor ok

git diff --check
# passed

make acceptance-live CHECK_LLM=0 PYTHON=.venv/bin/python
# passed; smoke ok

make review-status PYTHON=.venv/bin/python
# printed current Agent scan diagnostics

make secret-scan
# secret scan ok
```
