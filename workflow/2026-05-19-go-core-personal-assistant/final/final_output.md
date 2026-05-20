# Final Output

## Concrete Deliverables

1. Git repository initialized and feature branch used.
2. Go always-on gateway core added.
3. Python FastAPI retained as executor/tool backend.
4. SQLite used as durable storage.
5. CLI and Telegram Bot entry points present.
6. OpenAI-compatible LLM client added.
7. React + TypeScript + Vite frontend added with Tailwind and local shadcn/ui-style components.
8. Tests/builds/docs/workflow records completed.

## Prompt-To-Artifact Checklist

| Requirement | Evidence | Status |
|---|---|---|
| Use outline-guided incremental workflow | `workflow/2026-05-19-go-core-personal-assistant/*` | Done |
| MAGI cycle: inspect, execute, improve | Goal, plan, state, part reviews and summaries | Done |
| Initialize Git | `.git` exists, baseline commit `chore: baseline existing gateway` | Done |
| New feature branch | `feature/go-core-personal-assistant` | Done |
| Imitate OpenClaw for personal always-on assistant | Local-first gateway ideas captured in `02_global_research.md` and translated in `docs/HYBRID_ARCHITECTURE.md` | Done |
| Move stable gateway core to Go | `go-core/cmd/researchops-gateway`, `go-core/internal/*` | Done |
| Go owns API | `go-core/internal/server/server.go` | Done |
| Go owns scheduler | `go-core/internal/scheduler/service.go` | Done |
| Go owns state machine | `go-core/internal/state/state.go` | Done |
| Go owns queue | `go-core/internal/queue/service.go`, SQLite `jobs` | Done |
| Go owns audit logs | `go-core/internal/store/store.go`, `/audit` | Done |
| Python remains automation executor/AI tool/script runtime | `/executor/capabilities`, `/executor/run`, `docs/HYBRID_ARCHITECTURE.md` | Done |
| SQLite | Go store and Python store use SQLite schema | Done |
| CLI | `go-core/cmd/researchops-gateway/main.go` | Done |
| Telegram Bot | `go-core/internal/telegram/bot.go` | Done |
| Add LLM, OpenAI compatible | `go-core/internal/llm/client.go` | Done |
| Backend: Python FastAPI | Existing FastAPI retained and extended in `src/researchops_gateway/api.py` | Done |
| Frontend: React + TypeScript + Vite | `frontend/package.json`, `frontend/src/*`, Vite build | Done |
| UI: shadcn/ui + Tailwind CSS | `frontend/components.json`, `frontend/src/components/ui/*`, `frontend/src/styles.css` | Done |
| Tests | Python 19 passed, Go tests passed, frontend build passed | Done |
| Branch commit | `feat: add go core personal assistant` on `feature/go-core-personal-assistant` | Done |
| Go queue dispatch to Python executor | `POST /queue/dispatch`, CLI `queue dispatch`, live dispatch success | Done |
| User-provided LLM base URL/model/key | Used via local process environment; not committed; live `/llm/chat` returned `API_OK` | Done |
| Go executor capabilities proxy | `GET /executor/capabilities`, CLI `executor capabilities`, frontend Queue selector | Done |
| File-size governance | `go-core/internal/store/jobs.go` split, `store.go` reduced to 402 lines | Done |
| Queue drain and optional worker | `POST /queue/drain`, CLI `queue drain`, opt-in worker config, live bounded drain | Done |
| Frontend file-size governance | Dashboard panels extracted, `App.tsx` reduced to 240 lines | Done |
| Queue and worker observability | `/status` and CLI `status` expose `queue.by_status` and `queue.worker`; frontend shows pending/running/failed job metrics | Done |
| Database-backed status aggregation | `/status` and CLI `status` count task/job statuses with SQLite aggregates instead of bounded list scans | Done |
| Shared status payload | HTTP, CLI, and Telegram status flows use `server.App.Status` | Done |
| Frontend aggregate metrics | Overview task/queue metrics use typed `/status` counts with list fallback | Done |
| Queue drain limit fix | `/queue/drain` distinguishes absent limit from explicit limit and caps oversized batches at 100 | Done |
| Hybrid Makefile | `make test-all`, `make go-serve`, `make go-status`, and frontend targets added | Done |
| Operator runbook | `docs/RUNBOOK.md` covers local startup, validation, queue operations, worker settings, and LLM checks | Done |
| Docker scope clarity | README and runbook state current Compose starts the Python API / executor, not the full hybrid stack | Done |
| Live smoke | Current local Go core, Python executor, frontend, queue drain, and LLM endpoint verified | Done |
| Acceptance refresh | `docs/ACCEPTANCE.md` includes Makefile, runbook, Docker scope, and live smoke items | Done |
| Repeatable smoke command | `scripts/smoke.sh` and `make smoke` added; `CHECK_LLM=1` verifies LLM when configured | Done |
| Structured smoke assertions | `scripts/smoke.sh` validates JSON paths and exact `ok=true` values instead of key grep | Done |
| Exact smoke endpoint assertions | Frontend HTTP status must be 200 and LLM JSON message must equal `API_OK` | Done |
| Local doctor command | `scripts/doctor.sh` and `make doctor` check tools, structure, branch, script permissions, and obvious tracked keys | Done |
| Configurable doctor branch | `EXPECTED_BRANCH` lets `make doctor` validate non-default review branches | Done |
| Doctor repository hygiene | `make doctor` now fails if common generated/runtime artifacts are tracked | Done |
| Unified offline verify | `make verify` runs doctor plus Python, Go, and frontend verification without requiring live services | Done |
| Smoke array type assertion | Capabilities smoke now requires a real JSON array, not only a non-empty value | Done |
| Server test split | Go server queue and status tests are in focused files, reducing `server_test.go` to 121 lines | Done |
| Post-split verification baseline | `make verify` and `make smoke CHECK_LLM=1` passed after server test split | Done |
| Mid-goal audit | Objective mapped to artifacts; goal remains active pending user acceptance | Done |
| LLM empty request validation | `internal/llm` rejects empty/blank messages and `/llm/chat` returns HTTP 400 for invalid input | Done |
| Go core background startup | `scripts/start-go-core.sh` and `make go-start` provide log/PID/readiness handoff without secret arguments | Done |
| Script executable-bit guard | `make doctor` checks operational scripts are executable and tracked as `100755` | Done |
| Go core background stop | `scripts/stop-go-core.sh` and `make go-stop` complete the local process lifecycle | Done |
| LLM invalid-input smoke | `make smoke` asserts empty `/llm/chat` returns HTTP 400 without needing API credentials | Done |
| `.env` startup loading | `scripts/start-go-core.sh` loads ignored local `.env` before starting Go core | Done |
| `.env` DB path alignment | `go-start` interprets `RESEARCHOPS_DB_PATH` as repository-root-relative when needed | Done |
| Pre-acceptance snapshot | Full verify, non-LLM smoke, live status, and runtime LLM caveat recorded | Done |
| Unified acceptance target | `make acceptance` runs `verify` and `smoke` | Done |
| Post-window completion audit | Current evidence reviewed; goal remains open pending user acceptance | Done |
| User review packet | `docs/REVIEW_PACKET.md` provides the concrete acceptance handoff | Done |
| Quick review status | `make review-status` prints branch, commit, worktree, ready/status summary, and acceptance command | Done |
| Acceptance decision guidance | `docs/REVIEW_PACKET.md` states accept / request-changes / credentialed LLM paths | Done |
| Telegram frontend settings/status | Frontend Telegram tab shows runtime config status without storing bot token | Done |
| Telegram Bot settings visibility | Frontend tab is labeled `Telegram Bot`, panel is titled `Telegram Bot Settings`, and smoke checks the live frontend markers | Done |
| Workflow integrity gate | `scripts/workflow-doctor.sh`, `make workflow-doctor`, and `make doctor` check workflow continuity and file-size governance | Done |
| Self-starting live acceptance | `make acceptance-live` starts/reuses the local stack before running no-secret acceptance | Done |
| Pre-acceptance status diagnostics | `make review-status` reports readiness plus false/unknown fields even when services are not reachable | Done |
| Local endpoint override consistency | Makefile host/port variables derive service URLs and Go bind address for local stack startup | Done |
| Go executor config evidence | `/status.config.python_executor_url`, `make review-status`, and smoke expose/verify the executor target used by Go core | Done |
| Local process ownership visibility | `make local-status` and `make review-status` show `*_managed` fields for Go core, Python executor, and frontend | Done |
| Executor URL smoke match | `scripts/smoke.sh` compares `/status.config.python_executor_url` with `PYTHON_EXECUTOR_URL` | Done |
| Frontend API base smoke match | Local Vite startup injects `VITE_GATEWAY_API_URL`, and smoke confirms the served API module contains the expected Go URL | Done |
| Telegram settings visibility | `http://127.0.0.1:5173/#telegram` renders the Telegram Bot Settings save form | Done |
| Rendered page ownership verification | `npm run render-check` renders `/`, `/#agents`, `/#llm`, `/#telegram`, `/#commands`, and legacy `#backup` fallback behavior | Done |
| Agent global settings visibility | Frontend `/#agents` renders Agent Registry, Agent scan, S3 Backup Server Agent, and Bitwarden SSH Ops Agent settings | Done |
| Backend Agent Registry | Go `GET /agents` returns redacted core, LLM, Telegram, S3 Backup Server, and Bitwarden SSH Ops descriptors | Done |
| LLM/Telegram config save | `/agent/config/llm` and `/agent/config/telegram` save config without returning secrets; tests prove saved LLM chat and Telegram preflight/status usability; `/status.llm` shows redacted runtime readiness | Done |
| Settings page de-duplication | Overview and Agents do not duplicate LLM/Telegram settings; Command owns local check commands | Done |
| Custom Agent Profiles | SQLite `agent_profiles`, `POST /agents`, CLI `agents add/list`, local JSON scan, and frontend `Create Agent Profile` provide non-secret registry entries | Done |
| Custom Agent Profile edit | `POST /agents/{id}`, CLI `agents update`, and frontend custom-row edit action update profile descriptors without touching built-ins | Done |
| Custom Agent Profile archive | `POST /agents/{id}/archive`, CLI `agents archive`, and frontend custom-row archive action disable custom profiles without deleting records | Done |
| Custom Agent Profile restore | `GET /agents/archived`, `POST /agents/{id}/restore`, CLI `agents archived` / `agents restore`, and frontend Archived Agent Profiles panel restore custom profiles without duplicates | Done |
| Archived Agent diagnostics | `make review-status` prints `agent_archived_profiles`; smoke validates `/agents/archived` list shape and secret hygiene | Done |
| Agent scan action | Frontend `/#agents` previews `GET /agents/scan`, shows Agent File Scan diagnostics with detected profile rows, and imports local non-secret JSON profile files through `POST /agents/scan` | Done |
| Local Agent profile files | `RESEARCHOPS_AGENT_PROFILE_DIR`, CLI `agents preview` / `agents scan`, and `agents/README.md` document how to create `*.json` / ignored `*.local.json` profiles | Done |
| Custom Agent lifecycle render proof | `frontend/scripts/render-check.mjs` renders `AgentPanel` with custom, archived, and built-in rows to verify edit/archive/restore visibility is custom-only | Done |
| Bitwarden SSH Ops preflight | `ops.bitwarden` and `make bitwarden-check` report local SSH agent readiness without returning `BW_SESSION` | Done |
| Queue pending cancel | Go API/CLI and frontend Queue page can cancel pending jobs without deleting records | Done |
| S3 backup settings ownership | S3/OSS config save lives under `S3 Backup Server Agent`; standalone `#backup` page is removed | Done |
| S3 backup config preflight | `make s3-check` reports redacted endpoint/bucket/credential flags; tests prove saved S3 config is ready for local check without printing keys | Done |
| S3 backup evidence check | Python executor capability `s3-backup-check` performs read-only signed S3 HEAD/list checks and records sanitized evidence | Done |
| S3 evidence enqueue path | `s3-backup-check` remains available through CLI or Queue; no standalone S3 Backup page is exposed | Done |
| S3 backup page removal | Legacy `#backup` falls back to Overview and does not render S3 Backup Evidence controls | Done |
| Stale executor guard | Local stack startup and smoke reject ready Python executors missing `s3-backup-check` | Done |
| LLM provider/model alignment | Go defaults, `.env.example`, docs, `make llm-check`, and runtime status use `https://code.aniian.com` / `gpt-5.5` without committing a key | Done |
| Telegram preflight strictness | `telegram check` treats unrecognized token format as not ready and `make review-status` prints `telegram_next_step` | Done |
| Final acceptance audit | `final/acceptance_audit.md` maps requirements to evidence and explicitly marks user acceptance as pending | Done |
| Acceptance ownership audit guard | `workflow-doctor` rejects stale final-audit claims that Telegram settings live under Agents instead of Telegram Bot | Done |
| Acceptance audit freshness gate | `make workflow-doctor` requires `final/acceptance_audit.md` to mention the latest Part | Done |
| Review-status final handoff | `make review-status` prints `acceptance_audit` and `final_user_acceptance_state: pending` | Done |
| Unified tracked secret scan | `make secret-scan` and `make doctor` use the same LLM/OpenAI/Telegram token pattern scan | Done |
| Final handoff check command | `make handoff-check` combines live acceptance, review status, secret scan, and clean worktree verification | Done |

