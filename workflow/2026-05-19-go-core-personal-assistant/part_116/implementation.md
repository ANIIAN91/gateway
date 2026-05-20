# Part 116 Implementation

- Added `DashboardConfigSection` to `DashboardPrimitives.tsx`.
- Moved the shared bordered config section, inline save-state text, Save icon, and `Save Config` button into that primitive.
- Updated these panels to pass their existing title, save state, disabled condition, and save handler into the shared section:
  - `LLMPanel.tsx`
  - `TelegramPanel.tsx`
  - `S3AgentSettingsCard.tsx`
- Updated `scripts/frontend-source-smoke.py` so panel checks follow the new boundary:
  - Panels must reference `DashboardConfigSection`.
  - `DashboardPrimitives.tsx` must own `DashboardConfigSection` and `Save Config`.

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

make workflow-doctor
# passed

make secret-scan
# passed

git diff --check
# passed
```
