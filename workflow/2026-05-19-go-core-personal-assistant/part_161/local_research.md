# Part 161 Local Research

## Findings

- Command page already showed Agent scan curl and `go run` commands.
- README and Runbook also used the same long commands.
- Makefile already centralizes local check and lifecycle flows, so Agent scan should follow the same ergonomic pattern.

## Decision

Add root-level `make agents-preview` and `make agents-scan` that wrap the existing CLI. Keep the original curl and Go commands in docs/Command page as transparent lower-level options.
