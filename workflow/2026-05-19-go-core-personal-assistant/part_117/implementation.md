# Part 117 Implementation

- Added `DashboardSettingsCard` to `DashboardPrimitives.tsx`.
- Updated these settings cards to use the shared shell:
  - `LLMSettingsCard`
  - `TelegramSettingsCard`
  - `S3BackupAgentSettingsCard`
  - `BitwardenOpsSettingsCard`
- Kept all status computation, save handlers, disabled conditions, and payload construction in the original panel components.
- Updated `scripts/frontend-source-smoke.py` to require:
  - `DashboardSettingsCard` in `DashboardPrimitives.tsx`.
  - `DashboardSettingsCard` in the LLM, Telegram Bot, S3, and Bitwarden settings source marker paths.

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
