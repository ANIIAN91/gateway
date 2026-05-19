# Part 17 Contract

## Name

Live acceptance smoke record.

## MAGI Position

- 审视: Code and docs are committed, but latest live service state needs an explicit acceptance record after restarting Go core.
- 执行: Record live smoke checks for Go status, executor capabilities, queue drain, LLM, and frontend.
- 提升: Make handoff clearer for the acceptance pass.

## Responsibilities

- Record current live smoke evidence.
- Update global workflow state.
- Update final integration/output evidence.
- Commit the record.

## Boundaries

- No code changes.
- No secrets.
- Do not include API keys in records.

## Acceptance Criteria

- Workflow records mention the live smoke outcomes.
- Feature branch receives a new commit.
