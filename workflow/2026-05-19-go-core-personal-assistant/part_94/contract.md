# Part 94 Contract

## Objective

Split the near-limit Agent server test file by responsibility.

## Scope

- Keep built-in Agent Registry runtime/status tests in `agents_test.go`.
- Move custom Agent profile lifecycle, scan, and write-safety tests to `agents_profiles_test.go`.
- Preserve test names, assertions, and helper behavior.
- Update workflow file-size audit and final handoff records.

## Non-Goals

- Do not change production Agent behavior.
- Do not change test coverage semantics.
- Do not refactor server implementation code.

## Acceptance

- `agents_test.go` and `agents_profiles_test.go` are each below 500 lines.
- `go test ./internal/server` passes.
- `go test ./...` passes.
