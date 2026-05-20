# Part 94 Implementation

- Created `go-core/internal/server/agents_profiles_test.go` for custom Agent Profile lifecycle, scan, built-in mutation rejection, and Origin safety tests.
- Reduced `go-core/internal/server/agents_test.go` to built-in Agent Registry runtime status tests and the shared `byAgentID` helper.
- Ran `gofmt` on both Go test files.

## Verification So Far

```bash
cd go-core && go test ./internal/server
# passed

cd go-core && go test ./...
# passed

make workflow-doctor
# passed

git diff --check
# passed
```
