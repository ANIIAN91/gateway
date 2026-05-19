# Part 16 Contract

## Name

Docker scope clarification.

## MAGI Position

- 审视: Docker Compose currently starts the Python compatibility API, while the evolved primary Go core is run locally by Go commands.
- 执行: Clarify Docker scope in README and runbook.
- 提升: Avoid acceptance confusion caused by starting the wrong runtime surface.

## Responsibilities

- Update README Docker section.
- Add Docker scope note to runbook.
- Update workflow.
- Commit the clarification.

## Boundaries

- No Docker behavior changes.
- No code changes.
- No credentials.

## Acceptance Criteria

- Docs state current Docker Compose scope accurately.
- Feature branch receives a new commit.
