# RUNBOOK

## Local Startup

Start the full local stack in the background:

```bash
make local-start PYTHON=.venv/bin/python
make local-status
```

This starts or reuses:

- Python executor: `http://127.0.0.1:8000`
- Go core: `http://127.0.0.1:18789`
- Frontend: `http://127.0.0.1:5173`

Logs and pid files are written under `logs/`.

Stop the background local stack:

```bash
make local-stop
```

`make local-status` reports both readiness and whether each service has a live pid file managed by the local stack scripts. If a service is `*_ready: true` but `*_managed: false`, it was started outside the stack scripts and `make local-stop` will leave it running instead of killing an unknown process.

The local stack starts the Vite frontend with `VITE_GATEWAY_API_URL` set to the current `GO_URL`, so custom Go ports are reflected in the browser API base.

Override local ports through Makefile variables. URLs are derived from the host/port values:

```bash
make local-start PYTHON=.venv/bin/python GO_PORT=18790 PYTHON_EXECUTOR_PORT=18080 FRONTEND_PORT=15174
make local-status GO_PORT=18790 PYTHON_EXECUTOR_PORT=18080 FRONTEND_PORT=15174
make local-stop GO_PORT=18790 PYTHON_EXECUTOR_PORT=18080 FRONTEND_PORT=15174
```

You can still start each service manually. Start the Python executor backend:

```bash
.venv/bin/python -m researchops_gateway serve --host 127.0.0.1 --port 8000
```

Start the Go core:

```bash
cd go-core
go run ./cmd/researchops-gateway --db ../data/gateway.sqlite serve
```

Or start the Go core in the background for local acceptance checks:

```bash
make go-start
tail -f logs/go-core.log
```

Stop the background Go core:

```bash
make go-stop
```

Check Telegram Bot configuration without starting long polling:

```bash
make telegram-check
```

The check is local and redacted. `ready=true` requires a token that looks like `数字:密钥`; `RESEARCHOPS_TELEGRAM_CHAT_ID` is optional but recommended as a chat filter.

Check the slash-command menu currently stored by Telegram:

```bash
make telegram-menu-check
```

This command calls Telegram Bot API `getMyCommands` and returns redacted JSON with `registered_commands`, `expected_commands`, `missing_commands`, and `unexpected_commands`.

Start the Telegram Bot long-polling process in the foreground using the same `.env` loading behavior:

```bash
make telegram-bot
```

Use `make telegram-start` and `make telegram-stop` for the managed background process. `make local-start`, `make local-stop`, and `make local-restart` include the managed Telegram bot when a token is configured.

On startup, the Telegram Bot registers its slash-command menu through Telegram Bot API `setMyCommands`. Telegram command menus are stored by Telegram and can be overwritten by BotFather, another script, or another process using the same token. If the menu disappears, restart the project bot or run `make telegram-menu-sync`, then run `make telegram-menu-check`; check `logs/telegram-bot.log` for `setMyCommands` and `getUpdates` errors. `make local-status` and `make review-status` also print `telegram_bot_log_file` and `telegram_bot_recent_error` for no-reply diagnostics. Telegram clients may also need the chat reopened before cached commands refresh. Telegram memory commands are scoped to `agent:telegram-interface`: `/remember <memory>` saves, `/memory [query]` lists/searches with IDs, and `/forget <id>` deletes only that scope.

In Telegram, normal text is routed to LLM chat with the Telegram Interface Agent memory scope (`agent:telegram-interface`). Use `/help` or `/commands` to list commands, `/llm` to show the current chat backend, `/llm chat`, `/llm responses`, or `/llm codex` to switch OpenAI Chat, OpenAI Responses, or Local Codex from Telegram, `/restart` to queue a restart of all managed local services including Telegram bot, Go core, Python executor, and Web frontend, `/tools` to list executor tools, `/task <title>` when you want to create a task, `/remember <memory>` to save Telegram-scoped memory, and `/memory [query]` to list or search Telegram-scoped memory; `/status`, `/tasks`, and `/today` remain command responses.

Task cleanup is available from the Tasks page delete action or `DELETE /tasks/<task-id>`. The UI renders task states as natural-language labels, while audit logs keep the underlying state-machine values.

Check S3/OSS backup target configuration without making a network request:

```bash
make s3-check
```

The S3 check loads the ignored `.env` file, preserves explicitly exported shell values, and returns only target metadata plus credential-present flags. Configure these values locally when needed:

