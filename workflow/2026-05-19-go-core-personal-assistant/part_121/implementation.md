# Part 121 Implementation

- Added `Agent Profile Template Command` to the Command page.
- The template writes `agents/lab-server-ops.local.json`, which is ignored by Git.
- The JSON includes only `id`, `name`, `kind`, and `capability`, matching the scanner allowlist.
- The command then runs scan preview, import, and registry readback through the existing API.
- Added render/source smoke markers for the new command title and local JSON filename.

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
