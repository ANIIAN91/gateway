# Part 127 Implementation

- Added a small local CLI option parser for Memory commands using Go's `flag` package.
- `memory add --scope SCOPE` creates Agent-scoped memories through the existing store normalization path.
- `memory list/search/context --scope SCOPE --kind KIND` filters existing keyword recall without changing API contracts.
- Existing commands such as `memory add KIND TITLE CONTENT` and `memory search QUERY` remain valid.
- Added CLI tests for scoped add, list, search, and context output.
- Updated Command page and docs with copyable Agent-scoped CLI examples.

## Verification So Far

```bash
cd go-core && go test ./cmd/researchops-gateway ./internal/store ./internal/server
# passed

cd frontend && npm run build
# passed

cd frontend && npm run render-check
# passed

make frontend-source-smoke PYTHON=.venv/bin/python
# passed

make workflow-doctor
# passed

make acceptance-live CHECK_LLM=0 PYTHON=.venv/bin/python
# passed
```
