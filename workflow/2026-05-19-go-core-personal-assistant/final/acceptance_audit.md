# Acceptance Audit

## Audit Position

This audit separates engineering readiness from final user acceptance. The implementation is ready for review on the current feature branch, but the active thread goal remains open until the user explicitly accepts it.

## Current Runtime Evidence

- Branch: `feature/go-core-personal-assistant`
- Latest committed Part at this audit: Part 163
- Primary command: `make acceptance-live CHECK_LLM=0 PYTHON=.venv/bin/python`
- Review command: `make review-status PYTHON=.venv/bin/python`
- Go core: `http://127.0.0.1:18789`
- Python executor: `http://127.0.0.1:8000`
- Frontend: `http://127.0.0.1:5173`

## Requirement Matrix

| Requirement | Evidence | Current Status |
|---|---|---|
| Use outline-guided incremental workflow | `workflow/2026-05-19-go-core-personal-assistant/00_goal.md` through `part_155/*`; `make workflow-doctor` | Verified |
| Keep final acceptance audit current | `scripts/workflow-doctor.sh` requires `final/acceptance_audit.md` to mention the latest Part | Verified |
| Make final audit discoverable from terminal status | `make review-status` prints `acceptance_audit` and `final_user_acceptance_state` | Verified |
| Follow MAGI inspect/execute/improve loop | Every Part has `contract.md`, `task.md`, `implementation.md`, `review.md`, and `summary.md` | Verified |
| Initialize Git and use a feature branch | `git status --short --branch` reports `feature/go-core-personal-assistant` | Verified |
| Go owns stable gateway core | `go-core/internal/*`, `go-core/cmd/researchops-gateway`, Go tests | Verified |
| Go test files remain reviewable (`part_94`) | `agents_test.go` was split into built-in registry tests and `agents_profiles_test.go` profile lifecycle/scan tests; Go tests pass | Verified |
| Python remains executor/tool runtime | `src/researchops_gateway/api.py`, `/executor/capabilities`, executor smoke | Verified |
| SQLite remains durable store | Go store package, Python legacy store, `/status` task/queue counts | Verified |
| Store package remains extensible (`part_149`) | `store.go` owns DB lifecycle/health while `tasks.go`, `audit.go`, `ids.go`, and `schema.go` own focused storage responsibilities | Verified |
| CLI is present | `go-core/cmd/researchops-gateway/main.go`, `make go-status` | Verified |
| Telegram Bot entry point exists | `go-core/internal/telegram`, `make telegram-check`, `make telegram-bot` | Verified with local preflight |
| Telegram local setup is safe | `telegram check` is redacted and rejects malformed token formats | Verified |
| OpenAI-compatible LLM client exists | `go-core/internal/llm`, `make llm-check`, `/llm/chat` validation smoke | Verified without live key |
| LLM provider selection is compatible and optional (`part_147`) | LLM supports `openai-compatible` `/v1/chat/completions`, `openai-responses` `/v1/responses`, and `local-codex`; Local Codex uses read-only ephemeral `codex exec` and does not require API credentials | Verified |
| LLM provider code remains extensible (`part_148`) | Shared dispatch stays in `client.go`, while OpenAI Chat, OpenAI Responses, and Local Codex implementations live in focused provider files | Verified |
| Local Codex status is provider-aware (`part_151`) | `llm.CheckConfigWithProvider`, `/status.llm`, and `make llm-check` report API key/base URL flags as false for `local-codex` while keeping optional model override status | Verified |
| LLM provider rejection reasons are preserved (`part_152`) | OpenAI Chat/Responses paths extract upstream JSON `error.message`, `message`, or `detail`; frontend generic mapping only applies to status-only errors | Verified |
| LLM chat can use memory (`part_101`) | Server tests prove `/llm/chat` injects bounded relevant memory before the user prompt and supports per-request opt-out through `include_memory:false` | Verified |
| User-supplied LLM provider/model reflected | `.env.example`, docs, Go defaults, `/status.config.llm_model=gpt-5.5` | Verified |
| Python FastAPI backend remains available | Python tests and Go executor capability smoke | Verified |
| Pending queue jobs can be canceled (`part_76`) | `POST /queue/jobs/{id}/cancel`, CLI `queue cancel`, Queue UI cancel action, and Go tests cover pending-only cancellation | Verified |
| React/Vite frontend exists | `frontend/`, `npm run build`, live frontend smoke | Verified |
| Frontend App shell remains reviewable (`part_97`) | Dashboard data orchestration moved to `useGatewayDashboard`; `App.tsx` stays focused on navigation and panel composition; build/render checks pass | Verified |
| Frontend smoke follows hook boundary (`part_98`) | Smoke fetches `useGatewayDashboard.ts` and validates Agent API wiring after the App split | Verified |
| Frontend dashboard actions remain simple and safe (`part_99`) | `useGatewayDashboard` uses shared action wrappers for busy/error state while preserving rethrowing config/Agent actions and quiet ordinary button actions | Verified |
| Frontend dashboard repeated helpers are simplified (`part_110`) | `DashboardPrimitives.tsx` owns shared text-field/status-row UI used by Memory, Agent Profile, LLM, Telegram, S3, and Bitwarden panels; render/build/source smoke pass | Verified |
| Frontend secret inputs remain consistent (`part_111`) | `DashboardSecretField` owns password masking and show/hide controls for LLM API key, Telegram Bot token, and S3 secret key while panels still own save payloads | Verified |
| Frontend action feedback is simplified (`part_112`) | `DashboardInlineStateText` renders inline action feedback for settings, Memory, and Agent Profile panels while callers keep labels/state transitions | Verified |
| Frontend scan/copy feedback is simplified (`part_113`) | Agent scan and Command copy feedback use `DashboardInlineStateText`; summaries and clipboard behavior remain component-owned | Verified |
| Frontend primitive boundary is smoke-verified (`part_114`) | `make frontend-source-smoke` fetches `DashboardPrimitives.tsx` and requires shared field/status/secret/inline-state primitive markers | Verified |
| Frontend secret-field render labels are verified (`part_115`) | `npm run render-check` asserts `Show API key`, `Show bot token`, and `Show secret access key` on the pages using `DashboardSecretField` | Verified |
| Frontend settings save scaffolding is simplified (`part_116`) | `DashboardConfigSection` owns the shared runtime-config section and `Save Config` button while LLM, Telegram Bot, and S3 panels keep their own save handlers and disabled conditions | Verified |
| Frontend settings-card shell is simplified (`part_117`) | `DashboardSettingsCard` owns the shared settings-card title, status badge, and content grid while LLM, Telegram Bot, S3, and Bitwarden panels keep their own readiness logic | Verified |
| Frontend settings status-grid layout is simplified (`part_118`) | `DashboardStatusGrid` owns repeated status-row grid classes while LLM, Telegram Bot, S3, and Bitwarden panels keep their own status values and readiness logic | Verified |
| Agent Registry usage flow is improved (`part_119`) | Built-in Agent rows expose safe UI entry points for Memory, LLM, Telegram Bot, and Command workflows; custom Agent Profiles remain registry-only | Verified |
| Agent Registry actions target owned settings (`part_150`) | S3 and Bitwarden built-in Agent rows now target `#agents:s3-config` / `#agents:bitwarden-config` sections instead of making Command the primary settings path | Verified |
| Agent-scoped memory flow is improved (`part_120`) | Memory page derives `Agent Scope` shortcuts from current Agent descriptors and fills both create-memory scope and search scope without changing backend memory or Agent execution contracts | Verified |
| Agent profile create/scan flow is easier to use (`part_121`) | Command page exposes an `Agent Profile Template Command` that creates an ignored non-secret `*.local.json` profile and runs existing scan preview/import/readback commands | Verified |
| Agent scan commands are easier from repo root (`part_161`) | `make agents-preview` and `make agents-scan` wrap CLI preview/import from the repository root, the Command page renders both commands, and isolated-db preview/import checks pass | Verified |
| Agent-scoped terminal memory flow is documented (`part_122`) | Command page Memory examples include `agent:s3-backup-server` create/search commands using existing `/memory` endpoints and no secrets | Verified |
| LLM Chat can use Agent-scoped memory (`part_123`) | `/llm/chat` accepts optional `memory_scope`, Go tests prove scoped recall only injects the requested Agent scope, and LLM Chat renders shared Memory Scope controls | Verified |
| Agent Registry exposes memory scope (`part_124`) | `GET /agents` returns non-secret `memory_scope` values for built-in and custom descriptors, smoke checks representative scopes, and frontend controls prefer the registry field | Verified |
| Stale memories can be forgotten (`part_125`) | `DELETE /memory/{memory_id}` removes local memory with `forget_memory` audit evidence, and the Memory page exposes a two-step Forget control | Verified |
| CLI memory forget parity exists (`part_126`) | `memory forget ID [REASON]` uses the same audited store path as Web/API, and the Command page exposes a copyable local command | Verified |
| CLI Agent-scoped memory flow exists (`part_127`) | `memory add/list/search/context` accept `--scope`, and filter-capable commands accept `--kind`, with CLI tests and Command page examples | Verified |
| Memory IDs are usable from the UI (`part_128`) | Memory rows show the full ID and a copy-ID control for API/CLI commands | Verified |
| Agent memory scopes are usable from the UI (`part_129`) | Agent Registry rows show copyable `memory_scope` values through shared copy UI | Verified |
| CLI tests remain reviewable (`part_130`) | Memory CLI tests live in `memory_cli_test.go`, separate from Agent preview tests | Verified |
| Agent scan preview exposes memory scopes (`part_131`) | `GET /agents/scan` and CLI `agents preview` include resulting non-secret `memory_scope`, and the scan card renders it copyable | Verified |
| Agent server code remains reviewable (`part_132`) | `agents.go` route/scan handlers are split from `agents_registry.go` descriptor construction | Verified |
| Agent scan preview memory scopes are live-diagnosed (`part_133`) | Smoke validates preview `memory_scope` shape when profiles exist, and review-status reports preview scope fields | Verified |
| Agent scan memory-scope smoke is self-contained (`part_134`) | Smoke creates a temporary non-secret Agent profile fixture and asserts CLI preview returns `agent:custom-file-lab-server-ops` without importing it | Verified |
| Empty Agent scan has a next action (`part_135`) | Empty scan previews render `No profiles detected` and an `Open Commands` action to the local Agent profile template | Verified |
| Frontend render-check remains maintainable (`part_136`) | Large Agent/LLM/Memory SSR fixtures moved to `render-check-fixtures.mjs`; render-check still covers the same markers | Verified |
| Agent CLI remains extensible (`part_137`) | Agent subcommands moved from `main.go` into `agents.go` without changing scan/add/edit/archive/restore behavior | Verified |
| Memory context filters by kind (`part_138`) | `/memory/context` accepts optional `kind`, and server tests prove kind-filtered context excludes other kinds | Verified |
| Telegram plain text is chat (`part_139`) | Telegram handler tests prove normal text calls LLM chat and does not create tasks; `/task <title>` creates tasks explicitly | Verified |
| Telegram chat uses Agent-scoped memory (`part_140`) | Telegram handler tests seed global and `agent:telegram-interface` memories, then prove only the Telegram Interface Agent memory is injected into ordinary chat | Verified |
| Telegram command menu is discoverable (`part_141`) | Bot tests prove `setMyCommands` registration payload and error reporting; handler tests prove `/help` and `/tools` replies | Verified |
| Telegram command menu can be verified (`part_146`) | `telegram commands` / `make telegram-menu-check` calls `getMyCommands`, reports registered/expected/missing/unexpected command names, and tests prove mismatch detection plus token redaction | Verified |
| Telegram can switch LLM backend (`part_163`) | `/llm` shows the active provider, `/llm chat` / `/llm responses` / `/llm codex` switch OpenAI Chat, OpenAI Responses, or Local Codex through shared LLM config save logic, and replies do not return API keys | Verified |
| Web LLM chat stays focused (`part_147`, `part_150`) | The LLM page keeps `Use Memory` and recalled-memory display but no longer exposes Agent Memory Scope controls; render-check now blocks `Memory Scope` and `Agent Scope`; API callers can still send `memory_scope` | Verified |
| Tasks can be deleted and statuses are readable (`part_142`) | Store/server tests prove `DELETE /tasks/{id}` removes tasks with audit evidence; render-check proves task states render as natural-language labels | Verified |
| Web task deletion passes browser preflight (`part_152`) | CORS allows `DELETE`, and server tests cover `OPTIONS /tasks/{id}` with `Access-Control-Request-Method: DELETE` | Verified |
| Web API network failures are actionable (`part_153`) | Frontend wraps `fetch` exceptions with the Gateway URL and browser detail, render-check asserts the markers, and HTTP responses still use provider-aware error handling | Verified |
| Local Codex settings do not send remote credentials (`part_154`) | LLM settings payload construction omits `base_url` and `api_key` for `local-codex`; render-check validates fields and payload shape | Verified |
| Telegram restart and LLM auth recovery exist (`part_155`) | `/restart` is registered, `make telegram-menu-sync` reports no missing commands, Telegram maps status-only LLM auth errors to guidance, and targeted Go tests pass | Verified |
| Telegram restart covers all local services (`part_156`) | `make local-restart` includes the managed Telegram bot, `local-status` reports `telegram_bot_managed`, and Telegram `/restart` queues a delayed all-service restart after replying | Verified |
| Review status exposes Telegram process ownership (`part_157`) | `make review-status` prints `telegram_bot_pid` and `telegram_bot_managed` alongside Go/Python/Web pid ownership | Verified |
| Telegram no-reply diagnostics are visible (`part_159`) | `make local-status` and `make review-status` print `telegram_bot_log_file` and `telegram_bot_recent_error` without exposing Telegram token values | Verified |
| Status diagnostics stay maintainable (`part_160`) | `local-stack-status.sh` and `review-status.sh` share pid/log helper functions while preserving existing status field names | Verified |
| Telegram slow replies are diagnosable (`part_162`) | The bot logs timestamped polling errors plus per-update `handler_ms`, `send_ms`, and `total_ms`, plain chat sends non-blocking `typing` feedback while LLM generation runs, and local measurement identified `local-codex` chat generation as the dominant delay | Verified |
| LLM and Telegram status errors are readable (`part_142`) | Frontend API unwraps backend error JSON and maps LLM 401/403/404 to guidance; Telegram handler test proves `/status` is a readable summary | Verified |
| Local Codex auth guidance is distinct (`part_150`) | Frontend error mapping recognizes Local Codex unauthorized output and points to Codex CLI credentials rather than LLM API key storage | Verified |
| Telegram can explicitly manage scoped memory (`part_143`) | Telegram handler tests prove `/remember` creates `agent:telegram-interface` memory and `/memory` excludes global memories | Verified |
| Telegram can forget scoped memory (`part_144`) | Telegram handler tests prove `/forget <id>` deletes only `agent:telegram-interface` memory and leaves similarly matched global memories untouched | Verified |
| Telegram command code remains extensible (`part_145`) | Telegram memory helpers live in `telegram_memory.go`, keeping `telegram.go` focused on routing/status/help/tools while the same handler tests pass | Verified |
| Frontend keeps Overview free of Agent settings forms | `npm run render-check` renders `/` and asserts `Telegram Bot Settings` is absent | Verified |
| Frontend rendered output exposes dedicated Telegram settings page | `npm run render-check` renders `/#telegram` / `?tab=telegram` with Telegram Bot Settings and asserts `/#agents` does not render that settings form | Verified |
| Frontend exposes LLM settings/chat path | `LLMPanel` shows runtime readiness, base URL host, model, save controls, and chat; Command page owns `make llm-check` | Verified |
| Go exposes backend Agent Registry (`part_75`) | `GET /agents` returns redacted descriptors for core, LLM, Telegram, S3 Backup Server, and Bitwarden SSH Ops agents | Verified |
| Frontend exposes Agent global settings path | `AgentPanel` consumes `/agents` and renders Agent Registry, LLM/Telegram descriptors, Agent scan, S3 Backup Server Agent settings, and Bitwarden SSH Ops Agent readiness on `/#agents` | Verified |
| Frontend Agent panel remains extensible (`part_100`) | `AgentPanel` owns page composition while `AgentFileScanCard` owns scan preview and `AgentProfileCards` owns custom profile lifecycle UI; render-check still verifies the public panel behavior | Verified |
| OpenClaw-style local memory exists (`part_101`) | SQLite `memories`, `/memory` APIs, CLI `memory` commands, Memory page, and Memory Core Agent provide durable local memory with keyword recall | Verified |
| Memory handles Chinese text safely (`part_102`) | Store/server tests prove derived memory titles and compacted LLM memory context remain valid UTF-8 after truncation | Verified |
| LLM memory recall is visible and controllable (`part_103`) | Frontend LLM chat sends `include_memory`, exposes a `Use Memory` toggle, and render-check proves recalled memory rows render | Verified |
| Memory scope/kind controls are exposed (`part_104`) | Frontend API sends optional `scope`/`kind` filters, Memory page creates scoped entries, and render-check proves filter controls render | Verified |
| Memory opt-out and kind filtering are regression-tested (`part_105`) | Go tests prove `include_memory:false` avoids system memory injection and mixed-case kind filters match normalized stored kinds | Verified |
| Memory LLM tests remain maintainable (`part_106`) | Shared test harness removes duplicated fake-provider setup while keeping injection and opt-out assertions | Verified |
| Dedicated LLM/Telegram config save works (`part_79`, `part_85`) | `/agent/config/llm`, `/agent/config/telegram`, `/#llm`, and `/#telegram` save controls persist ignored `.env` values without returning API keys or Bot tokens | Verified |
| Saved S3/Telegram/LLM configs are usable (`part_90`) | Go tests prove saved S3 config is ready for local check, saved Telegram config passes preflight/status, and saved LLM config drives `/llm/chat` against a fake provider | Verified |
| LLM runtime status is visible (`part_91`) | `/status.llm`, LLM Settings runtime rows, smoke assertions, and review-status fields expose redacted runtime readiness without API key values | Verified |
| Telegram settings duplication removed (`part_85`) | Render check asserts `Telegram Bot Settings` is absent from Overview and Agents pages while present under Telegram Bot | Verified |
| Custom Agent Profiles are supported (`part_78`) | SQLite `agent_profiles`, `POST /agents`, CLI `agents add/list`, and frontend `Create Agent Profile` create non-secret non-executing registry entries | Verified |
| Local Agent profile files can be scanned (`part_86`) | `RESEARCHOPS_AGENT_PROFILE_DIR`, `POST /agents/scan`, CLI `agents scan`, Make targets, scanner tests, server tests, and frontend `Scan Agents` import descriptor-only JSON files with stable `file-*` IDs | Verified |
| Local Agent scan can be previewed (`part_87`) | `GET /agents/scan`, frontend `Agent File Scan`, `make review-status` scan fields, and smoke preview shape checks expose file counts/errors without importing profiles | Verified |
| Local Agent scan preview identifies profiles (`part_88`) | `Agent File Scan` renders detected profile rows with profile name, kind/capability, and source file; render-check asserts the row content | Verified |
| CLI Agent scan preview is non-mutating (`part_89`) | `agents preview [DIR]` returns detected profiles and the CLI test verifies `agents list` stays empty until import | Verified |
| Custom Agent Profiles can be edited (`part_82`) | `POST /agents/{id}`, CLI `agents update`, frontend custom-row edit action, and Go tests update descriptors without mutating built-in Agents | Verified |
| Custom Agent Profiles can be archived (`part_80`) | `POST /agents/{id}/archive`, CLI `agents archive`, frontend custom-row archive action, and Go tests disable profiles without deleting rows or affecting built-in Agents | Verified |
| Custom Agent Profiles can be restored (`part_83`) | `GET /agents/archived`, `POST /agents/{id}/restore`, CLI `agents archived` / `agents restore`, frontend restore action, and Go tests restore archived profiles without mutating built-ins | Verified |
| Archived Agent Profile diagnostics exist (`part_84`) | `make review-status` prints `agent_archived_profiles`, and smoke validates `/agents/archived` list shape and secret hygiene | Verified |
| Frontend page ownership matches user correction (`part_85`) | Render/smoke checks cover Command page local checks, LLM settings on LLM, Telegram settings on Telegram Bot, Core Gateway Agent on Overview, Agent scan on Agents, and removed S3 Backup page | Verified |
| Custom Agent lifecycle UI is render-verified (`part_81`-`part_83`) | `frontend/scripts/render-check.mjs` directly renders `AgentPanel` and verifies custom rows show edit/archive/restore while built-in rows do not | Verified |
| Bitwarden SSH Ops Agent preflight is safe (`part_77`) | `ops.bitwarden`, `make bitwarden-check`, and `/agents` expose SSH agent readiness flags without returning `BW_SESSION` | Verified |
| Part 74/85 preserves S3 ownership boundary | S3 config save is under `S3 Backup Server Agent`; standalone S3 Backup page is removed | Verified |
| S3 backup config preflight is safe | `make s3-check` reports endpoint/bucket/credential flags without printing secret values | Verified |
| S3 backup config can be saved from UI | Frontend `Save Config` calls Go `/agent/config/s3`; Go writes ignored `.env`, updates runtime status, and syncs Python executor while read responses omit key values | Verified |
| S3 backup evidence check exists | Python executor capability `s3-backup-check` performs signed read-only S3 HEAD/list checks with local credentials | Verified with local HTTP tests |
| S3 backup evidence can still be queued safely | `s3-backup-check` remains available through CLI or Queue after checking S3 Backup Server Agent readiness | Verified |
| Stale Python executor guard exists | `start-local-stack.sh` fails if the ready Python executor lacks required `s3-backup-check` capability; smoke asserts capability presence | Verified |
| Tests and no-secret acceptance pass | `make acceptance-live CHECK_LLM=0 PYTHON=.venv/bin/python` | Verified |
| Final test evidence avoids stale exact counts (`part_95`) | Final handoff files use `Python tests passed`; workflow doctor rejects stale exact-count wording in current final files | Verified |
| Final line-count evidence avoids stale exact counts (`part_96`) | Final output uses responsibility/threshold wording, while `08_file_size_audit.md` owns current line counts and workflow doctor rejects stale final-output phrases | Verified |
| Workflow doctor covers Part 100+ directories (`part_100`) | `scripts/workflow-doctor.sh` discovers numeric part directories with version sorting instead of a two-digit glob | Verified |
| Local stack avoids stale Go core after memory feature (`part_101`) | `start-go-core.sh` restarts managed stale Go cores that are ready but missing the required `/memory` route | Verified |
| Secrets are not committed | `.env` ignored; secret grep scan returns no matches | Verified |
| Secret scan is repeatable | `make secret-scan` and `make doctor` use `scripts/secret-scan.sh` | Verified |
| Final output remains reviewable (`part_93`, `part_107`, `part_158`) | `final_output.md` is a short checklist/index, `verification_evidence.md` holds current handoff evidence, `recent_magi_evidence.md` summarizes recent MAGI evidence, and workflow doctor requires all three | Verified |
| Smoke script remains reviewable (`part_108`) | Frontend source marker checks moved to `scripts/frontend-source-smoke.py`; `make smoke` and handoff still pass | Verified |
| Frontend source smoke is directly runnable (`part_109`) | `make frontend-source-smoke` passes and doctor checks the helper executable bit | Verified |
| Final handoff command exists | `make handoff-check` runs live acceptance, review status, secret scan, and clean worktree check | Verified |
| Final user acceptance occurred | User has not explicitly accepted the project in this thread | Pending |

## Known Pending User Inputs

- `RESEARCHOPS_S3_*` backup target credentials are not configured in the current local environment.
- `SSH_AUTH_SOCK` / `RESEARCHOPS_SSH_AUTH_SOCK` may not point to a Bitwarden SSH Agent socket in the current local environment.
- Live Telegram polling, credentialed provider S3 checks, and real remote SSH operations require local secrets or operator scope and are intentionally outside no-secret automated acceptance.

## Decision

Engineering readiness is verified for the no-secret local acceptance path. The active goal should not be marked complete until the user explicitly accepts the result or supplies the requested credentialed acceptance scope.
