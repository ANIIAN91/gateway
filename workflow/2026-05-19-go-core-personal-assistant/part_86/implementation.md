# Part 86 Implementation

- Added `go-core/internal/agentscan` to read `*.json` files from `RESEARCHOPS_AGENT_PROFILE_DIR`.
- Added `Store.UpsertAgentProfile` so scanned profile files create or update stable `file-*` IDs and restore archived scanned profiles.
- Added `POST /agents/scan` and CLI `agents scan [DIR]`.
- Updated the frontend `Scan Agents` button to call `POST /agents/scan`, report imported/updated/skipped counts, then refresh active and archived Agent data.
- Added `agents/README.md` plus a sample JSON shape and ignored `agents/*.local.json`.
- Updated API docs, runbook, README, acceptance checklist, and review packet.

## Verification So Far

```bash
cd go-core && go test ./...
# passed

cd frontend && npm run build
# passed

cd frontend && npm run render-check
# frontend render check ok

cd go-core && go run ./cmd/researchops-gateway --db <temp-db> --agent-profile-dir <temp-dir> agents scan
# imported 1 temp profile as file-cli-lab

make workflow-doctor
# workflow doctor ok

make local-stop
make acceptance-live CHECK_LLM=0 PYTHON=.venv/bin/python
# smoke ok

curl -fsS -X POST http://127.0.0.1:18789/agents/scan
# returned imported=0, updated=0, skipped=0 for the tracked sample-only agents directory

make review-status PYTHON=.venv/bin/python
# review status printed ready services; user acceptance remains pending

make secret-scan
# secret scan ok

git diff --check
# no output
```
