# Part 85 Contract

## Goal

Apply the user's UI ownership correction:

- all Local Check Command blocks live on a Command page;
- Telegram Bot Settings live on Telegram Bot;
- LLM Settings live on LLM;
- Core Gateway Agent lives on Overview;
- Agents can be created and scanned;
- standalone S3 Backup page is removed.

## Scope

- Frontend route/navigation and component ownership only.
- Render/smoke checks and docs must match the new page map.
- S3 Backup Server Agent config remains under Agents because it is Agent global settings.

## Non-goals

- No new secret values.
- No dispatching pending S3 jobs.
- No remote SSH or Bitwarden item access.

## Acceptance

- `frontend` build passes.
- Render check proves the new page map and legacy `#backup` fallback.
- Smoke checks source/served markers for Command page and removed S3 Backup page.
- Docs explain custom Agent creation and scan visibility.
