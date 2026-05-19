# Part 13 Contract

## Name

Queue drain limit parsing.

## MAGI Position

- 审视: HTTP queue drain uses the generic limit default as a sentinel, so an explicit `limit=200` is indistinguishable from no limit.
- 执行: Separate absent query limits from explicit limits and make large drain requests cap predictably.
- 提升: Queue operations become less surprising before enabling more autonomous worker behavior.

## Responsibilities

- Fix HTTP `/queue/drain` default limit parsing.
- Keep no-limit drain defaulting to configured worker batch size.
- Make `Queue.Drain` cap oversized batches at the service maximum.
- Add tests for default and explicit large limits.
- Update docs/workflow.

## Boundaries

- No schema changes.
- No frontend change required.
- No executor behavior change.

## Acceptance Criteria

- Go tests pass.
- Full verification is run if practical.
- Feature branch receives a new commit.
