# Part 127 Summary

Part 127 added CLI Agent-scoped Memory flow.

Outputs:
- `memory add --scope SCOPE` creates scoped memories.
- `memory list/search/context --scope SCOPE --kind KIND` filters local keyword recall.
- CLI tests cover scoped add, list, search, and context.
- Command page and docs now expose copyable Agent-scoped CLI examples.

This improves Agent memory usage from the terminal without changing the Memory API, storage schema, Agent scanner, or credential handling.