```bash
RESEARCHOPS_S3_ENDPOINT=
RESEARCHOPS_S3_BUCKET=
RESEARCHOPS_S3_REGION=
RESEARCHOPS_S3_PREFIX=
RESEARCHOPS_S3_ACCESS_KEY_ID=
RESEARCHOPS_S3_SECRET_ACCESS_KEY=
```

The local frontend saves S3/OSS values from the Agent global settings page at `http://127.0.0.1:5173/#agents` under `S3 Backup Server Agent`. The Go core accepts the update at `/agent/config/s3` and keeps `/config/s3` as a compatibility path. It writes `RESEARCHOPS_S3_*` values to the ignored `.env` when the service was started by the project scripts, updates runtime status, and syncs the Python executor for immediate `s3-backup-check` use. Read responses only return non-secret target fields plus credential-present flags.

The frontend `LLM` page saves LLM Runtime Agent config through `/agent/config/llm`; the `Telegram Bot` page saves Telegram Interface Agent config through `/agent/config/telegram`. LLM can use `openai-compatible` for `/v1/chat/completions`, `openai-responses` for `/v1/responses`, or `local-codex`. Telegram can switch the same LLM Runtime Agent provider in chat with `/llm chat`, `/llm responses`, or `/llm codex`; the command updates the running Telegram bot and persists `.env` when `RESEARCHOPS_ENV_FILE` is configured. For local Codex, set provider to `local-codex`, keep `RESEARCHOPS_LLM_CODEX_COMMAND=codex` unless the executable is elsewhere, and keep `RESEARCHOPS_LLM_CODEX_WORKDIR=..` for the repo root from the Go process. Gateway chat invokes `codex exec --sandbox read-only --ephemeral`. LLM base URL and model are returned for editing; API keys and Telegram bot tokens are only reported as configured flags. Overview shows Core Gateway Agent, and the `Command` page centralizes local check commands. After saving LLM settings from the Web console, send `/restart` in Telegram or run `make local-restart PYTHON=.venv/bin/python` so all managed local services pick up the new configuration.

Check the redacted saved view:

```bash
curl -sS http://127.0.0.1:18789/agent/config/s3
```

Check Bitwarden SSH Ops Agent local readiness:

```bash
make bitwarden-check
```

The Bitwarden check loads the ignored `.env` file, preserves explicitly exported shell values, verifies `SSH_AUTH_SOCK` / `RESEARCHOPS_SSH_AUTH_SOCK` points at a local SSH agent socket, and reports `BW_SESSION` only as a configured flag. It does not open SSH connections or query Bitwarden items.

Check the backend-owned Agent Registry:

```bash
curl -sS http://127.0.0.1:18789/agents
curl -sS http://127.0.0.1:18789/agents/archived
```

The registry powers the frontend `Agents` page and should include `core-gateway`, `llm-runtime`, `telegram-interface`, `s3-backup-server`, and `bitwarden-ssh-ops` without credential fields. Each descriptor also exposes a non-secret `memory_scope` such as `agent:telegram-interface` or `agent:s3-backup-server` for Memory, Telegram, and LLM Chat scope controls.

Scan local Agent profile files:

```bash
mkdir -p agents
cat > agents/lab-server-ops.local.json <<'JSON'
{"id":"lab-server-ops","name":"Lab Server Ops","kind":"ops","capability":"ssh maintenance"}
JSON
make agents-preview
make agents-scan
curl -sS http://127.0.0.1:18789/agents/scan
curl -sS -X POST http://127.0.0.1:18789/agents/scan
curl -sS http://127.0.0.1:18789/agents
cd go-core
go run ./cmd/researchops-gateway --db ../data/gateway.sqlite agents preview ../agents
go run ./cmd/researchops-gateway --db ../data/gateway.sqlite agents scan ../agents
```

The scanner reads `*.json` from `RESEARCHOPS_AGENT_PROFILE_DIR`, defaulting to `../agents` for the Go process started from `go-core`. `GET /agents/scan` and CLI `agents preview` are read-only previews and report directory, file count, valid profile count, detected profiles, resulting non-secret `memory_scope` values, and parse errors. The `Scan Agents` button and CLI `agents scan` call the import path, then the frontend reloads `GET /agents` and `GET /agents/archived`. Profile files may only contain `id`, `name`, `kind`, and `capability`; unsupported fields are skipped so credentials do not become Agent Registry data.

Create a local custom Agent Profile without storing secrets:

```bash
curl -sS -X POST http://127.0.0.1:18789/agents \
  -H 'Content-Type: application/json' \
  -d '{"name":"Lab Server Ops","kind":"ops","capability":"ssh maintenance"}'
```

