# Part 149 Implementation

## Changes

- `store.go` now focuses on opening/closing the database, initialization, and health checks.
- `tasks.go` owns task types, task CRUD, due task lookup, task row scanning, and task event insertion.
- `audit.go` owns audit types, audit CRUD, audit row scanning, and audit insertion.
- `ids.go` owns ID/time helper functions and the shared scanner interface.
- `schema.go` owns `requiredTables` and the SQLite schema string.

## Safety

- No SQL statement text was intentionally changed.
- No public method signature changed.
- Store package tests pass after the split.
