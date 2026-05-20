# Part 87 Implementation

- Extended `agentscan.Result` with a file count.
- Added `AgentScanPreviewResponse` and `GET /agents/scan` to return directory, file count, valid count, skipped count, errors, and parsed profiles without writing SQLite.
- Kept `POST /agents/scan` as the import path and added file/valid counts to its response.
- Added frontend `Agent File Scan` diagnostics under `/#agents`.
- Updated `make review-status` to print `agent_scan_directory`, `agent_scan_files`, `agent_scan_valid_profiles`, and `agent_scan_errors`.
- Updated smoke to validate the preview response shape without importing local files.
- Updated API/runbook/review docs.

## Verification So Far

```bash
cd go-core && go test ./...
# passed

cd frontend && npm run build
# passed

cd frontend && npm run render-check
# frontend render check ok

make workflow-doctor
# workflow doctor ok

git diff --check
# passed

make local-stop
# stopped the previous managed local stack

make acceptance-live CHECK_LLM=0 PYTHON=.venv/bin/python
# passed; smoke ok

make review-status PYTHON=.venv/bin/python
# printed agent_scan_directory, agent_scan_files, agent_scan_valid_profiles, and agent_scan_errors

make secret-scan
# secret scan ok
```
