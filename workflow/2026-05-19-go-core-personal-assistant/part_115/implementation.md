# Part 115 Implementation

- Extended `frontend/scripts/render-check.mjs` to require these rendered `aria-label` markers:
  - `Show API key` on `/#llm`.
  - `Show bot token` on `/#telegram`.
  - `Show secret access key` on `/#agents`.
- Kept the shared `DashboardSecretField` implementation unchanged.
- Kept source-smoke primitive checks unchanged from Part 114.

## Verification So Far

```bash
cd frontend && npm run render-check
# passed

cd frontend && npm run build
# passed

make frontend-source-smoke PYTHON=.venv/bin/python
# passed after restarting the local stack

make acceptance-live CHECK_LLM=0 PYTHON=.venv/bin/python
# passed

make workflow-doctor
# passed

make secret-scan
# passed

git diff --check
# passed
```
