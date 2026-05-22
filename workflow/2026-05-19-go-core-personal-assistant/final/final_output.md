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
| Tests | Python tests passed, Go tests passed, frontend build passed | Done |
| Final test evidence wording | Final files use `Python tests passed` and workflow doctor rejects stale exact-count wording | Done |
| Final line-count evidence wording | Final files avoid stale exact line counts; `08_file_size_audit.md` owns current file-size numbers | Done |
| Branch commit | `feat: add go core personal assistant` on `feature/go-core-personal-assistant` | Done |
| Go queue dispatch to Python executor | `POST /queue/dispatch`, CLI `queue dispatch`, live dispatch success | Done |
| User-provided LLM base URL/model/key | Used via local process environment; not committed; live `/llm/chat` returned `API_OK` | Done |
| Go executor capabilities proxy | `GET /executor/capabilities`, CLI `executor capabilities`, frontend Queue selector | Done |
| Memory Core Agent | `/agents` exposes `memory-core` with `/memory` work route and no remote execution capability | Done |
| File-size governance | Go store responsibilities are split across focused files and remain below the workflow file-size threshold | Done |
| Agent server test split | `agents_test.go` now covers built-in registry status while `agents_profiles_test.go` covers custom profile lifecycle, scan, and write safety | Done |
| Queue drain and optional worker | `POST /queue/drain`, CLI `queue drain`, opt-in worker config, live bounded drain | Done |
| Frontend file-size governance | Dashboard panels are extracted from `App.tsx`, keeping the frontend shell below the workflow file-size threshold | Done |
| Frontend dashboard orchestration split | `useGatewayDashboard` owns API state/actions while `App.tsx` owns navigation and panel composition | Done |
| Frontend smoke hook alignment | Smoke checks `useGatewayDashboard.ts` for Agent API wiring after the App split | Done |
| Frontend dashboard action simplification | `useGatewayDashboard` now shares busy/error action wrappers while preserving current failure propagation behavior | Done |
| Frontend Agent panel split | `AgentPanel` composes the Agents page while scan preview and custom profile lifecycle UI live in focused components | Done |
| OpenClaw-inspired memory system | SQLite-backed Memory Core Agent, `/memory` API, CLI commands, Memory page, and bounded LLM memory recall added | Done |
| Memory UTF-8 safety | Derived memory titles and LLM memory-context snippets preserve Chinese/multibyte text after truncation | Done |
| LLM memory recall control | Web LLM Chat has a `Use Memory` toggle and displays recalled memory entries returned by `/llm/chat` | Done |
| Memory scope/kind controls | Web Memory page creates scoped entries and searches with optional scope/kind filters | Done |
| Memory recall/filter hardening | Backend tests cover `include_memory:false` and mixed-case memory kind filters | Done |
| Memory LLM test simplification | Shared test harness keeps memory chat coverage while reducing duplicate setup | Done |
| Final verification evidence compaction | `verification_evidence.md` now focuses on current handoff evidence, while `recent_magi_evidence.md` summarizes recent MAGI verification history | Done |
| Smoke script simplification | Frontend source-marker checks are split into `scripts/frontend-source-smoke.py` while `make smoke` behavior is preserved | Done |
| Frontend source smoke target | `make frontend-source-smoke` runs the focused helper directly, and doctor guards its executable bit | Done |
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
| Server test split | Go server queue, status, Agent registry, and Agent profile tests are split into focused files below the workflow file-size threshold | Done |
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
| Part 100 workflow continuity | `workflow-doctor` discovers numeric Part directories with version sorting, so `part_100` and later Parts are checked | Done |
| Part 102 memory hardening | Chinese memory text remains valid UTF-8 in title derivation and LLM context compaction tests | Done |
| Part 103 LLM memory UI | Frontend render-check covers the `Use Memory` control and recalled memory row rendering | Done |
| Part 104 Memory filters | Frontend render-check covers Memory scope/kind filter controls | Done |
| Part 105 memory regression tests | Go tests cover LLM memory opt-out and normalized kind filtering | Done |
| Part 106 memory test refactor | Memory chat tests use one fake-provider harness and remain below file-size thresholds | Done |
| Part 107 evidence compaction | Workflow doctor checks the condensed verification evidence headings | Done |
| Part 108 smoke split | `scripts/smoke.sh` is below the split threshold and delegates frontend source checks to a focused helper | Done |
| Part 109 focused smoke target | Frontend source smoke has a direct Make target and executable-bit guard | Done |
| Part 110 dashboard primitive simplification | Repeated Memory/Agent/LLM/Telegram/S3/Bitwarden field and status helpers now share one frontend primitive module | Done |
| Part 111 dashboard secret-field simplification | LLM, Telegram, and S3 secret inputs share one password/visibility primitive while preserving per-panel save payloads | Done |
| Part 112 dashboard inline-state simplification | Settings, Memory, and Agent Profile action feedback uses one shared inline-state renderer with caller-owned labels | Done |
| Part 113 dashboard inline-state completion | Agent scan and Command copy feedback now use the same inline-state renderer without changing scan/copy behavior | Done |
| Part 114 dashboard primitive smoke hardening | Frontend source smoke directly checks `DashboardPrimitives.tsx` and its shared primitive markers | Done |
| Part 115 dashboard secret-field render hardening | Frontend render-check asserts LLM, Telegram Bot, and S3 shared secret-field show-button labels | Done |
| Part 116 dashboard config-section simplification | LLM, Telegram Bot, and S3 settings share the runtime-config save section while preserving per-panel save logic | Done |
| Part 117 dashboard settings-card shell simplification | LLM, Telegram Bot, S3, and Bitwarden settings share the card title/status shell while preserving per-panel readiness logic | Done |
| Part 118 dashboard status-grid simplification | LLM, Telegram Bot, S3, and Bitwarden settings share status-row grid layout while preserving per-panel status semantics | Done |
| Part 119 Agent usage entry points | Built-in Agent rows open Memory, LLM, Telegram Bot, or Command workflows while custom Agent Profiles remain non-executing | Done |
| Part 120 Memory Agent scope shortcuts | Memory page exposes Global and Agent-derived scope shortcuts for creating and searching `agent:<id>` memories without changing backend contracts | Done |
| Part 121 Agent profile template command | Command page exposes a safe local `*.local.json` profile template plus scan preview/import/readback commands | Done |
| Part 122 Agent-scoped Memory command examples | Command page shows create/search examples for `agent:s3-backup-server` memories through the existing Memory API | Done |
| Part 123 LLM scoped memory recall | `/llm/chat` supports optional `memory_scope`, LLM Chat exposes shared Memory Scope controls, and default recall remains all-scope | Done |
| Part 124 Agent Registry memory scope contract | `GET /agents` exposes non-secret `memory_scope`, and Memory/LLM controls prefer that descriptor field | Done |
| Part 125 audited Memory Forget lifecycle | `DELETE /memory/{id}` and the Memory page two-step Forget control remove stale memories with audit evidence | Done |
| Part 126 CLI Memory Forget parity | `memory forget ID [REASON]` gives the terminal the same audited memory hygiene path as Web/API | Done |
| Part 127 CLI Agent-scoped Memory flow | `memory add/list/search/context` can target Agent scopes from the terminal with `--scope` and `--kind` filters | Done |
| Part 128 copyable Memory IDs | Memory rows show the full ID and a copy button so Web search results can drive API/CLI commands | Done |
| Part 129 copyable Agent memory scopes | Agent Registry rows show copyable `memory_scope` values through shared copy UI | Done |
| Part 130 CLI test split | Memory CLI tests live in `memory_cli_test.go`, separate from Agent preview tests | Done |
| Part 131 Agent scan preview memory scopes | Scan preview profiles show the resulting copyable `memory_scope` before import | Done |
| Part 132 Agent Registry code split | Agent routes/scan handlers are separated from Registry descriptor construction | Done |
| Part 133 Agent scan preview diagnostics | Smoke and review-status now cover preview `memory_scope` diagnostics | Done |
| Part 134 self-contained Agent scan smoke | Smoke now proves CLI `agents preview` produces the expected custom Agent memory scope from a temporary non-secret profile | Done |
| Part 135 Agent scan empty-state workflow | Empty scan previews show `No profiles detected` and open the Commands page profile template path | Done |
| Part 136 render-check fixture split | Frontend SSR fixtures moved out of `render-check.mjs` so UI verification stays reviewable | Done |
| Part 137 Agent CLI command split | Agent CLI lifecycle handling moved out of `main.go` into `agents.go` | Done |
| Part 138 Memory context kind filtering | `/memory/context` now accepts `kind`, matching search and CLI context filters | Done |
| Part 139 Telegram normal chat behavior | Plain Telegram text now chats through LLM; task creation uses `/task <title>` | Done |
| Part 140 Telegram Agent-scoped memory | Telegram ordinary chat now recalls only `agent:telegram-interface` memory | Done |
| Part 141 Telegram command menu | Bot startup registers slash commands, and `/help`, `/commands`, `/tools` work in chat | Done |
| Part 142 Task deletion and readable status | Tasks can be deleted; task states, LLM errors, and Telegram `/status` now use readable text | Done |
| Part 143 Telegram memory commands | `/remember` and `/memory` manage Telegram-scoped memories without auto-recording chat | Done |
| Part 144 Telegram memory forget | `/memory` shows IDs and `/forget <id>` deletes only Telegram-scoped memories | Done |
| Part 145 Telegram memory helper split | Memory-specific Telegram helpers moved into `telegram_memory.go` to keep command routing small | Done |
| Part 146 Telegram menu verification | `make telegram-menu-check` compares Telegram server-side commands with the expected app menu | Done |
| Part 147 LLM provider compatibility | LLM can choose OpenAI Chat, OpenAI Responses, or Local Codex; Web LLM chat no longer exposes Agent Memory Scope | Done |
| Part 148 LLM provider code split | LLM dispatch remains in `client.go`, while OpenAI Chat, OpenAI Responses, and Local Codex implementations live in focused files | Done |
| Part 149 Store core split | Store lifecycle, tasks, audit, schema, and ID helpers now live in focused files without changing schema or APIs | Done |
| Part 150 Agent/LLM flow polish | S3 and Bitwarden Agent actions now stay on Agents, and Local Codex auth errors point to Codex credentials | Done |
| Part 151 Local Codex status | Local Codex readiness no longer reports remote API key/base URL configured flags as required | Done |
| Part 152 Runtime error clarity | LLM provider rejection details are preserved, and Web task deletion DELETE preflight is allowed | Done |
| Part 153 Frontend network clarity | Browser network failures now show the Gateway target URL and browser detail instead of only raw fetch wording | Done |
| Part 154 Local Codex settings boundary | Web LLM settings no longer send hidden remote API key/base URL fields when saving Local Codex | Done |
| Part 155 Telegram restart recovery | Telegram menu includes `/restart`; it restarts managed local services, refreshes Telegram runtime config/menu, and returns readable LLM auth guidance | Done |
| Part 162 Telegram reply latency diagnostics | Telegram bot logs per-update handler/send/total timings without message text and sends `typing` feedback for plain chat while LLM generation runs | Done |
| Part 163 Telegram LLM backend switch | Telegram `/llm` shows the current backend and `/llm chat`, `/llm responses`, `/llm codex` switch OpenAI Chat, OpenAI Responses, or Local Codex without exposing API keys | Done |
| Self-starting live acceptance | `make acceptance-live` starts/reuses the local stack before running no-secret acceptance | Done |
| Pre-acceptance status diagnostics | `make review-status` reports readiness plus false/unknown fields even when services are not reachable | Done |
| Local endpoint override consistency | Makefile host/port variables derive service URLs and Go bind address for local stack startup | Done |
| Go executor config evidence | `/status.config.python_executor_url`, `make review-status`, and smoke expose/verify the executor target used by Go core | Done |
| Local process ownership visibility | `make local-status` and `make review-status` show `*_managed` fields for Go core, Python executor, frontend, and Telegram bot | Done |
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
| Local Agent profile files | `RESEARCHOPS_AGENT_PROFILE_DIR`, `make agents-preview` / `make agents-scan`, CLI `agents preview` / `agents scan`, and `agents/README.md` document how to create `*.json` / ignored `*.local.json` profiles | Done |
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

Current command evidence and residual scope notes are maintained in `verification_evidence.md`; recent MAGI history is summarized in `recent_magi_evidence.md`.
