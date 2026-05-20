# Part 82 Task

## Inspect

- Custom Agent Profiles can be created and archived.
- A typo or capability change currently requires archiving and recreating the profile.
- Built-in Agents must remain code-owned and immutable through the local profile UI.

## Execute

- Add non-secret descriptor update for custom profiles.
- Keep profile updates behind the same local-origin guard as profile create/archive.
- Surface edit controls only for custom Agent rows.
- Preserve the registry-only, no-execution boundary.

## Improve

- Let the Agent Registry act like a durable local registry instead of a one-shot profile list.
