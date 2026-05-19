# Part 28 Contract

## Name

Post-split verification baseline.

## MAGI Position

- 审视: Server tests were reorganized, so the latest verification baseline should be recorded after the split.
- 执行: Record `make verify` and `make smoke` outcomes.
- 提升: Keep acceptance evidence aligned with the current file structure.

## Responsibilities

- Record offline verify result.
- Record live smoke result.
- Update global/final workflow state.
- Commit the evidence.

## Boundaries

- Workflow documentation only.
- No code changes.
- No secrets.

## Acceptance Criteria

- Workflow records include the latest verify and smoke evidence.
- Feature branch receives a new commit.
