# Part 11 Contract

## Name

Shared status payload.

## MAGI Position

- 审视: HTTP `/status`, CLI `status`, and Telegram `/status` depend on status construction that can drift as fields are added.
- 执行: Move status payload construction behind an `App` method and let all callers use it.
- 提升: Make future observability additions happen in one place.

## Responsibilities

- Add a typed status payload builder in the server package.
- Use it from HTTP `/status`.
- Use it from CLI and Telegram status paths.
- Preserve current HTTP and CLI JSON fields.
- Add focused tests.
- Update workflow/docs as needed.

## Boundaries

- No schema changes.
- No new runtime behavior.
- No frontend change required.

## Acceptance Criteria

- Go tests pass.
- Full verification is run if touched behavior warrants it.
- Feature branch receives a new commit.
