# Part 89 Implementation

- Added `researchops-gateway agents preview [DIR]` to the CLI usage and `agentsCommand`.
- Added a CLI test that writes a temporary profile file, runs `agents preview`, then verifies `agents list` remains empty against the same SQLite DB.
- Updated the Command page Agent Scan Command to include `/agents/scan`, `agents preview`, and `agents scan`.
- Updated docs to distinguish read-only preview commands from importing scan commands.

## Verification So Far

```bash
cd go-core && go test ./cmd/researchops-gateway
# passed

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

make acceptance-live CHECK_LLM=0 PYTHON=.venv/bin/python
# passed; smoke ok

make review-status PYTHON=.venv/bin/python
# printed current handoff status and Agent scan diagnostics

make secret-scan
# secret scan ok
```
