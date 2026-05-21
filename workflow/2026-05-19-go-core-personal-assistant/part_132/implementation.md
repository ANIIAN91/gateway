# Part 132 Implementation

- Added `go-core/internal/server/agents_registry.go`.
- Moved `agentRegistry`, custom descriptor construction, built-in Agent descriptor builders, and memory-scope helpers into the new file.
- Kept `agents.go` focused on request routing, preview/scan, and profile lifecycle handlers.
- Updated the file-size audit with the new split line counts.

## Verification So Far

```bash
cd go-core && go test ./internal/server
# passed

make workflow-doctor
# passed

make secret-scan
# secret scan ok

make acceptance-live CHECK_LLM=0 PYTHON=.venv/bin/python
# passed
```
