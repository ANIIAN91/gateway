# Part 27 Contract

## Name

Split server tests.

## MAGI Position

- 审视: `go-core/internal/server/server_test.go` is below the limit but has grown to 412 lines and mixes readiness, queue, status, and executor tests.
- 执行: Split queue and status tests into focused files.
- 提升: Keep future server test additions local to their behavior area.

## Responsibilities

- Move queue tests into `queue_test.go`.
- Move status tests into `status_test.go`.
- Keep general API/executor tests in `server_test.go`.
- Run Go tests.
- Update workflow/file-size audit.

## Boundaries

- Test organization only.
- No production behavior changes.

## Acceptance Criteria

- `cd go-core && go test ./...` passes.
- Feature branch receives a new commit.