## Verification Evidence

```bash
.venv/bin/python -m pytest -q
# 19 passed

cd go-core && go test ./...
# all packages passed

cd frontend && npm run build
# built successfully

cd go-core && go run ./cmd/researchops-gateway --db /tmp/researchops-gateway-cli.sqlite status
# ok=true, database ok=true

cd go-core && go run ./cmd/researchops-gateway --db /tmp/researchops-status-observability.sqlite status
# returned queue.by_status pending/running/success/failed and queue.worker settings

cd go-core && go run ./cmd/researchops-gateway --db /tmp/researchops-status-aggregate.sqlite status
# returned aggregate-backed tasks.by_status and queue.by_status

cd go-core && go run ./cmd/researchops-gateway --db /tmp/researchops-shared-status.sqlite status
# returned health plus shared task/queue status payload

make test-all PYTHON=.venv/bin/python
# ran Python tests, Go tests, and frontend build successfully

curl -sS http://127.0.0.1:18789/status
# returned current status payload with queue.by_status and queue.worker

curl -sS -X POST http://127.0.0.1:18789/llm/chat ...
# returned API_OK

make smoke CHECK_LLM=1 PYTHON=.venv/bin/python
# smoke ok

make doctor PYTHON=.venv/bin/python
# doctor ok

make verify PYTHON=.venv/bin/python
# doctor ok, Python tests passed, Go tests passed, frontend build passed

curl -sS -X POST http://127.0.0.1:18789/queue/dispatch
# returned a success job with Python executor task/evidence ids

curl -sS -X POST http://127.0.0.1:18789/llm/chat -H 'Content-Type: application/json' -d '{"prompt":"Reply exactly: API_OK"}'
# returned API_OK

curl -sS http://127.0.0.1:18789/executor/capabilities
# returned Python executor capabilities

go run ./cmd/researchops-gateway --db /tmp/researchops-drain-1779197600.sqlite --python-executor-url http://127.0.0.1:8000 queue drain 2
# consumed two of three pending Python jobs

cd go-core && go test ./internal/llm ./internal/server
# passed

make verify PYTHON=.venv/bin/python
# doctor ok, Python tests passed, Go tests passed, frontend build passed

make go-start
# go core already ready

make verify PYTHON=.venv/bin/python
# doctor ok, Python tests passed, Go tests passed, frontend build passed

git ls-files -s scripts/doctor.sh scripts/smoke.sh scripts/start-go-core.sh
# scripts tracked as 100755

make verify PYTHON=.venv/bin/python
# doctor ok, Python tests passed, Go tests passed, frontend build passed

make go-stop && make go-start && make smoke CHECK_LLM=0 PYTHON=.venv/bin/python
# smoke ok after restart

make verify PYTHON=.venv/bin/python
# doctor ok, Python tests passed, Go tests passed, frontend build passed

make smoke CHECK_LLM=0 PYTHON=.venv/bin/python
# smoke ok, including empty LLM request HTTP 400

make verify PYTHON=.venv/bin/python
# doctor ok, Python tests passed, Go tests passed, frontend build passed

ENV_FILE=<temp nonsecret env> scripts/start-go-core.sh
# go core already ready

make verify PYTHON=.venv/bin/python
# doctor ok, Python tests passed, Go tests passed, frontend build passed

ENV_FILE=<temp env with RESEARCHOPS_DB_PATH=data/gateway.sqlite> scripts/start-go-core.sh
# go core ready

make verify PYTHON=.venv/bin/python
# doctor ok, Python tests passed, Go tests passed, frontend build passed

make smoke CHECK_LLM=0 PYTHON=.venv/bin/python
# smoke ok

curl -fsS --max-time 5 http://127.0.0.1:18789/status
# ok=true; queue pending/running/failed=0; worker disabled

make acceptance CHECK_LLM=0 PYTHON=.venv/bin/python
# doctor ok, Python tests passed, Go tests passed, frontend build passed, smoke ok

make acceptance CHECK_LLM=0 PYTHON=.venv/bin/python
# latest post-window audit run passed

docs/REVIEW_PACKET.md
# user-facing acceptance handoff

make acceptance CHECK_LLM=0 PYTHON=.venv/bin/python
# passed after adding review packet

make review-status PYTHON=.venv/bin/python
# prints current branch, commit, Go ready/status summary, and acceptance command

make acceptance CHECK_LLM=0 PYTHON=.venv/bin/python
# passed after adding review-status

docs/REVIEW_PACKET.md
# includes explicit acceptance decision options

make acceptance CHECK_LLM=0 PYTHON=.venv/bin/python
# passed after adding acceptance decision guidance

curl -fsS --max-time 5 http://127.0.0.1:18789/status
# includes telegram.bot_token_configured and telegram.chat_id_configured

make acceptance CHECK_LLM=0 PYTHON=.venv/bin/python
# passed after adding Telegram frontend status panel

curl -fsS --max-time 5 http://127.0.0.1:5173/src/components/dashboard/TelegramPanel.tsx
# includes Telegram Bot Settings, Bot Token, Allowed Chat ID, and Local Start Command

make smoke CHECK_LLM=0 PYTHON=.venv/bin/python
# smoke ok, including live frontend Telegram marker assertion

make workflow-doctor
# workflow doctor ok

make doctor PYTHON=.venv/bin/python
# workflow doctor ok; doctor ok

make acceptance CHECK_LLM=0 PYTHON=.venv/bin/python
# workflow doctor ok, Python tests passed, Go tests passed, frontend build passed, smoke ok

make acceptance-live CHECK_LLM=0 PYTHON=.venv/bin/python
# local stack ready; workflow doctor ok; Python tests passed; Go tests passed; frontend build passed; smoke ok

GO_URL=http://127.0.0.1:19999 PYTHON_EXECUTOR_URL=http://127.0.0.1:19998 FRONTEND_URL=http://127.0.0.1:19997 PYTHON=.venv/bin/python ./scripts/review-status.sh
# exits 0 and reports ready/status false with unknown runtime counts

make local-start GO_PORT=18791 PYTHON_EXECUTOR_PORT=18081 FRONTEND_PORT=15174 PYTHON=.venv/bin/python
# starts services on derived URLs; smoke passed against the overridden stack before local-stop

make review-status PYTHON=.venv/bin/python
# prints go_config_python_executor_url matching the requested Python executor URL

make local-status
# prints readiness plus pid ownership fields for the local stack services

PYTHON_EXECUTOR_URL=http://127.0.0.1:18080 ./scripts/smoke.sh
# fails with expected/actual executor URL mismatch when Go core uses http://127.0.0.1:8000

make local-start GO_PORT=18792 PYTHON_EXECUTOR_PORT=18082 FRONTEND_PORT=15175 PYTHON=.venv/bin/python
# served /src/api.ts contained VITE_GATEWAY_API_URL http://127.0.0.1:18792 and smoke passed

make local-status
# prints go_config_python_executor_matches_expected: true

PYTHON_EXECUTOR_URL=http://127.0.0.1:18080 make review-status PYTHON=.venv/bin/python
# prints go_config_python_executor_matches_expected: false

cd frontend && npm run build
# frontend build passed after adding Overview Telegram settings entry and tab deep links

make smoke CHECK_LLM=0 PYTHON=.venv/bin/python
# smoke ok, including Telegram Overview entry and settings panel markers

cd go-core && go run ./cmd/researchops-gateway telegram check
# returned redacted Telegram config status with ready=false when token is missing

cd go-core && RESEARCHOPS_TELEGRAM_TOKEN='123456:dummy' RESEARCHOPS_TELEGRAM_CHAT_ID='42' go run ./cmd/researchops-gateway telegram check
# returned ready=true without printing the token or chat id

ENV_FILE=/tmp/researchops-missing-env make telegram-check
# returned ready=false without requiring .env

ENV_FILE=/tmp/researchops-missing-env RESEARCHOPS_TELEGRAM_TOKEN='123456:dummy' RESEARCHOPS_TELEGRAM_CHAT_ID='42' make telegram-check
# returned ready=true without printing the token or chat id

ENV_FILE=<temp env with empty Telegram values> RESEARCHOPS_TELEGRAM_TOKEN='123456:dummy' RESEARCHOPS_TELEGRAM_CHAT_ID='42' make telegram-check
# explicit shell values won over empty .env values and returned ready=true

make smoke CHECK_LLM=0 PYTHON=.venv/bin/python
# smoke ok, including frontend generated Telegram command markers for make telegram-check and make telegram-bot

make review-status PYTHON=.venv/bin/python
# prints telegram_local_ready, telegram_local_bot_token_configured, telegram_local_chat_filter_enabled, and telegram_local_token_format

ENV_FILE=<temp env with empty Telegram values> RESEARCHOPS_TELEGRAM_TOKEN='123456:dummy' RESEARCHOPS_TELEGRAM_CHAT_ID='42' make review-status PYTHON=.venv/bin/python
# prints telegram_local_ready: true while keeping Go runtime Telegram flags separate

ENV_FILE=/tmp/researchops-missing-env make llm-check
# returned ready=false without printing any API key

ENV_FILE=/tmp/researchops-missing-env RESEARCHOPS_LLM_BASE_URL='https://code.aniian.com' RESEARCHOPS_LLM_API_KEY='dummy-secret' RESEARCHOPS_LLM_MODEL='gpt-5.5' make llm-check
# returned ready=true with base_url_host=code.aniian.com and model=gpt-5.5, without printing the API key

ENV_FILE=/tmp/researchops-missing-env RESEARCHOPS_LLM_BASE_URL='https://code.aniian.com' RESEARCHOPS_LLM_API_KEY='dummy-secret' RESEARCHOPS_LLM_MODEL='gpt-5.5' make review-status PYTHON=.venv/bin/python
# prints llm_local_ready: true and llm_local_api_key_configured: true without printing the key

cd frontend && npm run build
# frontend build passed after adding LLM Settings and local check command

make smoke CHECK_LLM=0 PYTHON=.venv/bin/python
# smoke ok, including LLM Settings / Runtime Model / make llm-check markers

cd frontend && npm run build
# frontend build passed after rendering the full Telegram Bot Settings card on Overview

make smoke CHECK_LLM=0 PYTHON=.venv/bin/python
# smoke ok, including the Overview TelegramSettingsCard marker

cd go-core && go test ./internal/config ./internal/llm
# config and LLM tests passed after aligning provider defaults

make llm-check
# reports base_url_host=code.aniian.com, model=gpt-5.5, api_key_configured=false

make go-stop && make go-start
# restarted Go core so runtime /status reports llm_model=gpt-5.5

cd go-core && go test ./internal/telegram
# Telegram config tests passed, including unrecognized token ready=false

make review-status PYTHON=.venv/bin/python
# prints telegram_next_step when local Telegram token is missing

make workflow-doctor
# workflow doctor ok, including required final acceptance audit

make workflow-doctor
# workflow doctor ok, including latest-Part acceptance audit freshness

make review-status PYTHON=.venv/bin/python
# prints acceptance_audit and final_user_acceptance_state: pending

make secret-scan
# secret scan ok

make handoff-check CHECK_LLM=0 PYTHON=.venv/bin/python
# final handoff command; rerun after each commit to prove clean worktree

cd frontend && npm run render-check
# frontend render check ok

make s3-check
# returned ready=false without printing S3 secret values

ENV_FILE=<missing env> RESEARCHOPS_S3_ENDPOINT='https://s3.example.test' RESEARCHOPS_S3_BUCKET='researchops' RESEARCHOPS_S3_ACCESS_KEY_ID='dummy-access' RESEARCHOPS_S3_SECRET_ACCESS_KEY='<dummy secret>' make s3-check
# returned ready=true with endpoint_host=s3.example.test and credential flags only

.venv/bin/python -m pytest tests/test_s3_backup_executor.py tests/test_executor_api.py tests/test_executor_policy.py -q
# 9 passed

make acceptance-live CHECK_LLM=0 PYTHON=.venv/bin/python
# workflow doctor ok, Python 19 passed, Go tests passed, frontend build passed, render check ok, smoke ok

make acceptance-live CHECK_LLM=0 PYTHON=.venv/bin/python
# passed after adding frontend S3 evidence enqueue action

cd go-core && go test ./internal/config ./internal/server
# passed after adding local /config/s3, env persistence, executor sync, and Origin guard

.venv/bin/python -m pytest -q tests/test_executor_api.py tests/test_s3_backup_executor.py
# 7 passed after adding Python executor runtime S3 config endpoint

cd frontend && npm run build
# frontend build passed after adding Save Config to S3 Backup Settings

make frontend-render-check
# frontend render check ok, including Save Config markers

make acceptance-live CHECK_LLM=0 PYTHON=.venv/bin/python
# passed after adding S3 config save path and /config/s3 smoke redaction checks

cd frontend && npm run build
# frontend build passed after moving S3 config into Agents

make frontend-render-check
# frontend render check ok, including /#agents, /#llm, /#telegram, /#commands, and legacy #backup fallback markers

make acceptance-live CHECK_LLM=0 PYTHON=.venv/bin/python
# passed after Part 74 Agent settings ownership correction

cd go-core && go test ./internal/server
# passed after adding backend /agents registry

cd frontend && npm run build
# passed after wiring Agents page to /agents

make frontend-render-check
# render check stayed green with backend registry fallback rows

make local-stop
# stopped previous services so /agents was tested against a fresh Go binary

make acceptance-live CHECK_LLM=0 PYTHON=.venv/bin/python
# passed after adding /agents; smoke validated registry descriptors

make review-status PYTHON=.venv/bin/python
# printed agents_total=5, agent_s3_config_route=/agent/config/s3, agent_bitwarden_status=Planned

cd go-core && go test ./internal/queue ./internal/server
# passed after adding pending-only job cancel

cd frontend && npm run build
# passed after adding Queue cancel and S3 evidence readiness gate

make frontend-render-check
# passed after adding Queue action render marker

make local-stop && make acceptance-live CHECK_LLM=0 PYTHON=.venv/bin/python
# passed after queue safety controls; smoke saw queue.by_status.canceled

make review-status PYTHON=.venv/bin/python
# printed queue pending/running/success/failed/canceled counts

cd go-core && go test ./internal/ops ./internal/config ./internal/server ./cmd/researchops-gateway
# passed after adding Bitwarden SSH Ops Agent preflight

cd frontend && npm run build
# passed after adding Bitwarden SSH Ops Agent card

make acceptance-live CHECK_LLM=0 PYTHON=.venv/bin/python
# passed after Part 77; smoke validated ops.bitwarden and Bitwarden Agent UI markers

make review-status PYTHON=.venv/bin/python
# printed agent_bitwarden_status=SSH agent ready and bitwarden_local_ready=true

make secret-scan
# secret scan ok

cd go-core && go test ./internal/store ./internal/server ./cmd/researchops-gateway
# passed after adding custom Agent Profiles

tmpdir="$(mktemp -d)"; cd go-core && go run ./cmd/researchops-gateway --db "$tmpdir/gateway.sqlite" agents add "Lab Server Ops" ops "ssh maintenance" && go run ./cmd/researchops-gateway --db "$tmpdir/gateway.sqlite" agents list
# passed with a temp SQLite DB

make acceptance-live CHECK_LLM=0 PYTHON=.venv/bin/python
# passed after Part 78; smoke validated custom Agent Profile UI/API wiring markers

make review-status PYTHON=.venv/bin/python
# printed agent_custom_profiles=0 on the live DB before user-created profiles

cd go-core && go test ./internal/server ./cmd/researchops-gateway
# passed after adding LLM/Telegram Agent config save endpoints

cd frontend && npm run build
# passed after moving LLM/Telegram save controls under Agents

make frontend-render-check
# passed; Overview and Telegram pages no longer render Telegram Bot Settings

make acceptance-live CHECK_LLM=0 PYTHON=.venv/bin/python
# passed after Part 79; smoke validated LLM/Telegram config routes and save markers

make review-status PYTHON=.venv/bin/python
# printed agent_llm_config_route=/agent/config/llm and agent_telegram_config_route=/agent/config/telegram

cd go-core && go test ./internal/store ./internal/server ./cmd/researchops-gateway
# passed after adding custom Agent Profile archive

cd frontend && npm run build
# passed after adding custom-row archive action

make frontend-render-check
# passed after keeping custom archive out of built-in/fallback rows

go run ./cmd/researchops-gateway --db "$DB" agents add "CLI Archive Probe" ops "temporary lifecycle probe"
go run ./cmd/researchops-gateway --db "$DB" agents archive "$ID" "cli lifecycle test"
go run ./cmd/researchops-gateway --db "$DB" agents list
# passed with a temp SQLite DB; archived profile is hidden from active list output

make acceptance-live CHECK_LLM=0 PYTHON=.venv/bin/python
# passed after Part 80; smoke validated custom Agent Profile archive wiring markers

make review-status PYTHON=.venv/bin/python
# printed agent config routes and custom profile count without secrets

make secret-scan
# secret scan ok

cd frontend && npm run render-check
# passed after adding component-level custom Agent archive render proof

cd frontend && npm run build
# passed after Part 81 verification-only change

cd go-core && go test ./...
# passed after adding custom Agent Profile edit

cd frontend && npm run build
# passed after adding custom Agent edit controls

cd frontend && npm run render-check
# passed with custom-only edit/archive visibility assertions

go run ./cmd/researchops-gateway --db "$DB" agents add "CLI Edit Probe" custom "draft capability"
go run ./cmd/researchops-gateway --db "$DB" agents update "$ID" "CLI Edited Probe" ops "updated capability"
go run ./cmd/researchops-gateway --db "$DB" agents archive "$ID" "cli lifecycle test"
# passed with a temp SQLite DB; edited profile appears before archive and is hidden after archive

cd go-core && go test ./...
# passed after adding archived custom Agent profile restore

cd frontend && npm run build
# passed after adding Archived Agent Profiles UI

cd frontend && npm run render-check
# passed with restore marker for archived custom profiles

go run ./cmd/researchops-gateway --db "$DB" agents archived
go run ./cmd/researchops-gateway --db "$DB" agents restore "$ID" "cli restore test"
# passed with a temp SQLite DB; archived profile is listed and then restored into active list output

make smoke CHECK_LLM=0 PYTHON=.venv/bin/python
# passed after adding /agents/archived shape check

make review-status PYTHON=.venv/bin/python
# printed agent_archived_profiles
```

## Residual Scope Notes

- Live Telegram requires credentials and is intentionally not exercised in automated tests.
- LLM live check passed with credentials supplied during this round; the key was not committed.
- Current background Go core was restarted without an LLM key; run `make go-stop && make go-start` after adding LLM values to ignored `.env` or the shell environment before `make smoke CHECK_LLM=1`.
- Post-window completion audit found no user acceptance event yet, so the active goal was not marked complete.
- This is a first personal-version vertical slice, not full OpenClaw parity.
