# Part 131 Implementation

- Added `memory_scope` to `AgentScanProfile`.
- `PreviewAgentProfiles` now computes the scope that the custom Agent descriptor will expose after import.
- CLI `agents preview` inherits the same JSON field because it uses `PreviewAgentProfiles`.
- The Agents page scan card renders copyable preview memory scopes through `DashboardCopyValue`.
- Docs and tests now describe/check the read-only preview memory scope.

## Verification So Far

```bash
cd go-core && go test ./cmd/researchops-gateway ./internal/server
# passed

cd frontend && npm run render-check
# passed

cd frontend && npm run build
# passed

make frontend-source-smoke PYTHON=.venv/bin/python
# passed

make workflow-doctor
# passed

make secret-scan
# secret scan ok

make acceptance-live CHECK_LLM=0 PYTHON=.venv/bin/python
# passed
```
