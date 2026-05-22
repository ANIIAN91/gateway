# Global State

## Current Stage

Part 163 Telegram LLM backend switch command.

## Completed Work

- Skill workflow loaded.
- Existing repository inspected.
- Existing Python tests passed: `.venv/bin/python -m pytest -q`.
- Git initialized on `main`.
- `.gitignore` added.
- Baseline commit created: `chore: baseline existing gateway`.
- Feature branch created: `feature/go-core-personal-assistant`.
- OpenClaw public architecture signals collected with Smart Search.
- Go core vertical slice implemented and tested.
- Python FastAPI executor backend implemented and tested.
- React/Vite frontend implemented and built successfully.
- Part 04 dispatch bridge implemented and live-verified.
- Part 05 executor capabilities bridge implemented and live-verified.
- Part 06 store job persistence split completed.
- Part 07 queue drain and opt-in worker implemented and live-verified.
- Part 08 frontend dashboard view split completed.
- Part 09 queue and worker observability implemented and verified.
- Part 10 database-backed status aggregation implemented and verified.
- Part 11 shared status payload builder implemented and verified.
- Part 12 frontend aggregate status metrics implemented and verified.
- Part 13 queue drain limit parsing fixed and verified.
- Part 14 hybrid Makefile commands implemented and verified.
- Part 15 operator runbook added.
- Part 16 Docker scope clarified in docs.
- Part 17 live acceptance smoke passed on current services.
- Part 18 acceptance checklist refreshed.
- Part 19 repeatable smoke command implemented and verified.
- Part 20 structured smoke assertions implemented and verified.
- Part 21 exact frontend and LLM smoke endpoint assertions implemented and verified.
- Part 22 local doctor command implemented and verified.
- Part 23 configurable doctor branch check implemented and verified.
- Part 24 generated-artifact doctor check implemented and verified.
- Part 25 unified offline verify target implemented and verified.
- Part 26 smoke array type assertion implemented and verified.
- Part 27 Go server tests split by behavior area.
- Part 28 post-split verify and smoke baseline recorded.
- Part 29 mid-goal completion audit recorded; goal remains active pending user acceptance.
- Part 30 LLM empty request validation implemented and targeted tests passed.
- Part 31 Go core background startup script implemented and doctor checked.
- Part 32 doctor Git executable-bit check implemented and doctor passed.
- Part 33 Go core background stop helper implemented; stop/start/smoke passed.
- Part 34 smoke now asserts empty LLM requests return HTTP 400 without requiring credentials.
- Part 35 Go core startup now loads ignored `.env` configuration without printing secrets.
- Part 36 Go core startup now aligns `RESEARCHOPS_DB_PATH` with repo-root `.env` semantics.
- Part 37 pre-acceptance snapshot recorded: verify, non-LLM smoke, live status, and LLM runtime caveat.
- Part 38 unified `make acceptance` target added and verified.
- Part 39 post-window completion audit recorded; engineering is acceptance-ready, user acceptance still missing.
- Part 40 user review packet added to make acceptance steps explicit.
- Part 41 quick review-status command added for user acceptance preflight.
- Part 42 review packet acceptance decision guidance added.
- Part 43 Telegram frontend settings/status surface implemented after user identified the missing UI.
- Part 44 Telegram bot settings UI clarified and live frontend smoke coverage added.
- Part 45 workflow integrity doctor added and wired into the normal doctor gate.
- Part 46 local stack start/stop/status scripts and self-starting acceptance target added.
- Part 47 review-status now reports false/unknown fields instead of failing when services are unreachable.
- Part 48 Makefile service URLs now derive from host/port variables and Go startup receives the matching bind address.
- Part 49 Go status now exposes `config.python_executor_url`, smoke asserts it, and local stack startup refuses mismatched ready Go processes.
- Part 50 local-status and review-status now show whether ready services are managed by local stack pid files.
- Part 51 smoke now verifies Go core's configured Python executor URL equals the expected acceptance URL.
- Part 52 local stack frontend startup now injects the current Go URL and smoke verifies the served frontend API base marker.
- Part 53 local-status and review-status now report whether Go core's configured Python executor URL matches the expected acceptance URL.
- Part 54 frontend overview now shows a Telegram Bot status/settings entry and supports direct `#telegram` deep links.
- Part 55 Go core now has a redacted `telegram check` local preflight and the frontend generated command runs it before long polling.
- Part 56 Makefile now provides `.env`-aware `telegram-check` and `telegram-bot` targets, and acceptance runs the preflight.
- Part 57 frontend Telegram generated commands now use the project-level Make targets, and explicit shell token/chat exports override empty `.env` values.
- Part 58 review-status now reports local Telegram preflight readiness alongside Go runtime Telegram status.
- Part 59 Go core and Makefile now provide redacted LLM local preflight, and review-status reports `llm_local_*` fields.
- Part 60 frontend LLM panel now shows runtime model and project-level `make llm-check` / credentialed acceptance commands.
- Part 61 root Overview now renders the full reusable Telegram Bot Settings card instead of only a status/link card.
- Part 62 Go/default docs now align LLM provider defaults to code.aniian.com / gpt-5.5, and status diagnostics show the runtime model.
- Part 63 Telegram local preflight now treats unrecognized token formats as not ready and review-status prints a redacted next step.
- Part 64 final acceptance audit matrix now separates engineering readiness from explicit user acceptance, and workflow doctor requires it.
- Part 65 workflow doctor now requires the final acceptance audit to mention the latest Part, preventing silent audit drift.
- Part 66 review-status now prints the final acceptance audit path and the pending user acceptance state.
- Part 67 Makefile and doctor now use a unified tracked secret scan covering LLM/OpenAI keys and Telegram bot token shapes.
- Part 68 Makefile now provides `handoff-check`, combining live acceptance, review status, secret scan, and a clean worktree requirement.
- Part 69 frontend verification now renders `/`, `/#telegram`, and `?tab=telegram` with Vite SSR to prove Telegram Bot Settings appears in React output.
- Part 70 S3/OSS backup configuration now has redacted Go status, `make s3-check`, review-status diagnostics, and frontend settings UI.
- Part 71 Python executor now provides read-only `s3-backup-check` evidence checking and local stack startup guards against stale executors missing required capabilities.
- Part 72 frontend S3 Backup Settings now enqueues `s3-backup-check` jobs directly with sanitized prefix/object key input.
- Part 73 S3 Backup Settings now saves S3/OSS config through Go `/config/s3`, persists ignored `.env` values, updates Go runtime status, and syncs Python executor runtime without returning credentials.
- Part 74 user correction moved S3 server config into the new Agents global settings page as S3 Backup Server Agent, added Agent Registry, and left `#backup` focused on evidence checks.
- Part 75 Go core now owns `GET /agents`, and the frontend Agents page consumes the backend registry while retaining static fallback rows for first render.
- Part 76 queue safety controls add pending-only job cancel and prevent the S3 Backup evidence page from enqueueing checks before S3 Agent readiness.
- Part 77 Bitwarden SSH Ops Agent now has local redacted readiness via `ops.bitwarden`, `make bitwarden-check`, backend Agent Registry status, and an Agents page settings card.
- Part 78 Agent Registry now supports SQLite-backed custom Agent Profiles through `POST /agents`, CLI `agents add/list`, and frontend `Create Agent Profile`.
- Part 79 user review fix adds `/agent/config/llm` and `/agent/config/telegram`; later Part 85 sets final UI ownership with LLM settings on LLM, Telegram settings on Telegram Bot, and no duplicate forms on Overview/Agents.
- Part 80 custom Agent Profiles can now be archived through API, CLI, and the Agents UI without deleting their audit trail or affecting built-in Agents.
- Part 81 frontend render-check now directly renders `AgentPanel` with custom and built-in rows to prove archive visibility is custom-only.
- Part 82 custom Agent Profiles can now be edited through API, CLI, and the Agents UI while built-in Agents remain immutable.
- Part 83 archived custom Agent Profiles can now be listed and restored through API, CLI, and the Agents UI.
- Part 84 review-status now reports `agent_archived_profiles` and smoke validates `/agents/archived` shape.
- Part 85 frontend page ownership now puts local commands on Command, LLM settings on LLM, Telegram settings on Telegram Bot, Core Gateway Agent on Overview, Agent scan/create lifecycle on Agents, and removes the standalone S3 Backup page.
- Part 86 Agent scan now imports local non-secret JSON profile files through `POST /agents/scan`, CLI `agents scan`, and the frontend `Scan Agents` button.
- Part 87 Agent scan now has a non-mutating `GET /agents/scan` preview, frontend scan diagnostics, review-status scan fields, and smoke preview shape checks.
- Part 88 Agent scan preview now renders detected profile rows in the Agents page before import.
- Part 89 CLI Agent scan preview adds `agents preview [DIR]` as a non-mutating terminal path before `agents scan`.
- Part 90 S3, Telegram Bot, and LLM config save tests now prove saved config usability without external providers.
- Part 91 Go `/status` now exposes redacted LLM runtime readiness, and frontend/review diagnostics render it.
- Part 92 final acceptance audit and workflow doctor now guard against stale page-ownership claims.
- Part 93 final command evidence is split from `final_output.md` into `final/verification_evidence.md` to keep final handoff files reviewable.
- Part 94 Agent server tests are split by built-in registry behavior vs custom profile lifecycle/scan/write safety.
- Part 95 final handoff files now use count-agnostic Python test wording, and workflow doctor rejects stale `Python 19 passed` in current final files.
- Part 96 final handoff files now avoid stale exact line-count claims and defer current counts to `08_file_size_audit.md`.
- Part 97 frontend dashboard API state and action handlers are split from `App.tsx` into `useGatewayDashboard`.
- Part 98 smoke now checks `useGatewayDashboard` for frontend Agent API wiring after the Part 97 split.
- Part 99 `useGatewayDashboard` now uses shared dashboard action wrappers to reduce repeated busy/error scaffolding while preserving error propagation semantics.
- Part 100 Agent frontend UI is split into page composition, scan preview, and custom profile lifecycle components; workflow doctor now covers three-digit Part directories.
- Part 101 OpenClaw-inspired Memory Core Agent adds local SQLite memories, search/context APIs, CLI/UI, and bounded LLM recall.
- Part 102 memory title and LLM context truncation now preserve UTF-8 for Chinese and other multibyte text.
- Part 103 LLM Chat now exposes a `Use Memory` per-request toggle and renders recalled memory entries returned by `/llm/chat`.
- Part 104 Memory page now creates scoped memories and searches with optional scope/kind filters.
- Part 105 memory search now normalizes kind filters, and tests prove `include_memory:false` suppresses LLM memory injection.
- Part 106 memory LLM tests now share a fake provider/App harness, reducing duplicated setup while keeping injection and opt-out assertions.
- Part 107 final verification evidence is condensed around current handoff evidence, recent MAGI evidence, and residual scope notes.
- Part 108 frontend source-marker smoke checks are split from `scripts/smoke.sh` into `scripts/frontend-source-smoke.py`.
- Part 109 `make frontend-source-smoke` runs the helper directly, and doctor checks its tracked executable bit.
- Part 110 frontend dashboard text-field and status-row helpers are shared across Memory, Agent Profile, LLM, Telegram, S3, and Bitwarden panels.
- Part 111 LLM, Telegram, and S3 settings now share the same dashboard secret-field visibility primitive.
- Part 112 settings, memory, and Agent profile panels now share inline action-status text rendering.
- Part 113 Agent scan and Command copy feedback now also use shared inline action-status rendering.
- Part 114 frontend source smoke now directly fetches `DashboardPrimitives.tsx` and verifies shared primitive markers.
- Part 115 frontend render-check now asserts the shared secret-field show buttons on LLM, Telegram Bot, and Agents/S3 settings pages.
- Part 116 LLM, Telegram Bot, and S3 settings now share a `DashboardConfigSection` for runtime config save scaffolding.
- Part 117 LLM, Telegram Bot, S3, and Bitwarden settings now share a `DashboardSettingsCard` shell.
- Part 118 LLM, Telegram Bot, S3, and Bitwarden settings now share a `DashboardStatusGrid` for repeated status row layouts.
- Part 119 built-in Agent rows now expose safe UI entry points for Memory, LLM, Telegram Bot, and Command workflows while custom Agents remain registry-only.
- Part 120 Memory page now derives Agent scope shortcuts from the Agent Registry so users can quickly create and search `agent:<id>` memories without changing backend contracts.
- Part 121 Command page now exposes a copyable safe local Agent profile template that creates an ignored `*.local.json` descriptor and runs the existing scan flow.
- Part 122 Command page Memory examples now include Agent-scoped create/search commands using `agent:s3-backup-server`, aligning terminal usage with the Memory UI scope controls.
- Part 123 LLM Chat now accepts optional `memory_scope`, can recall only one Agent's memory when requested, and shares Agent memory scope controls with the Memory page.
- Part 124 Agent Registry descriptors now expose non-secret `memory_scope` values, and frontend Memory/LLM controls prefer the backend contract over local string construction.
- Part 125 Memory now has an audited local Forget lifecycle through `DELETE /memory/{id}` and a two-step Memory page control for removing stale recall material.
- Part 126 CLI now has `memory forget ID [REASON]`, aligned with the same audited Forget lifecycle as Web/API.
- Part 127 CLI Memory commands now accept `--scope` and filter-capable commands accept `--kind`, so Agent-scoped terminal workflows no longer require curl.
- Part 128 Memory page now shows copyable Memory IDs so Web results can be used directly in API/CLI commands.
- Part 129 Agent Registry rows now show copyable `memory_scope` values through a shared dashboard copy-value primitive.
- Part 130 CLI Memory command tests are split into `memory_cli_test.go`, keeping CLI test responsibilities more reviewable.
- Part 131 Agent scan preview now exposes copyable resulting `memory_scope` values before import.
- Part 132 Agent server code now splits route/scan handlers from Registry descriptor construction in `agents_registry.go`.
- Part 133 live smoke and review-status now cover Agent scan preview `memory_scope` diagnostics.
- Part 134 smoke now uses a temporary non-secret Agent profile fixture to prove CLI scan preview produces the expected `agent:custom-file-...` memory scope even when the configured Agent directory is empty.
- Part 135 Agent File Scan now shows a distinct empty state with an `Open Commands` action to the local Agent profile template, using a shared dashboard hash-navigation helper.
- Part 136 frontend render-check fixtures now live in a sibling module, reducing `render-check.mjs` below the 500-line split target while preserving assertions.
- Part 137 Agent CLI command handling now lives in `go-core/cmd/researchops-gateway/agents.go`, reducing `main.go` and giving Agent scan/lifecycle CLI expansion a focused home.
- Part 138 HTTP `/memory/context` now accepts optional `kind`, matching Memory search and CLI context filters while leaving default LLM recall unchanged.
- Part 139 Telegram plain text now uses the LLM chat path with memory enabled, while task creation is explicit through `/task <title>`.
- Part 140 Telegram plain text now uses the Telegram Interface Agent memory scope `agent:telegram-interface`, preventing unrelated global or other-Agent memories from entering Telegram chat context.
- Part 141 Telegram startup now registers slash-command menu suggestions with `setMyCommands`, and `/help`, `/commands`, and `/tools` expose command discovery inside chat.
- Part 142 Tasks now have audited deletion through API and UI, task states render as natural-language labels, frontend LLM errors unwrap raw JSON into guidance, and Telegram `/status` returns a readable summary.
- Part 143 Telegram now supports explicit `/remember` writes and `/memory` scoped search for `agent:telegram-interface` memories without automatically recording ordinary chat.
- Part 144 Telegram now supports `/forget <id>` for audited deletion of `agent:telegram-interface` memories, while query text only lists candidates.
- Part 145 Telegram memory helper code moved from `telegram.go` into `telegram_memory.go`, reducing the command entry file while preserving behavior.
- Part 146 Telegram now has `telegram commands` / `make telegram-menu-check` to compare Telegram's server-side command menu with the expected app menu without exposing the bot token.
- Part 147 LLM provider selection now supports OpenAI Chat, OpenAI Responses, and Local Codex; the LLM page no longer exposes Agent Memory Scope controls.
- Part 148 LLM provider implementations are split into focused OpenAI Chat, OpenAI Responses, and Local Codex files while preserving behavior.
- Part 149 Store core is split into DB lifecycle, tasks, audit, ID helpers, and schema files while preserving public store behavior.
- Part 150 Agent Registry S3/Bitwarden actions now target their Agents-page sections, and Local Codex 401 guidance is Codex-specific.
- Part 151 Local Codex status now suppresses remote API key/base URL configured flags while preserving optional model override visibility.
- Part 152 LLM provider rejection details are preserved when upstream returns them, and Web DELETE preflight now supports task deletion.
- Part 153 Web API network failures now report the target Gateway URL and browser detail instead of only raw fetch wording.
- Part 154 Web LLM settings now saves Local Codex without sending hidden remote API key/base URL fields.
- Part 155 Telegram now registers `/restart`, can restart managed local services, refreshes its LLM config/menu, and maps status-only LLM auth errors to readable guidance.
- Part 156 local restart now includes the managed Telegram bot, and Telegram `/restart` queues an all-service restart after replying.
- Part 157 review-status now reports Telegram bot pid ownership, closing the final all-service restart evidence gap.
- Part 158 final verification evidence is split into a current handoff index and a compact recent MAGI evidence history.
- Part 159 local-status and review-status now show Telegram bot log path and latest recent polling/menu error for no-reply diagnostics.
- Part 160 local-status and review-status now share pid/log diagnostic helpers to reduce output drift risk.
- Part 161 Makefile, Command page, and docs now expose `make agents-preview` / `make agents-scan` for root-level Agent profile preview/import.
- Part 162 Telegram bot now logs per-update handler/send/total timings and sends a non-blocking typing action for plain chat while LLM generation runs.
- Part 163 Telegram `/llm` now shows and switches the active OpenAI Chat, OpenAI Responses, or Local Codex backend without returning secrets.

## Current Work

Part 163 Telegram LLM backend switch command.

## Blockers

None currently.

## Next Step

Verify Telegram `/llm` switching, menu sync, and handoff checks.

## Status Sentence

第一百六十三部分执行阶段，Telegram 内已可通过 `/llm` 查看并切换 OpenAI Chat、OpenAI Responses、Local Codex 后端，目标仍待用户验收。

## Last Update

2026-05-22
