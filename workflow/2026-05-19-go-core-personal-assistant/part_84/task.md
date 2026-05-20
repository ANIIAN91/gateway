# Part 84 Task

## Inspect

- Part 83 added archived profile API/UI/CLI.
- `make review-status` still only reported active custom profile count.
- Empty archived responses could serialize as `null`, which weakens API shape expectations.

## Execute

- Normalize active and archived profile lists to empty arrays.
- Add archived profile count to review-status.
- Add smoke validation for `/agents/archived`.

## Improve

- Make review handoff reveal archived Agent state without requiring manual curl calls.
