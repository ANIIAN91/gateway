# Part 132 Summary

Part 132 split Agent Registry construction out of `agents.go`.

Outputs:
- `go-core/internal/server/agents.go` is reduced to route/scan/lifecycle responsibilities.
- `go-core/internal/server/agents_registry.go` owns Registry assembly and Agent descriptor builders.
- The file-size audit now records the split.

This keeps Agent server code more reviewable before adding more Agent types or Registry behavior.
