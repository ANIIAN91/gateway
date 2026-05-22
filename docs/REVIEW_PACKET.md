# REVIEW PACKET

## Current State

- Branch: `feature/go-core-personal-assistant`
- Primary acceptance command: `make acceptance-live CHECK_LLM=0 PYTHON=.venv/bin/python`
- Go core: `http://127.0.0.1:18789`
- Python executor: `http://127.0.0.1:8000`
- Frontend: `http://127.0.0.1:5173`

## What To Run

Run the no-secret live acceptance path:

```bash
make acceptance-live CHECK_LLM=0 PYTHON=.venv/bin/python
```

This starts or reuses the local Go core, Python executor, and frontend, then runs the no-secret acceptance checks.

If you prefer separate steps:

```bash
make local-start PYTHON=.venv/bin/python
make acceptance CHECK_LLM=0 PYTHON=.venv/bin/python
```

Check local stack state:

```bash
make local-status
```

For a final handoff check after all work is committed:

```bash
make handoff-check CHECK_LLM=0 PYTHON=.venv/bin/python
```

This runs the live acceptance path, prints review status, runs the tracked secret scan, and requires a clean worktree.

If a service is ready but shows `*_managed: false`, it was started outside the local stack scripts. That is acceptable for smoke checks, but `make local-stop` will leave it running.

This runs:

- `make doctor`
- tracked secret scan for LLM/OpenAI keys, Telegram bot token shapes, and S3 secret key shapes
- workflow integrity checks for Part continuity, required handoff files, and file-size governance
- Python tests
- Go tests
- frontend production build
- frontend rendered UI check for `/`, `/#agents`, `?tab=agents`, `/#llm`, `/#telegram`, `/#commands`, and legacy `#backup` fallback behavior
- live smoke against Go core, Python executor, and frontend
- invalid LLM input smoke that does not require provider credentials
- clean worktree check when using `make handoff-check`

Check live status:

```bash
make review-status PYTHON=.venv/bin/python
curl -sS http://127.0.0.1:18789/status
```

Expected high-level state:

