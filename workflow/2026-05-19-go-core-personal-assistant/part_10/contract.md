# Part 10 Contract

## Name

Database-backed status aggregation.

## MAGI Position

- 审视: `/status` now exposes useful queue observability, but counts are derived from bounded list queries.
- 执行: Add direct SQLite aggregate helpers for task and job status counts, then use them in HTTP and CLI status.
- 提升: Keep long-running assistant observability accurate as task/job history grows.

## Responsibilities

- Add store-level status aggregate helpers.
- Use aggregate counts in Go HTTP `/status`.
- Use aggregate counts in CLI `status`.
- Keep queue known status keys stable.
- Add tests for aggregate helpers and status output.
- Update docs/workflow.

## Boundaries

- No schema changes.
- No frontend behavior change required.
- No execution behavior change.

## Acceptance Criteria

- Go tests pass.
- Python tests pass if full verification is run.
- Frontend build passes if full verification is run.
- Feature branch receives a new commit.
