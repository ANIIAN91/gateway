# Part 09 Contract

## Name

Queue and worker observability.

## MAGI Position

- 审视: Queue drain and worker controls exist, but `/status` only reports queue total.
- 执行: Add queue status distribution and worker config to status output and frontend metrics.
- 提升: Make always-on behavior easier to inspect before enabling more autonomous execution.

## Responsibilities

- Add queue status breakdown in Go `/status` and CLI status.
- Include queue worker enabled/interval/batch settings in status.
- Update frontend overview metrics to show pending/running/failed queue counts.
- Add tests for status shape.
- Update docs/workflow.

## Boundaries

- No schema changes.
- No new execution behavior.
- No live credentials needed.

## Acceptance Criteria

- Go tests pass.
- Frontend build passes.
- Python tests pass if backend untouched verification is run.
- Feature branch receives a new commit.
