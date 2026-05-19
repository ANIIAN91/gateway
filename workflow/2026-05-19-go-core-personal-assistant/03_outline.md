# Outline

## Part Matrix

| Part | Responsibility | Inputs | Outputs | Dependencies | Acceptance |
|---|---|---|---|---|---|
| 01 Hybrid architecture and Go core | Build Go stable gateway vertical slice | Goal, plan, current Python schema, OpenClaw research | Go module, API, CLI, SQLite, scheduler, state machine, queue, audit, Telegram, LLM, tests | Existing SQLite schema | Go tests pass; Go CLI/API works against temp SQLite |
| 02 Python executor/tool boundary | Keep Python as executor/tool backend | Existing FastAPI/CLI/executor | Docs/API additions, optional executor endpoint tests | Part 01 integration contract | Python tests pass; docs clarify boundary |
| 03 Frontend console | Add React/Vite UI | Go API contract | Buildable UI showing status/tasks/audit/queue/LLM form | Part 01 API | `npm run build` passes |
| 04 Integration audit | Verify all requirements and branch commit | All summaries and test outputs | Final audit and commit | Parts 01-03 | Every explicit requirement mapped to evidence |

## Dependency Direction

```text
React frontend -> Go HTTP API -> Go services -> SQLite
Telegram/CLI -> Go services -> SQLite
Go LLM client -> OpenAI-compatible HTTP endpoint
Go executor adapter -> Python FastAPI or CLI boundary
Python FastAPI -> Python executor/tool services -> SQLite only where legacy support remains
```

Go core must not import Python modules. Python must not own the new gateway state machine after Part 01.

## Layer Decomposition

| Layer 1 | Layer 2 | Layer 3 examples |
|---|---|---|
| Go core | config, store, tasks, state, queue, audit, scheduler, API, CLI, Telegram, LLM | `Open`, `CreateTask`, `Transition`, `Enqueue`, `Chat`, `ServeHTTP` |
| Python executor | existing executor and FastAPI compatibility | health checks, script tasks, AI tool endpoints |
| Frontend | API client, dashboard views, reusable UI primitives | fetch status/tasks/audit, render tables, submit forms |
