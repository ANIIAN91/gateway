# Part 137 Implementation

Implemented a Go CLI structure split.

Changes:
- Added `go-core/cmd/researchops-gateway/agents.go`.
- Moved `agentsCommand` unchanged in behavior from `main.go`.
- Ran `gofmt`.

Result:
- `main.go` is 358 lines.
- `agents.go` is 105 lines.
- Agent CLI list, preview, scan, archived, add, update, archive, and restore behavior stays in one focused file.
