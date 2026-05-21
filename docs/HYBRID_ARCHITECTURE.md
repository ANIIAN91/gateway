# Hybrid Architecture

## Direction

ResearchOps Gateway is evolving from a Python-only MVP into a personal always-on assistant with a Go core and Python executor layer.

## Responsibilities

| Layer | Owns | Does not own |
|---|---|---|
| Go gateway core | HTTP API, scheduler, state machine, queue/jobs, audit logs, SQLite access, CLI, Telegram Bot, OpenAI-compatible LLM client, Agent Registry and redacted Agent preflights | Local shell automation internals |
| Python FastAPI executor | Existing automation, AI tools, scripts, policy-checked local checks | New stable gateway state machine |
| React frontend | Status/tasks/queue/audit/LLM/Telegram/Agent/Command control surface | Direct tool execution |
| SQLite | Durable task/job/evidence/audit store | Business logic |

## Go Core Commands

From `go-core/`:

```bash
go test ./...
go run ./cmd/researchops-gateway --db ../data/gateway.sqlite status
go run ./cmd/researchops-gateway --db ../data/gateway.sqlite tasks add "写迁移计划"
go run ./cmd/researchops-gateway --db ../data/gateway.sqlite queue add script '{"name":"backup-check"}'
go run ./cmd/researchops-gateway --db ../data/gateway.sqlite --python-executor-url http://127.0.0.1:8000 queue dispatch
go run ./cmd/researchops-gateway --db ../data/gateway.sqlite --python-executor-url http://127.0.0.1:8000 queue drain 5
go run ./cmd/researchops-gateway --python-executor-url http://127.0.0.1:8000 executor capabilities
go run ./cmd/researchops-gateway --db ../data/gateway.sqlite --queue-worker serve
```

The `status` command and `GET /status` expose database-backed `tasks.by_status`, `queue.by_status`, and `queue.worker`, so operators can inspect pending/running/success/failed jobs and worker settings before enabling autonomous drain behavior.

`GET /agents` exposes redacted Agent descriptors, including non-secret `memory_scope` values such as `agent:s3-backup-server` for Agent-scoped Memory and LLM recall. `POST /agents` persists custom Agent Profiles in SQLite for registry visibility only, `GET /agents/scan` and CLI `agents preview` preview local non-secret JSON profile definitions from `RESEARCHOPS_AGENT_PROFILE_DIR`, `POST /agents/scan` and CLI `agents scan` import those definitions, `POST /agents/{agent_id}` edits descriptor fields, `GET /agents/archived` lists soft-disabled profiles, and `POST /agents/{agent_id}/archive` / `POST /agents/{agent_id}/restore` controls their active lifecycle without deleting rows. LLM, Telegram, and S3 runtime config saves live under `/agent/config/llm`, `/agent/config/telegram`, and `/agent/config/s3`. `GET /status` also includes `llm`, `backup.s3`, and `ops.bitwarden` readiness blocks for global Agent settings such as LLM Runtime, S3 Backup Server, and Bitwarden SSH Ops.

Default HTTP address:

```text
127.0.0.1:18789
```

## Python Executor Commands

```bash
.venv/bin/python -m pytest -q
.venv/bin/python -m researchops_gateway serve --host 127.0.0.1 --port 8000
```

Executor endpoints:

```text
GET  /executor/capabilities
POST /executor/run
```

The Python executor includes read-only backup checks:

- `backup-check` verifies local backup path evidence.
- `s3-backup-check` verifies S3/OSS backup evidence with signed read-only HTTP requests using local environment credentials. It records endpoint host, bucket, prefix/object key, status, and matched keys, not access key material.

Go dispatches pending Python jobs through:

```text
POST /queue/dispatch
POST /queue/drain
GET  /executor/capabilities
```

The automatic queue worker is opt-in:

```bash
export RESEARCHOPS_QUEUE_WORKER_ENABLED=true
export RESEARCHOPS_QUEUE_WORKER_INTERVAL_SECONDS=60
export RESEARCHOPS_QUEUE_WORKER_BATCH_SIZE=5
```

## LLM Configuration

The Go core defaults to an OpenAI-compatible chat completions endpoint:

```bash
export RESEARCHOPS_LLM_PROVIDER="openai-compatible"
export RESEARCHOPS_LLM_BASE_URL="https://code.aniian.com"
export RESEARCHOPS_LLM_API_KEY="..."
export RESEARCHOPS_LLM_MODEL="gpt-5.5"
```

Use `RESEARCHOPS_LLM_PROVIDER="openai-responses"` for OpenAI-compatible `/v1/responses` providers. The same base URL, API key, and model fields are used.

It can also route `/llm/chat` through the local Codex CLI:

```bash
export RESEARCHOPS_LLM_PROVIDER="local-codex"
export RESEARCHOPS_LLM_CODEX_COMMAND="codex"
export RESEARCHOPS_LLM_CODEX_WORKDIR=".."
```

Local Codex chat runs with `codex exec --sandbox read-only --ephemeral`, so the gateway uses Codex as an assistant backend without granting it write access by default.

Tests mock the HTTP endpoint and do not require a live key.

## Telegram

The Go core can run a Telegram long-polling entry point:

```bash
export RESEARCHOPS_TELEGRAM_TOKEN="..."
export RESEARCHOPS_TELEGRAM_CHAT_ID="..."
go run ./cmd/researchops-gateway --db ../data/gateway.sqlite telegram
```

Messages from the configured chat use the LLM chat path by default with the Telegram Interface Agent memory scope (`agent:telegram-interface`). Bot startup registers Telegram slash-command suggestions through `setMyCommands`; `/help` and `/commands` list the same commands in chat. `/status` and `/tasks` return summaries, `/tools` lists executor capabilities, `/task <title>` explicitly creates a task, `/remember <memory>` saves Telegram-scoped memory, `/memory [query]` searches that same scope with IDs, and `/forget <id>` deletes only Telegram-scoped memories.

## Frontend Console

```bash
cd frontend
npm install
npm run dev
```

The console reads from:

```text
VITE_GATEWAY_API_URL=http://127.0.0.1:18789
```

Implemented views:

- Overview
- Agents
- Tasks
- Queue
- Audit
- LLM
- Telegram
- Command

Overview shows Core Gateway Agent. The LLM and Telegram views own their respective settings forms. The Agents view owns registry scanning, custom profile lifecycle, S3 Backup Server Agent config, and Bitwarden SSH Ops readiness. The Command view owns local check command snippets.

## Migration Rule

Move stable infrastructure into Go first. Keep risky execution and script automation in Python until there is a dedicated sandbox and approval model.
