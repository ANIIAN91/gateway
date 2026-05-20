# Verification Evidence

This file was split from `final_output.md` in Part 93 so the final output can stay focused on the prompt-to-artifact checklist.

## Command Evidence

```bash
.venv/bin/python -m pytest -q
# Python tests passed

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
# workflow doctor ok, Python tests passed, Go tests passed, frontend build passed, render check ok, smoke ok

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

## Recent MAGI Spiral Evidence

```bash
cd go-core && go test ./internal/store ./internal/server
# passed after Part 102 UTF-8 memory hardening

cd go-core && go test ./...
# passed after Part 102

make workflow-doctor
# passed with part_102 records and final acceptance audit freshness

git diff --check
# passed

make acceptance-live CHECK_LLM=0 PYTHON=.venv/bin/python
# passed; Python tests, Go tests, frontend build/render-check, local preflights, and smoke all completed on the local stack

make secret-scan
# secret scan ok

cd frontend && npm run build
# passed after Part 103 LLM memory recall UI

cd frontend && npm run render-check
# passed; checks the LLM page `Use Memory` control and a recalled memory row

make acceptance-live CHECK_LLM=0 PYTHON=.venv/bin/python
# passed after Part 103; includes Python tests, Go tests, frontend build/render-check, local preflights, and smoke

make secret-scan
# secret scan ok

cd frontend && npm run build
# passed after Part 104 Memory scope/kind UI controls

cd frontend && npm run render-check
# passed; checks Memory scope/kind filter controls

make acceptance-live CHECK_LLM=0 PYTHON=.venv/bin/python
# passed after Part 104; includes Python tests, Go tests, frontend build/render-check, local preflights, and smoke

make secret-scan
# secret scan ok

cd go-core && go test ./internal/store ./internal/server
# passed after Part 105 memory opt-out/filter hardening

make acceptance-live CHECK_LLM=0 PYTHON=.venv/bin/python
# passed after Part 105; includes Python tests, Go tests, frontend build/render-check, local preflights, and smoke

make secret-scan
# secret scan ok

cd go-core && go test ./internal/server
# passed after Part 106 memory LLM test helper extraction

make acceptance-live CHECK_LLM=0 PYTHON=.venv/bin/python
# passed after Part 106; includes Python tests, Go tests, frontend build/render-check, local preflights, and smoke

make secret-scan
# secret scan ok
```

## Residual Scope Notes

- Live Telegram requires credentials and is intentionally not exercised in automated tests.
- LLM live check passed with credentials supplied during this round; the key was not committed.
- Current background Go core was restarted without an LLM key; run `make go-stop && make go-start` after adding LLM values to ignored `.env` or the shell environment before `make smoke CHECK_LLM=1`.
- Post-window completion audit found no user acceptance event yet, so the active goal was not marked complete.
- This is a first personal-version vertical slice, not full OpenClaw parity.
