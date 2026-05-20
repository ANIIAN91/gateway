# Part 80 Task

## Inspect

- Custom Agent Profiles can be created and listed, but there is no way to retire a no-longer-needed profile.
- The Agent Registry should not grow forever as users experiment with profiles such as S3 backup, Bitwarden SSH ops, or future operational agents.
- Built-in Agents represent code-owned capabilities and should not be mutable through the custom profile lifecycle.

## Execute

- Archive only SQLite-backed custom Agent Profiles.
- Hide archived profiles from active `GET /agents` and CLI list output.
- Keep the database row and audit event.
- Surface archive only on custom rows in the Agents UI.

## Improve

- Make the Agent Registry usable over time without adding deletion risk or confusing built-in/runtime Agent ownership.
