# Part 37 Contract

## Name

Pre-acceptance runtime snapshot.

## MAGI Position

- 审视: The implementation is broad enough that the next useful step is an acceptance-oriented evidence snapshot.
- 执行: Re-run verification, smoke, and live status checks.
- 提升: Record current runtime limits clearly before user review.

## Responsibilities

- Capture current branch cleanliness.
- Capture full verification result.
- Capture non-LLM live smoke result.
- Capture current `/status` shape and counts.
- State the LLM live-key requirement without exposing secrets.

## Boundaries

- Workflow and final summary documentation only.
- No code changes.
- No goal completion call before user acceptance.

## Acceptance Criteria

- Snapshot records current commands and results.
- Snapshot states that `CHECK_LLM=1` requires LLM env or ignored `.env` plus Go core restart.
- Snapshot is committed.