The frontend `Agents` page has the same `Create Agent Profile` form. Custom profiles appear in the Agent Registry with `custom=true`; they do not execute work until a later audited Agent operation is added.

Update a custom Agent Profile's non-secret descriptor fields:

```bash
curl -sS -X POST http://127.0.0.1:18789/agents/custom-<profile-id> \
  -H 'Content-Type: application/json' \
  -d '{"name":"Renamed Ops","kind":"ops","capability":"ssh maintenance updated"}'
```

Archive a custom Agent Profile without deleting its audit trail:

```bash
curl -sS -X POST http://127.0.0.1:18789/agents/custom-<profile-id>/archive \
  -H 'Content-Type: application/json' \
  -d '{"reason":"no longer needed"}'
```

List and restore archived custom Agent Profiles:

```bash
curl -sS http://127.0.0.1:18789/agents/archived
curl -sS -X POST http://127.0.0.1:18789/agents/custom-<profile-id>/restore \
  -H 'Content-Type: application/json' \
  -d '{"reason":"restore archived profile"}'
```

Built-in Agents are not editable, archivable, or restorable. The frontend shows edit/archive/restore actions only for custom profiles.

Start the frontend console:

```bash
cd frontend
npm run dev
```

Default URLs:

- Python executor: `http://127.0.0.1:8000`
- Go core: `http://127.0.0.1:18789`
- Frontend: `http://127.0.0.1:5173`

## Verification

Run the full local verification suite:

```bash
make test-all PYTHON=.venv/bin/python
```

For user acceptance, follow `docs/REVIEW_PACKET.md`.

For a compact acceptance preflight:

```bash
make review-status PYTHON=.venv/bin/python
```

The review status includes Go runtime and local `.env`/shell preflight fields for Telegram, S3 backup configuration, and Bitwarden SSH Ops Agent readiness.

Check Go core readiness and status:

```bash
curl -sS http://127.0.0.1:18789/ready
curl -sS http://127.0.0.1:18789/status
```

Check Python executor capabilities through the Go core:

```bash
curl -sS http://127.0.0.1:18789/executor/capabilities
```

## Queue Operations

Add and dispatch one Python executor job:

```bash
cd go-core
go run ./cmd/researchops-gateway --db ../data/gateway.sqlite queue add backup-check '{}'
go run ./cmd/researchops-gateway --db ../data/gateway.sqlite --python-executor-url http://127.0.0.1:8000 queue dispatch
```

After configuring S3/OSS backup target values in the ignored `.env`, enqueue the read-only S3 evidence check:

```bash
cd go-core
go run ./cmd/researchops-gateway --db ../data/gateway.sqlite queue add s3-backup-check '{"prefix":"daily/"}'
go run ./cmd/researchops-gateway --db ../data/gateway.sqlite --python-executor-url http://127.0.0.1:8000 queue dispatch
```

The frontend `Agents` page saves the local S3 config. The standalone S3 Backup page was removed; enqueue `s3-backup-check` from the CLI or the generic Queue page when evidence inspection is needed.

Drain a batch:

```bash
curl -sS -X POST 'http://127.0.0.1:18789/queue/drain?limit=5'
```

Cancel a pending job without executing it:

```bash
curl -sS -X POST 'http://127.0.0.1:18789/queue/jobs/<job-id>/cancel' \
  -H 'Content-Type: application/json' \
  -d '{"reason":"manual cancel"}'
```

Only `pending` jobs can be canceled. The Queue page exposes the same action for pending rows. Check S3 Backup Server Agent readiness on `/#agents` before enqueuing `s3-backup-check` jobs.

If `limit` is omitted, the Go core uses `RESEARCHOPS_QUEUE_WORKER_BATCH_SIZE`. Explicit oversized limits are capped at 100.

## Optional Worker

The queue worker is disabled by default. Enable it only when the Python executor is reachable:

```bash
export RESEARCHOPS_QUEUE_WORKER_ENABLED=true
export RESEARCHOPS_QUEUE_WORKER_INTERVAL_SECONDS=60
export RESEARCHOPS_QUEUE_WORKER_BATCH_SIZE=5
```

Then start the Go core with `serve`.

## LLM Configuration

The Go core uses OpenAI-compatible chat completions. Set values through environment variables and keep keys out of tracked files:

```bash
export RESEARCHOPS_LLM_BASE_URL=https://code.aniian.com
export RESEARCHOPS_LLM_API_KEY=...
export RESEARCHOPS_LLM_MODEL=gpt-5.5
```

