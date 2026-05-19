# Part 07 Contract

## Name

Queue drain and optional worker loop.

## MAGI Position

- 审视: Go can dispatch one pending Python job manually, but there is no batch drain or scheduler-owned worker loop.
- 执行: Add batch drain and an opt-in worker loop for always-on operation.
- 提升: Move from manual dispatch toward controlled autonomous queue consumption.

## Responsibilities

- Add queue batch drain method.
- Add Go API `POST /queue/drain`.
- Add CLI `queue drain [max]`.
- Add opt-in queue worker config and serve-loop startup.
- Add tests for batch drain behavior.
- Update docs and workflow records.

## Boundaries

- Do not enable automatic worker by default.
- Do not require a live Python executor in tests.
- Do not change SQLite schema.
- Do not dispatch non-Python executors.

## Acceptance Criteria

- Go tests pass.
- Python tests pass.
- Frontend build passes if touched.
- Docs explain the opt-in worker.
- Feature branch receives a new commit.