- `ok=true`
- `go_config_python_executor_url` matches the Python executor URL you expect
- `go_config_python_executor_matches_expected=true`
- queue has no unexpected running/failed jobs; inspect any pending jobs before dispatching
- stale `pending` jobs can be canceled from the Queue page or `POST /queue/jobs/{job_id}/cancel`
- queue worker is disabled unless explicitly enabled
- Telegram status shows whether bot token and chat filter are configured
- `telegram_local_ready` shows the `.env`/shell Telegram preflight result
- `telegram_next_step` appears when the token is missing or malformed
- `make telegram-check` shows a redacted local Telegram config preflight after loading `.env`
- `llm_local_ready` shows the `.env`/shell LLM preflight result without printing the API key
- `llm_local_provider` / `llm_runtime_provider` show whether LLM is using `openai-compatible`, `openai-responses`, or `local-codex`
- Telegram `/llm` shows the active provider, and `/llm chat`, `/llm responses`, or `/llm codex` switch OpenAI Chat, OpenAI Responses, or Local Codex from chat without returning secrets
- `llm_local_codex_available` / `llm_runtime_codex_available` show whether the configured local Codex command is available without running a chat
- `llm_runtime_ready` shows the running Go core LLM readiness from `/status.llm` without printing the API key
- `s3_local_ready` shows the `.env`/shell S3 preflight result without printing the secret key
- `s3_next_step` appears when the S3 target or credential pair is missing
- `bitwarden_local_ready` shows the `.env`/shell Bitwarden SSH Agent preflight result without printing `BW_SESSION`
- `bitwarden_next_step` appears when `SSH_AUTH_SOCK` / `RESEARCHOPS_SSH_AUTH_SOCK` is missing or not a socket
- `GET /agents` returns the backend-owned Agent Registry, including `s3-backup-server` with `config_route=/agent/config/s3`, non-secret `memory_scope=agent:s3-backup-server`, and `bitwarden-ssh-ops` with `ssh operations preflight`
- Custom Agent Profiles created through `POST /agents` or the frontend appear in `GET /agents` with `custom=true`
- The Agents page shows copyable Agent `memory_scope` values so custom and built-in Agents can be used directly from Memory, LLM, API, and CLI flows
- `make agents-preview` and `make agents-scan` wrap the common CLI preview/import flow from the repository root
- `GET /agents/scan` and CLI `agents preview` preview local non-secret `*.json` profile files from `RESEARCHOPS_AGENT_PROFILE_DIR` without importing them, and the Web preview shows the resulting copyable `memory_scope`
- `make smoke` also creates a temporary non-secret Agent profile fixture and asserts CLI `agents preview` returns `agent:custom-file-lab-server-ops`, so memory-scope preview coverage does not depend on existing local Agent files
- `POST /agents/scan` and CLI `agents scan` import local non-secret profile files from the same directory
- The frontend `Scan Agents` button calls `POST /agents/scan`, then refreshes `GET /agents` and `GET /agents/archived`
- `make review-status` prints `agent_scan_directory`, `agent_scan_files`, `agent_scan_valid_profiles`, `agent_scan_memory_scopes`, `agent_scan_first_memory_scope`, and `agent_scan_errors`
- Custom Agent Profiles can be edited through `POST /agents/{id}`, CLI `agents update`, or the frontend edit action; built-in Agents are not editable
- Custom Agent Profiles can be archived through `POST /agents/{id}/archive`, CLI `agents archive`, or the frontend archive action; built-in Agents are not archivable
- Archived custom Agent Profiles can be listed through `GET /agents/archived` and restored through `POST /agents/{id}/restore`, CLI `agents restore`, or the frontend restore action
- `GET /agents` returns config routes for LLM, Telegram, and S3 global Agent settings
- `make review-status` prints `agents_total`, `agent_custom_profiles`, `agent_archived_profiles`, `agent_llm_config_route`, `agent_telegram_config_route`, `agent_s3_status`, `agent_s3_config_route`, and `agent_bitwarden_status`
- The Tasks page can delete unwanted tasks, and task states are rendered as natural-language labels instead of raw state-machine codes
- Frontend API errors unwrap backend `{"error":"..."}` responses and show user-readable LLM credential guidance for 401 provider failures
- CLI memory commands can create, list, search, and format context for Agent-scoped memories through `--scope`, with `--kind` filters on list/search/context
- The Memory page shows a copyable memory ID for API/CLI use, and stale local memories can be removed through `DELETE /memory/{memory_id}`, CLI `memory forget ID [REASON]`, or the two-step Forget control, with `forget_memory` audit evidence
- `GET /agent/config/s3` returns only non-secret S3 target fields and credential-present booleans; `/config/s3` remains a compatibility path
- `s3-backup-check` appears in executor capabilities after the Python executor is running
- `final_user_acceptance_state=pending` remains expected until you explicitly accept the project

## Optional LLM Provider Acceptance

The current background Go core may not have provider credentials loaded. To test a real OpenAI-compatible provider call, add values to the ignored local `.env` or export them in the shell:

```bash
RESEARCHOPS_LLM_PROVIDER=openai-compatible
RESEARCHOPS_LLM_BASE_URL=https://code.aniian.com
RESEARCHOPS_LLM_API_KEY=...
RESEARCHOPS_LLM_MODEL=gpt-5.5
```

To route LLM chat through the local Codex CLI instead:

```bash
RESEARCHOPS_LLM_PROVIDER=local-codex
RESEARCHOPS_LLM_CODEX_COMMAND=codex
RESEARCHOPS_LLM_CODEX_WORKDIR=..
```

Use `RESEARCHOPS_LLM_PROVIDER=openai-responses` when the provider expects `/v1/responses` rather than `/v1/chat/completions`.

Then restart and run the credentialed smoke:

```bash
make llm-check
make local-stop
make acceptance-live CHECK_LLM=1 PYTHON=.venv/bin/python
```

Do not commit `.env`.

## What To Inspect

