# Part 122 Implementation

- Added scoped memory search:
  - `/memory/search?q=backup&scope=agent:s3-backup-server`
- Added scoped memory create:
  - `scope:"agent:s3-backup-server"`
  - `kind:"decision"`
  - no credentials or host secrets.
- Added render/source smoke markers for `agent:s3-backup-server`.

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
