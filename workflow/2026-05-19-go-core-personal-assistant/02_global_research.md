# Global Research

## Local Repository Findings

- The existing code is a Python FastAPI/CLI/Telegram/SQLite MVP.
- Existing tests pass under `.venv/bin/python -m pytest -q`.
- There was no Git repository at the start of this round; a baseline commit was created on `main`.
- The current branch is `feature/go-core-personal-assistant`.
- No Go core or React frontend existed before this round.

## External Evidence

Smart Search commands used:

```bash
smart-search doctor --format json
smart-search exa-search "OpenClaw GitHub personal AI assistant" --num-results 5 --include-highlights --format json
smart-search exa-search "OpenClaw personal AI assistant open source architecture" --num-results 5 --include-highlights --include-text --format json
```

Evidence summary:

- GitHub discovery identifies OpenClaw as a personal AI assistant with a local-first gateway, multi-channel inputs, CLI, sessions, cron, webhooks, Control UI, Canvas host, and tool/model runtime.
- Public architecture discussion describes a gateway control plane, channel adapters, session queues, model provider integration, tool execution boundaries, and persistent memory.

## Design Translation For This Repository

- Gateway control plane becomes a Go HTTP API plus CLI.
- Channel adapter scope is CLI and Telegram Bot first.
- Session/state/queue/audit maps to SQLite-backed Go services.
- Agent/model provider layer starts as an OpenAI-compatible chat client.
- Python remains where execution risk belongs: local automation, AI tools, scripts, and existing FastAPI routes.
- React frontend consumes Go API and does not execute tools directly.