- Architecture summary: `docs/HYBRID_ARCHITECTURE.md`
- Operator runbook: `docs/RUNBOOK.md`
- Acceptance checklist: `docs/ACCEPTANCE.md`
- Frontend Telegram Bot settings: `http://127.0.0.1:5173/#telegram`
- Frontend LLM settings and chat page: `http://127.0.0.1:5173/#llm`
- Frontend Agent global settings, S3 Backup Server Agent config, and Bitwarden SSH Ops Agent preflight: `http://127.0.0.1:5173/#agents`
- Frontend Command page with all Local Check Command blocks: `http://127.0.0.1:5173/#commands`
- Frontend overview: `http://127.0.0.1:5173/` shows aggregate status and Core Gateway Agent without duplicating Agent settings forms
- Frontend render check: `cd frontend && npm run render-check`
- Frontend Command page includes `make llm-check`, `make telegram-check`, `make telegram-menu-check`, `make telegram-menu-sync`, `make telegram-start`, `make telegram-stop`, `make telegram-bot`, `make s3-check`, `make bitwarden-check`, `make agents-preview`, and `make agents-scan`
- Frontend Agents page consumes `GET /agents` for the registry, with a static fallback only for first render/loading
- Frontend Agents page includes `Agent File Scan` diagnostics with detected profile rows, plus `Scan Agents` for local file import and registry refresh
- Frontend Overview and Agents pages do not duplicate the Telegram Bot Settings form
- Frontend Agents page includes `Create Agent Profile`; created profiles are registry descriptors only and do not execute work
- Frontend custom Agent rows include edit and archive icon buttons; archived custom rows include restore; built-in Agent rows do not
- Frontend S3 Backup Server Agent can save S3/OSS config through the local Go `/agent/config/s3` endpoint, which writes ignored `.env` values and syncs the Python executor without returning keys
- Standalone S3 Backup page is removed; use CLI or Queue for `s3-backup-check`
- Frontend Queue panel can cancel pending jobs without dispatching them
- Tracked secret scan: `make secret-scan`
- Final handoff check: `make handoff-check CHECK_LLM=0 PYTHON=.venv/bin/python`
- Telegram CLI preflight: `make telegram-check`
- Telegram command-menu verification: `make telegram-menu-check`; use `make telegram-menu-sync` to re-register before checking
- Telegram Bot foreground process: `make telegram-bot`; managed background process: `make telegram-start` / `make telegram-stop`
- `make review-status PYTHON=.venv/bin/python` reports `telegram_bot_pid` and `telegram_bot_managed` beside Go/Python/Web process ownership
- `make local-status PYTHON=.venv/bin/python` and `make review-status PYTHON=.venv/bin/python` report `telegram_bot_log_file` and `telegram_bot_recent_error` for no-reply diagnostics
- Telegram startup registers slash-command suggestions with `setMyCommands`; `telegram commands` / `make telegram-menu-check` verifies the currently registered server-side menu; `make telegram-menu-sync` re-registers and checks it; `/help` and `/commands` list the same commands in chat
- Telegram default text path is LLM chat with `agent:telegram-interface` memory; task creation is explicit through `/task <title>`
- Telegram `/remember <memory>` creates `agent:telegram-interface` memory, `/memory [query]` searches only that scope with IDs, and `/forget <id>` deletes only Telegram-scoped memory
- Telegram `/restart` queues a restart of all managed local services, including Telegram bot, Go/Python/Web services, and new `.env` runtime config
- S3/OSS backup config preflight: `make s3-check`
- Bitwarden SSH Ops Agent preflight: `make bitwarden-check`
- S3/OSS backup executor capability: `curl -sS http://127.0.0.1:18789/executor/capabilities`
- Final acceptance audit: `workflow/2026-05-19-go-core-personal-assistant/final/acceptance_audit.md`
- Final workflow output: `workflow/2026-05-19-go-core-personal-assistant/final/final_output.md`
- Current verification evidence: `workflow/2026-05-19-go-core-personal-assistant/final/verification_evidence.md`
- Recent MAGI verification history: `workflow/2026-05-19-go-core-personal-assistant/final/recent_magi_evidence.md`
- Post-window completion audit: `workflow/2026-05-19-go-core-personal-assistant/part_39/implementation.md`

## Acceptance Decision

After running the checks above, choose one:

- Accept: reply that the project is accepted.
- Request changes: list concrete issues or missing behavior.
- Run credentialed LLM acceptance: provide or configure runtime LLM settings through the ignored `.env` or shell environment, then run the optional LLM provider acceptance path.

The active workflow goal should be marked complete only after an explicit accept decision.

## Known Scope Limits

- Telegram live behavior requires credentials and is not exercised by automated tests.
- Docker Compose currently starts the Python compatibility API / executor only.
- This is a first personal-version vertical slice, not full OpenClaw parity.
- The active thread goal should only be marked complete after user acceptance.
