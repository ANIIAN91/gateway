# Part 15 Contract

## Name

Operator runbook.

## MAGI Position

- 审视: The system now has Python executor, Go core, frontend, queue worker, and LLM settings, but operational commands are spread across multiple docs.
- 执行: Add a concise runbook for startup, validation, queue operations, and configuration.
- 提升: Make the two-hour acceptance check faster and less dependent on reading the whole repository.

## Responsibilities

- Add a docs runbook for local operation.
- Include Python executor, Go core, frontend, queue, status, and verification commands.
- Keep secrets out of docs.
- Link the runbook from README.
- Update workflow.

## Boundaries

- No code changes.
- No credentials.
- No Docker deployment changes.

## Acceptance Criteria

- Runbook is concise and actionable.
- Feature branch receives a new commit.
