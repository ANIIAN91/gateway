# Integration

## Integrated Artifacts

- Git workflow: initialized repository, baseline commit, feature branch.
- Go core: `go-core/`.
- Python executor backend: `src/researchops_gateway/api.py`.
- Frontend console: `frontend/`.
- Documentation: README, API, Telegram, acceptance, hybrid architecture.
- Workflow record: `workflow/2026-05-19-go-core-personal-assistant/`.

## Verification Commands

```bash
.venv/bin/python -m pytest -q
cd go-core && go test ./...
cd frontend && npm run build
cd go-core && go run ./cmd/researchops-gateway --db /tmp/researchops-gateway-cli.sqlite status
```

## Results

- Python: 15 passed.
- Go: all package tests passed.
- Frontend: production build passed.
- Go CLI status: returned healthy SQLite readiness with empty task/queue counts.
- Part 04 dispatch bridge: live CLI/API dispatch returned success and Python task/evidence ids.
- Part 04 LLM live check: `/llm/chat` returned `API_OK` using local process environment credentials.
- Part 05 capabilities bridge: live `GET /executor/capabilities` through Go returned Python capabilities.
- Part 06 store split: store responsibilities moved into focused files and tests remained green.
- Part 07 queue drain: live bounded drain consumed two of three pending Python jobs.
- Part 08 frontend split: dashboard panels moved out of `App.tsx` and frontend build passed.
- Part 09 queue observability: CLI status returned `queue.by_status` and `queue.worker`.
- Part 10 status aggregation: task and queue status counts now use SQLite aggregates.
- Part 11 shared status payload: HTTP, CLI, and Telegram status flows now use `App.Status`.
- Part 12 frontend metrics: overview now reads aggregate task/queue counts from `/status`.
- Part 13 queue drain limit parsing: absent limits use worker batch size, explicit oversized limits cap at 100.
- Part 14 Makefile: `make test-all PYTHON=.venv/bin/python` now verifies Python, Go, and frontend.
- Part 15 runbook: local startup, verification, queue operations, worker settings, and LLM checks documented.
- Part 16 Docker docs: current Compose scope clarified as Python API / executor only.
- Part 17 live smoke: current Go core, Python executor, frontend, queue drain, and LLM endpoint verified.
- Part 18 acceptance checklist: operational deliverables added to `docs/ACCEPTANCE.md`.
- Part 19 smoke command: `make smoke CHECK_LLM=1 PYTHON=.venv/bin/python` returned `smoke ok`.
- Part 20 smoke assertions: smoke script now parses JSON paths and exact values.
- Part 21 smoke endpoint assertions: frontend HTTP code and LLM JSON message are asserted exactly.
- Part 22 doctor command: `make doctor PYTHON=.venv/bin/python` returned `doctor ok`.
- Part 23 doctor branch check: `EXPECTED_BRANCH` is configurable and default doctor still passes.
- Part 24 doctor hygiene: generated/runtime artifact tracking check added.
- Part 25 verify target: `make verify PYTHON=.venv/bin/python` passed.
- Part 26 smoke array assertion: capabilities response must be a JSON array.
- Part 27 server test split: queue and status tests moved to focused files.
- Part 28 verification baseline: `make verify` and `make smoke CHECK_LLM=1` passed after the test split.
- Part 29 audit: objective mapped to artifacts; remaining blocker is user acceptance, so active goal was not marked complete.
- Part 30 LLM validation: empty requests and blank prompts fail locally with HTTP 400; targeted Go tests and full `make verify` passed.
- Part 31 local startup: `make go-start` starts or detects Go core readiness with log/PID handoff; doctor and full `make verify` passed.
- Part 32 doctor hardening: operational scripts must be executable in both the worktree and Git index; full `make verify` passed.
- Part 33 local stop/start loop: `make go-stop`, `make go-start`, non-LLM smoke, doctor, and full `make verify` passed.
- Part 34 smoke hardening: non-LLM smoke now asserts empty `/llm/chat` returns HTTP 400; full `make verify` passed.
- Part 35 startup config: Go core background startup can load ignored `.env` runtime configuration; full `make verify` passed.
- Part 36 startup DB path: `RESEARCHOPS_DB_PATH` from `.env` is interpreted relative to the repository root for `go-start`; full `make verify` passed.
- Part 37 pre-acceptance snapshot: full verify, non-LLM smoke, and live status passed; real LLM smoke requires secure runtime key injection and restart.
- Part 38 acceptance target: `make acceptance CHECK_LLM=0 PYTHON=.venv/bin/python` passed.
- Part 39 completion audit: current evidence supports acceptance readiness, but user acceptance is still missing, so goal was not marked complete.
- Part 40 review packet: `docs/REVIEW_PACKET.md` gives a concise user acceptance path and caveats; `make acceptance CHECK_LLM=0` passed after the doc change.
- Part 41 review status: `make review-status` summarizes current review state without printing secrets; full acceptance passed.
- Part 42 acceptance decision guidance: review packet now defines accept, request-changes, and credentialed LLM acceptance paths; full acceptance passed.
- Part 43 Telegram UI: frontend now has a Telegram tab backed by non-secret `/status.telegram` fields; full acceptance passed.
- Part 44 Telegram settings UI: frontend tab and panel now explicitly expose Telegram Bot settings, and smoke asserts the live frontend includes Telegram markers.
- Part 45 workflow integrity: `scripts/workflow-doctor.sh` checks workflow files, Part continuity, handoff files, and file-size limits; `make doctor` now includes it and full acceptance passed with live services running.
- Part 46 local stack lifecycle: `make local-start`, `make local-status`, `make local-stop`, and `make acceptance-live` make no-secret live acceptance self-starting.
- Part 47 pre-acceptance diagnostics: `make review-status` now reports false/unknown values rather than failing outright when services are unreachable.
- Part 48 endpoint consistency: local stack URLs are derived from host/port variables and isolated port-override start/smoke/stop passed.
- Part 49 executor config evidence: Go `/status` exposes `config.python_executor_url`, smoke requires it, and local stack startup rejects mismatched ready Go processes.
- Part 50 process ownership diagnostics: local-status and review-status report whether ready services are managed by local stack pid files.
- Part 51 smoke hardening: smoke now fails when Go core's configured executor URL differs from the expected `PYTHON_EXECUTOR_URL`.
- Part 52 frontend API base alignment: local stack and `frontend-dev` inject `VITE_GATEWAY_API_URL`, and smoke verifies the served frontend API module contains the expected Go URL.
- Part 53 status diagnostics: local-status and review-status now print `go_config_python_executor_matches_expected` and fall back to `.venv/bin/python` when plain `python` is unavailable.
- Part 54 Telegram discoverability: the Overview page now includes a Telegram Bot status/settings card, tab state supports `#telegram`/`?tab=telegram`, and smoke verifies the Overview entry plus settings panel markers.
- Part 55 Telegram preflight: `telegram check` reports redacted token/chat readiness without opening SQLite or starting long polling, and the frontend generated command runs it before bot startup.
- Part 56 Telegram project targets: `make telegram-check` and `make telegram-bot` load the repo-root `.env`, and `make acceptance` now includes the redacted Telegram preflight.
- Part 57 Telegram command alignment: the frontend generated command now uses `make telegram-check` / `make telegram-bot`, and Telegram scripts preserve explicitly exported token/chat values over `.env`.
- Part 58 review status Telegram diagnostics: `make review-status` prints `telegram_local_*` preflight fields beside Go runtime Telegram flags.
- Part 59 LLM preflight: `llm check` / `make llm-check` report redacted local OpenAI-compatible config readiness, and review-status prints `llm_local_*` fields.
- Part 60 frontend LLM settings: the LLM tab now shows runtime model and a copyable local check/credentialed acceptance command, with smoke coverage for the markers.
- Part 61 root Telegram settings: the Overview page now directly renders the same full Telegram Bot Settings card as the dedicated tab, with smoke coverage for the reusable card marker.
- Part 62 LLM provider alignment: Go defaults, `.env.example`, docs, config tests, and status diagnostics now use `https://code.aniian.com` / `gpt-5.5` without storing API keys.
- Part 63 Telegram preflight strictness: malformed token formats no longer report `ready: true`, and review-status prints a safe `telegram_next_step` when local Telegram setup is incomplete.
- Part 64 final acceptance audit: `final/acceptance_audit.md` maps requirements to evidence, states pending user acceptance explicitly, and workflow doctor now requires the audit file.
- Part 65 acceptance audit freshness: workflow doctor now requires `final/acceptance_audit.md` to mention the latest Part so the final audit cannot silently lag behind continued work.
- Part 66 review-status acceptance pointer: `make review-status` now prints `acceptance_audit` and `final_user_acceptance_state: pending` for a self-contained terminal handoff.
- Part 67 unified secret scan: `scripts/secret-scan.sh` and `make secret-scan` now provide the same tracked secret check used by doctor, including LLM/OpenAI keys and Telegram token shapes.
- Part 68 final handoff check: `make handoff-check` runs live acceptance, review status, secret scan, and then requires a clean worktree.
- Part 69 frontend render check: Vite SSR now renders `/`, `/#telegram`, and `?tab=telegram` to prove Telegram Bot Settings appear in React output; `make test-all` includes it.
- Part 70 S3 backup settings: Go status, `make s3-check`, review-status, Overview, and `#backup` now expose redacted S3/OSS backup configuration readiness without storing secrets.
- Part 71 S3 backup evidence check: Python executor capability `s3-backup-check` performs read-only signed S3 HEAD/list evidence checks; smoke and local-start guard against stale executors missing the capability.
- Part 72 frontend S3 evidence enqueue: S3 Backup Settings can enqueue `s3-backup-check` through the existing queue API without sending S3 credentials through the browser.
- Part 73 frontend S3 config save: S3 Backup Settings can save S3/OSS config through Go `/config/s3`, persist ignored `.env`, update Go runtime status, and sync Python executor without returning credentials.
- Part 74 Agent settings ownership: S3/OSS config save moved under `#agents` as `S3 Backup Server Agent`, and `/agent/config/s3` became the canonical frontend path.
- Part 75 backend Agent Registry: Go `GET /agents` returns redacted descriptors for core, LLM, Telegram, S3 Backup Server, and planned Bitwarden SSH Ops agents; frontend Agents consumes it.
- Part 76 queue safety controls: pending jobs can be canceled without deletion, and S3 Backup evidence enqueue is disabled until the S3 Backup Server Agent is ready.
- Part 77 Bitwarden SSH Ops Agent preflight: Go `/status.ops.bitwarden`, `make bitwarden-check`, backend `/agents`, and frontend `/#agents` expose local SSH agent readiness without remote SSH execution or `BW_SESSION` leakage.
- Part 78 custom Agent Profiles: SQLite `agent_profiles`, `POST /agents`, CLI `agents add/list`, and frontend `Create Agent Profile` make the Agent Registry extensible without enabling execution.
- Part 79 LLM/Telegram config endpoints: `/agent/config/llm` and `/agent/config/telegram` persist ignored `.env` values without returning secrets; Part 85 corrected final page ownership so the save forms live on `/#llm` and `/#telegram`, while Overview and Agents stay free of duplicate LLM/Telegram settings forms.
- Part 80 custom Agent Profile archive: `POST /agents/{id}/archive`, CLI `agents archive`, and frontend custom-row archive action disable profiles without deleting rows or affecting built-in Agents.
- Part 81 custom Agent archive render proof: frontend render-check now SSR-renders `AgentPanel` with custom and built-in rows to verify archive visibility is custom-only.
- Part 82 custom Agent Profile edit: `POST /agents/{id}`, CLI `agents update`, and frontend custom-row edit action update profile descriptors without editing built-in Agents or adding execution powers.
- Part 83 archived Agent Profile restore: `GET /agents/archived`, `POST /agents/{id}/restore`, CLI `agents archived` / `agents restore`, and frontend Archived Agent Profiles panel complete the reversible custom profile lifecycle.
- Part 84 archived Agent diagnostics: review-status prints `agent_archived_profiles`, smoke validates `/agents/archived`, and empty profile lists serialize as arrays.
- Part 85 frontend page ownership correction: `/#commands` owns local check commands, `/#llm` owns LLM Settings, `/#telegram` owns Telegram Bot Settings, Overview owns Core Gateway Agent, `/#agents` owns registry scan/custom lifecycle/S3/Bitwarden, and standalone S3 Backup page is removed.
- Part 86 local Agent profile scan: `RESEARCHOPS_AGENT_PROFILE_DIR`, `POST /agents/scan`, CLI `agents scan`, and frontend `Scan Agents` import descriptor-only local JSON profiles into SQLite with stable `file-*` IDs.
- Part 87 Agent scan diagnostics preview: `GET /agents/scan`, frontend Agent File Scan diagnostics, review-status scan fields, and smoke preview checks expose local profile-file health without importing records.
- Part 88 Agent scan preview profile list: the Agents page now renders detected preview profile rows with name, kind/capability, and source file before import.
- Part 89 CLI Agent scan preview: `agents preview [DIR]` provides the same read-only local Agent profile scan evidence before `agents scan [DIR]` imports records.
- Part 90 config usability tests: S3, Telegram Bot, and LLM save tests now prove local readiness/status or fake-provider chat after saving config.
- Part 91 LLM runtime status: `/status.llm`, LLM Settings, smoke, and review-status now expose redacted LLM runtime readiness.
- Part 92 acceptance ownership audit guard: final acceptance docs and workflow doctor now reject stale claims that Telegram settings live under Agents.
- Part 93 final output split: detailed command evidence moved to `final/verification_evidence.md`, keeping `final_output.md` focused and below the file-size threshold.
- Part 94 Agent test split: `agents_test.go` now focuses on built-in registry runtime status while `agents_profiles_test.go` owns custom profile lifecycle, scan, and write-safety tests.
- Part 95 final test evidence wording: final handoff files now avoid stale exact Python test counts, and workflow doctor rejects stale exact-count wording in current final files.
- Part 96 final line-count evidence wording: final handoff files now avoid stale exact line counts, and `08_file_size_audit.md` owns current file-size numbers.
- Part 97 frontend dashboard hook split: `App.tsx` now owns shell/navigation composition while `useGatewayDashboard` owns API state and mutations.
- Part 98 smoke hook marker alignment: frontend smoke now fetches `useGatewayDashboard.ts` and validates Agent API wiring after the App split.
- Part 99 dashboard action simplification: `useGatewayDashboard` now separates data loading from shared action wrappers, reducing repeated busy/error scaffolding while preserving config/Agent error propagation.
- Part 100 Agent panel split: `AgentPanel` now composes the Agents page while `AgentFileScanCard` and `AgentProfileCards` own scan preview and custom profile lifecycle UI; workflow doctor now includes Part 100+ directories.
- Part 101 OpenClaw-inspired memory system: local SQLite memories, Memory Core Agent, `/memory` API, CLI/UI, and bounded default LLM recall are now integrated without external memory services.
- Part 102 memory UTF-8 hardening: memory title derivation and LLM context compaction now preserve Chinese/multibyte text instead of byte-slicing it.
- Part 103 LLM memory recall UI: the LLM page now has a per-request `Use Memory` toggle and displays recalled memories returned by `/llm/chat`.
- Part 104 Memory scope/kind UI controls: the Memory page now creates scoped entries and searches with optional scope/kind filters using the existing backend contract.
- Part 105 memory recall/filter hardening: memory kind filters normalize before querying, and tests now prove LLM memory recall can be disabled per request.
- Part 106 memory LLM test simplification: memory chat tests share one fake-provider harness while preserving injection and opt-out assertions.
- Part 107 final verification evidence compaction: `verification_evidence.md` now centers on current handoff evidence, recent MAGI evidence, and residual scope notes.
- Part 108 smoke frontend source check split: frontend source-marker checks moved from `scripts/smoke.sh` to `scripts/frontend-source-smoke.py`.
- Part 109 frontend source smoke target: `make frontend-source-smoke` runs the helper directly, and doctor checks the helper executable bit.
- Part 110 dashboard primitive simplification: Memory, Agent Profile, LLM, Telegram, S3, and Bitwarden panels now share text-field/status-row primitives without changing routes, labels, or secret handling.
- Part 111 dashboard secret-field simplification: LLM API key, Telegram Bot token, and S3 secret access key inputs now share the same password/visibility-toggle primitive while preserving save payload ownership.
- Part 112 dashboard inline-state simplification: settings, memory, and Agent profile panels now share inline action-status rendering while each caller still owns labels and state transitions.
- Part 113 dashboard inline-state completion: Agent scan and Command copy feedback now use the shared inline-state primitive while keeping scan summaries and clipboard writes local.
- Part 114 dashboard primitive smoke hardening: frontend source smoke now directly fetches `DashboardPrimitives.tsx` and checks the shared primitive exports introduced by the simplification pass.
- Part 115 dashboard secret-field render hardening: frontend render-check now asserts the shared LLM, Telegram Bot, and S3 secret-field show-button labels in rendered output.
- Part 116 dashboard config-section simplification: LLM, Telegram Bot, and S3 settings now share `DashboardConfigSection` for runtime-config save scaffolding while preserving per-panel handlers and disabled states.
- Part 117 dashboard settings-card shell simplification: LLM, Telegram Bot, S3, and Bitwarden settings now share `DashboardSettingsCard` for title/status shell while preserving per-panel readiness logic.
- Part 118 dashboard status-grid simplification: LLM, Telegram Bot, S3, and Bitwarden settings now share `DashboardStatusGrid` for repeated status-row layout while preserving per-panel status semantics.
- Part 119 Agent Registry usage entry points: built-in Agent rows now open Memory, LLM, Telegram Bot, or Command workflows while custom Agent Profiles remain non-executing descriptors.
- Part 120 Memory Agent scope shortcuts: the Memory page now derives Global and `agent:<id>` scope buttons from current Agent descriptors and fills create/search scopes together.
- Part 121 Agent profile template command: the Command page now includes a copyable safe local Agent profile template plus scan preview/import/readback commands.
- Part 122 Agent-scoped Memory command examples: the Command page now shows create/search examples using `agent:s3-backup-server` with the existing Memory API.
- Part 123 LLM scoped memory recall: `/llm/chat` now accepts optional `memory_scope`, LLM Chat exposes shared Memory Scope controls, and omitted scope preserves existing all-memory recall.
- Part 124 Agent Registry memory scope contract: Agent descriptors now include non-secret `memory_scope`, and Memory/LLM controls consume that registry field.
- Part 125 audited Memory Forget lifecycle: stale memories can be removed with `DELETE /memory/{id}` and the Memory page's two-step Forget control, with audit evidence.
- Part 126 CLI Memory Forget parity: `memory forget ID [REASON]` uses the same audited store path, keeping terminal usage aligned with Web/API memory hygiene.
- Part 127 CLI Agent-scoped Memory flow: `memory add/list/search/context` accept `--scope` and filter-capable commands accept `--kind`, so terminal workflows can target an Agent without curl.
- Part 128 copyable Memory IDs: Memory rows expose the full ID plus a copy action so Web search results feed API/CLI commands directly.
- Part 129 copyable Agent memory scopes: Agent Registry rows expose `memory_scope` through shared copy UI, and Memory rows reuse the same primitive.
- Part 130 CLI test split: Memory CLI tests now live in `memory_cli_test.go`, leaving `main_test.go` focused on Agent preview and shared test helpers.
- Part 131 Agent scan preview memory scopes: read-only scan preview profiles include the resulting `memory_scope`, and the scan card renders it copyable before import.
- Part 132 Agent Registry code split: `agents.go` owns routes/scan/lifecycle handlers, while `agents_registry.go` owns Registry assembly and descriptor construction.
- Part 133 Agent scan preview diagnostics: live smoke validates preview memory scope shape when profiles are present, and review-status reports preview scope counts.
- Part 134 self-contained Agent scan memory-scope smoke: smoke now creates a temporary non-secret Agent profile and proves CLI preview returns `agent:custom-file-lab-server-ops` even when the configured Agent directory is empty.
- Part 135 Agent scan empty-state workflow: empty scan previews now show a distinct `No profiles` state and jump to the Commands page profile template through shared dashboard hash navigation.
- Part 136 render-check fixture split: large Agent, LLM, and Memory SSR fixtures now live in `render-check-fixtures.mjs`, keeping `render-check.mjs` focused on assertions.
