# API

## Health

Go core:

```http
GET /health
GET /ready
GET /status
```

`GET /status` includes database-backed task counts, queue counts by status, and queue worker settings:

```json
{
  "ok": true,
  "config": {
    "name": "ResearchOps Go Gateway",
    "timezone": "Asia/Shanghai",
    "llm_provider": "openai-compatible",
    "llm_model": "gpt-5.5",
    "python_executor_url": "http://127.0.0.1:8000"
  },
  "tasks": {"total": 2, "by_status": {"waiting_confirm": 2}},
  "queue": {
    "total": 3,
    "by_status": {"pending": 1, "running": 0, "success": 1, "failed": 1, "canceled": 0},
    "worker": {"enabled": false, "interval_seconds": 60, "batch_size": 5}
  },
  "llm": {
    "provider": "openai-compatible",
    "base_url_configured": true,
    "base_url_host": "code.aniian.com",
    "api_key_configured": false,
    "model_configured": true,
    "model": "gpt-5.5",
    "ready": false
  },
  "telegram": {"bot_token_configured": false, "chat_id_configured": false},
  "backup": {
    "s3": {
      "endpoint_configured": false,
      "endpoint_host": "",
      "bucket_configured": false,
      "access_key_id_configured": false,
      "secret_access_key_configured": false,
      "ready": false
    }
  },
  "ops": {
    "bitwarden": {
      "ssh_auth_sock_configured": false,
      "ssh_auth_sock_exists": false,
      "ssh_auth_sock_is_socket": false,
      "bw_session_configured": false,
      "bw_cli_available": false,
      "ready": false
    }
  }
}
```

Python FastAPI compatibility backend:

```http
GET /health
```

轻量活性检查，只表示 API 进程可响应。

```http
GET /ready
```

Readiness 检查会验证 SQLite 连接和核心表是否可用。健康时返回 200；不健康时返回 503，响应体包含失败的检查项。

## Command

```http
POST /commands
Content-Type: application/json

{"text":"今日任务"}
```

## Tasks

```http
POST /tasks
{"text":"添加任务：5月25日信用卡还款，没确认就一直提醒"}
```

```http
GET /tasks
GET /tasks/today
DELETE /tasks/{task_id}
POST /tasks/done
{"query":"信用卡还款"}
```

## Evidence / Audit

```http
GET /evidences
GET /audit
GET /tasks/{task_id}/events
```

Go core also exposes:

```http
GET /audit
GET /agents
GET /agents/archived
GET /agents/scan
POST /agents/scan
POST /agents
{"name":"Lab Server Ops","kind":"ops","capability":"ssh maintenance"}
POST /agents/{agent_id}
{"name":"Renamed Ops","kind":"ops","capability":"ssh maintenance updated"}
POST /agents/{agent_id}/archive
{"reason":"no longer needed"}
POST /agents/{agent_id}/restore
{"reason":"restore archived profile"}
GET /agent/config/llm
POST /agent/config/llm
{"provider":"openai-compatible","base_url":"https://code.aniian.com","model":"gpt-5.5","api_key":"..."}
{"provider":"openai-responses","base_url":"https://api.openai.com/v1","model":"gpt-5.5","api_key":"..."}
{"provider":"local-codex","codex_command":"codex","codex_workdir":"..","model":""}
GET /agent/config/telegram
POST /agent/config/telegram
{"bot_token":"123456:ABC...","chat_id":"999"}
GET /queue/jobs
POST /queue/jobs
{"job_type":"script","executor":"python","input":"{}"}
POST /queue/jobs/{job_id}/cancel
{"reason":"manual cancel"}
POST /queue/dispatch
POST /queue/drain
GET /executor/capabilities
POST /scheduler/scan
GET /memory
GET /memory/search?q=s3
GET /memory/context?q=s3&scope=agent:s3-backup-server&kind=decision
GET /memory/{memory_id}
DELETE /memory/{memory_id}
POST /memory
{"kind":"preference","title":"Shell style","content":"Prefer explicit Make targets for local checks.","tags":["ops"]}
POST /llm/chat
{"prompt":"summarize today's tasks","include_memory":true,"memory_scope":"agent:s3-backup-server"}
GET /agent/config/s3
POST /agent/config/s3
{"endpoint":"https://s3.example.com","bucket":"researchops-backups","region":"","prefix":"daily/"}
```

`POST /queue/jobs/{job_id}/cancel` only cancels jobs that are still `pending`; non-pending jobs return a conflict. `POST /queue/drain` uses `RESEARCHOPS_QUEUE_WORKER_BATCH_SIZE` when no `limit` query parameter is supplied. Explicit limits are honored up to the service cap of 100 jobs per request.

`DELETE /tasks/{task_id}` removes a task from the active task list and records `delete_task` audit evidence. It is intended for manual cleanup of duplicate or unwanted tasks.

Browser preflight responses allow `GET`, `POST`, `DELETE`, and `OPTIONS` so the Web console can delete tasks and memories through the Go core API from the local Vite origin.

The Web console distinguishes HTTP error responses from network failures. If `fetch` fails before Go core returns a response, the UI reports the target Gateway URL and browser detail so CORS, service readiness, and port mismatches are easier to diagnose.

`/agent/config/s3` is the canonical local Agent settings path for the S3 Backup Server Agent. `/config/s3` remains available for compatibility. Read responses return endpoint, bucket, region, prefix, and readiness flags only; access key values and secret access keys are not returned.

