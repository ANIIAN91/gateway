# Part 139 Contract

## Goal

Make Telegram default conversation behave like normal chat instead of silently creating tasks.

## Scope

- Route plain Telegram text through the shared LLM chat path.
- Keep `/status`, `/tasks`, and `/today` command behavior.
- Make task creation explicit through `/task <title>`.
- Add regression tests proving plain Telegram chat does not create tasks.
- Update Telegram behavior documentation.

## Non-Goals

- Do not change Telegram token or chat ID persistence.
- Do not add Telegram process supervision in this Part.
- Do not change task APIs or LLM provider configuration.

## Acceptance

- `cd go-core && go test ./cmd/researchops-gateway ./internal/server` passes.
- Telegram docs describe `/task <title>` and normal text chat behavior.
- Workflow doctor passes after governance updates.
