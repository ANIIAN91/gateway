# Part 39 Contract

## Name

Post-window completion audit.

## MAGI Position

- 审视: The two-hour work window elapsed, so completion must be judged from current evidence rather than elapsed effort.
- 执行: Map every explicit active-objective requirement to concrete artifacts and command output.
- 提升: Decide whether the active goal can be marked complete; do not call completion if any explicit condition lacks evidence.

## Responsibilities

- Restate the active objective as concrete success criteria.
- Build a prompt-to-artifact checklist.
- Inspect current repository, verification, runtime, and workflow evidence.
- Identify missing or weakly verified requirements.
- Avoid proxy-only completion claims.

## Boundaries

- Audit documentation only.
- No product code changes.
- No `update_goal` call unless all criteria are actually met.

## Acceptance Criteria

- Audit states whether the active goal is complete.
- Audit cites current command evidence.
- Missing acceptance is recorded if user acceptance has not occurred.
