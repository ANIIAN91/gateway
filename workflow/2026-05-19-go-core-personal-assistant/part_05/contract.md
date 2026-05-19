# Part 05 Contract

## Name

Executor capabilities bridge.

## MAGI Position

- 审视: Dispatch works, but Go API/frontend cannot inspect Python executor capabilities.
- 执行: Proxy executor capabilities through Go and use them in the frontend queue form.
- 提升: Reduce invalid job types and make executor integration more observable.

## Responsibilities

- Add Go executor client method for `GET /executor/capabilities`.
- Add Go API endpoint `GET /executor/capabilities`.
- Add CLI command to print capabilities.
- Update frontend Queue panel to load and select known job types.
- Add tests with mocked Python executor.
- Update docs and workflow records.

## Boundaries

- Do not require live Python executor in automated tests.
- Do not hard-code current Python capabilities in the Go core.
- Do not remove manual job type input entirely; fallback remains useful.

## Acceptance Criteria

- Go tests pass.
- Python tests pass.
- Frontend build passes.
- Live Go API can return capabilities from the local Python executor.
- Feature branch receives a new commit.
