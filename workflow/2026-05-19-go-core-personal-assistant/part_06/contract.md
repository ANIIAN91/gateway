# Part 06 Contract

## Name

Split Go store job persistence.

## MAGI Position

- 审视: `go-core/internal/store/store.go` reached 518 lines after queue dispatch work.
- 执行: Move job persistence types and methods into a dedicated file in the same package.
- 提升: Reduce file-size pressure and keep storage responsibilities reviewable before adding more schema features.

## Responsibilities

- Move `Job` type and job-related store methods into `go-core/internal/store/jobs.go`.
- Preserve public method names and behavior.
- Keep tests green.
- Update file-size audit and workflow summary.

## Boundaries

- No schema changes.
- No API behavior changes.
- No frontend changes.

## Acceptance Criteria

- `go test ./...` passes.
- Python tests still pass.
- `store.go` drops below 500 lines.
- Feature branch receives a new commit.
