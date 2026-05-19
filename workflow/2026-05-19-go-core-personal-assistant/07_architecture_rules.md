# Architecture Rules

## Boundary Rules

- Go core owns stable infrastructure: API, scheduling, state machine, queue, audit logs, SQLite access, CLI, Telegram entry point, and LLM provider client.
- Python owns automation execution: scripts, local checks, AI tools, and legacy FastAPI executor routes.
- Frontend owns presentation only. It cannot execute shell/tool actions directly.
- SQLite is the shared durable contract, but schema changes must remain backward-compatible unless explicitly migrated.

## Dependency Rules

- Go packages may depend inward on `internal/config`, `internal/store`, and service packages.
- Go API and CLI depend on services; services depend on store; store depends on SQLite.
- Go must not import Python code.
- Python may be invoked by Go only through explicit HTTP/CLI/process adapters.
- Frontend talks to HTTP APIs only.

## File Size Rule

Target maximum is 600 lines per source or workflow file. Split by package or responsibility before a file exceeds 500 lines.

## Security Rules

- No secrets committed.
- LLM and Telegram tokens come from env or config.
- Tests mock external HTTP calls.
- High-risk automation remains outside the Go core until a sandbox/approval layer exists.