Check local LLM configuration without making a provider request:

```bash
make llm-check
```

`make go-start` also loads the ignored local `.env` file before starting Go core:

```bash
cp .env.example .env
# Fill RESEARCHOPS_LLM_BASE_URL, RESEARCHOPS_LLM_API_KEY, and RESEARCHOPS_LLM_MODEL.
# RESEARCHOPS_DB_PATH is interpreted relative to the repository root when using go-start.
make go-stop
make go-start
```

`OPENAI_API_KEY`, `OPENAI_BASE_URL`, and `OPENAI_MODEL` remain accepted compatibility variables, but the `RESEARCHOPS_LLM_*` names are preferred for this gateway.

Quick check:

```bash
curl -sS -X POST http://127.0.0.1:18789/llm/chat \
  -H 'Content-Type: application/json' \
  -d '{"prompt":"Reply exactly: API_OK"}'

curl -sS -X POST http://127.0.0.1:18789/llm/chat \
  -H 'Content-Type: application/json' \
  -d '{"prompt":"Use S3 backup memory","include_memory":true,"memory_scope":"agent:s3-backup-server"}'
```

## Make Targets

```bash
make test-all PYTHON=.venv/bin/python
make frontend-render-check
make verify PYTHON=.venv/bin/python
make go-status
cd go-core && go run ./cmd/researchops-gateway --db ../data/gateway.sqlite agents list
cd go-core && go run ./cmd/researchops-gateway --db ../data/gateway.sqlite agents scan
cd go-core && go run ./cmd/researchops-gateway --db ../data/gateway.sqlite agents archived
cd go-core && go run ./cmd/researchops-gateway --db ../data/gateway.sqlite agents update <profile-id> "Renamed Ops" ops "ssh maintenance updated"
cd go-core && go run ./cmd/researchops-gateway --db ../data/gateway.sqlite agents archive <profile-id>
cd go-core && go run ./cmd/researchops-gateway --db ../data/gateway.sqlite agents restore <profile-id>
cd go-core && go run ./cmd/researchops-gateway --db ../data/gateway.sqlite memory add preference "Shell style" "Prefer explicit Make targets for local checks." ops
cd go-core && go run ./cmd/researchops-gateway --db ../data/gateway.sqlite memory add --scope agent:s3-backup-server decision "S3 backup owner" "Keep S3 server settings under the S3 Backup Server Agent." agent,s3
cd go-core && go run ./cmd/researchops-gateway --db ../data/gateway.sqlite memory search "Make targets"
cd go-core && go run ./cmd/researchops-gateway --db ../data/gateway.sqlite memory search --scope agent:s3-backup-server --kind decision s3
curl -sS -X DELETE http://127.0.0.1:18789/memory/<memory-id>
cd go-core && go run ./cmd/researchops-gateway --db ../data/gateway.sqlite memory forget <memory-id> "stale recall"
make go-serve
make go-start
make go-stop
make local-start PYTHON=.venv/bin/python
make local-status
make local-stop
make frontend-dev
make python-serve PYTHON=.venv/bin/python
make doctor PYTHON=.venv/bin/python
make secret-scan
make s3-check
make bitwarden-check
make smoke CHECK_LLM=1
make acceptance CHECK_LLM=0 PYTHON=.venv/bin/python
make acceptance-live CHECK_LLM=0 PYTHON=.venv/bin/python
make handoff-check CHECK_LLM=0 PYTHON=.venv/bin/python
make review-status PYTHON=.venv/bin/python
```

Use `make handoff-check` only after committing the current work. It runs live acceptance, prints review status, scans tracked files for secret-like values, and requires a clean worktree.

`make frontend-render-check` uses Vite SSR to render `/`, `/#agents`, `/#llm`, `/#telegram`, `/#commands`, and legacy `#backup` fallback behavior; it confirms settings and local command blocks live on their intended pages.

`make doctor` defaults to `EXPECTED_BRANCH=feature/go-core-personal-assistant`; override it when checking a review branch.

For local service port changes, prefer `GO_PORT`, `PYTHON_EXECUTOR_PORT`, and `FRONTEND_PORT`. `GO_URL`, `PYTHON_EXECUTOR_URL`, and `FRONTEND_URL` are derived from those values by default.

## Docker Scope

Current `docker compose up --build` starts the Python compatibility API / executor container and mounts `./data`. The Go core and frontend are operated with the local commands above until a dedicated container deployment is added.
