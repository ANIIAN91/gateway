# Part 149 Task

## Inspect

`go-core/internal/store/store.go` was 472 lines and still mixed DB lifecycle, health checks, task instance behavior, audit behavior, schema, and helper utilities.

## Execute

- Keep Store lifecycle and health checks in `store.go`.
- Extract task CRUD/due scanning/event helpers to `tasks.go`.
- Extract audit CRUD and insert helper to `audit.go`.
- Extract `Now`, `NewID`, and scanner interface to `ids.go`.
- Extract SQL schema and required tables to `schema.go`.

## Improve

The store package now has clearer ownership boundaries, making future task, audit, and schema work lower-risk.
