# Part 12 Contract

## Name

Frontend aggregate status metrics.

## MAGI Position

- 审视: Go status counts are now database-backed, but the frontend overview still derives queue metrics from the bounded jobs list.
- 执行: Type the status response in the frontend and use aggregate task/queue counts for overview metrics.
- 提升: Align UI observability with server truth instead of whichever list page was loaded.

## Responsibilities

- Add a frontend `StatusPayload` type.
- Type the status API call and App state.
- Use aggregate status counts in `OverviewPanel`.
- Keep fallback behavior for local task/job arrays.
- Verify frontend build.
- Update workflow/docs.

## Boundaries

- No Go behavior changes.
- No schema changes.
- No new frontend dependencies.

## Acceptance Criteria

- Frontend build passes.
- Go/Python tests pass if full verification is run.
- Feature branch receives a new commit.