`/agent/config/llm` and `/agent/config/telegram` are the canonical local Agent settings paths for LLM Runtime Agent and Telegram Interface Agent. They write ignored `.env` values when `RESEARCHOPS_ENV_FILE` is configured and update Go runtime status. LLM provider can be `openai-compatible` for `/v1/chat/completions`, `openai-responses` for `/v1/responses`, or `local-codex`; local Codex uses `codex exec --sandbox read-only --ephemeral` and requires the configured Codex command to be available on PATH or as an absolute executable. Telegram `/llm` shows the active provider, and `/llm chat`, `/llm responses`, and `/llm codex` switch the Telegram bot's in-process LLM Runtime Agent to OpenAI Chat, OpenAI Responses, or Local Codex while persisting `.env` when configured. In `local-codex` mode, status reports API key and base URL as not configured because they are not required for that provider, and the Web settings save path omits remote API key/base URL fields. Remote LLM HTTP failures include the upstream error message or detail field when the provider returns one, instead of reducing every 401 to a generic API-key warning. Read responses never return API keys or bot tokens. The Telegram long-polling process registers slash commands with Telegram Bot API `setMyCommands` at startup; command menus are not inferred from message handlers and can be overwritten by BotFather or any other process using the same token. CLI `telegram commands` / `make telegram-menu-check` calls `getMyCommands` and reports the registered, expected, missing, and unexpected commands without returning the bot token.

`GET /agents` returns a redacted Agent Registry used by the frontend:

```json
{
  "agents": [
    {"id": "core-gateway", "name": "Core Gateway Agent", "status": "Active", "ready": true},
    {"id": "memory-core", "name": "Memory Core Agent", "work_route": "/memory", "memory_scope": "agent:memory-core", "capability": "memory_search / memory_get"},
    {"id": "llm-runtime", "name": "LLM Runtime Agent", "config_route": "/agent/config/llm", "memory_scope": "agent:llm-runtime"},
    {"id": "telegram-interface", "name": "Telegram Interface Agent", "config_route": "/agent/config/telegram", "memory_scope": "agent:telegram-interface"},
    {"id": "s3-backup-server", "name": "S3 Backup Server Agent", "config_route": "/agent/config/s3", "job_type": "s3-backup-check"},
    {"id": "bitwarden-ssh-ops", "name": "Bitwarden SSH Ops Agent", "capability": "ssh operations preflight", "status": "Needs SSH_AUTH_SOCK", "planned": true}
  ]
}
```

`POST /agents` creates a local custom Agent Profile. `GET /agents/scan` and CLI `agents preview [DIR]` preview non-secret `*.json` Agent profile definitions from `RESEARCHOPS_AGENT_PROFILE_DIR` without writing SQLite; preview profiles include the resulting non-secret `memory_scope` they will have after import. `POST /agents/scan` and CLI `agents scan [DIR]` import the same definitions. The default scan dir is `../agents` when running from `go-core`. Scanner files may only contain `id`, `name`, `kind`, and `capability`; unsupported fields are skipped. `POST /agents/{agent_id}` updates a custom profile's non-secret descriptor fields. `GET /agents/archived` lists archived custom profiles. `POST /agents/{agent_id}/archive` disables a custom profile without deleting its database row, and `POST /agents/{agent_id}/restore` makes an archived profile active again. Built-in Agents cannot be edited, archived, or restored. Custom profiles are registry entries only: they are persisted in SQLite, returned with `custom: true`, and do not create work routes or execute operations.

The registry includes only descriptors, readiness flags, routes, job types, and non-secret `memory_scope` values used by Memory and LLM Chat controls. It does not return provider keys, Telegram tokens, S3 access key IDs, S3 secret keys, or Bitwarden session values.

`/memory` is the local durable memory API inspired by OpenClaw's memory layer. Memory entries are persisted in SQLite with scope, kind, title, content, tags, and source fields. `GET /memory/search` performs local keyword recall, `GET /memory/context` returns a bounded context string plus matching memories, and both endpoints accept optional `scope` and `kind` filters. `/llm/chat` includes relevant memory by default when a user prompt is present. Set `include_memory:false` in the chat request to disable recall for a specific call. API callers can still set `memory_scope` to values such as `global` or `agent:s3-backup-server` to restrict recall, but the Web LLM page intentionally keeps ordinary chat simple and does not expose that Agent/Memory detail. Telegram ordinary chat always uses `agent:telegram-interface` so unrelated Agent memories do not bleed into the Telegram Interface Agent; `/remember <memory>` explicitly writes that scope, `/memory [query]` searches only that scope and shows IDs, and `/forget <id>` deletes only that scope. CLI `memory add/list/search/context` accepts `--scope`, and list/search/context also accept `--kind`, so terminal workflows can use the same Agent-scoped recall paths. `DELETE /memory/{memory_id}` or CLI `memory forget ID [REASON]` removes a stale local memory and writes `forget_memory` audit evidence. The Memory Core Agent descriptor exposes `/memory` as its work route; it has no provider secrets and no remote execution capability.

## Python Executor Backend

Python FastAPI remains the automation/tool backend. It runs controlled local executor capabilities and records resulting tasks, jobs, evidence, and audit logs.

```http
GET /executor/capabilities
POST /executor/run
{"job_type":"backup-check","input":{"path":"data/backups"}}
{"job_type":"s3-backup-check","input":{"prefix":"daily/"}}
```

Supported `job_type` values:

- `daily-checkin`
- `backup-check`
- `s3-backup-check`
- `server-health-check`
- `project-review`

## Plan / Review

```http
GET /plan/morning
GET /review/evening
```
