# Global Plan

## Route

1. Lock the new hybrid architecture and Git workflow.
2. Implement a Go core vertical slice around the existing SQLite model.
3. Add OpenAI-compatible LLM client plumbing in Go and keep tests offline.
4. Reframe Python FastAPI as executor/tool backend without deleting existing behavior.
5. Add a frontend that can inspect gateway status, tasks, queue, and audit logs.
6. Run tests/builds, update docs, and commit the feature branch.

## Part Breakdown

| Part | Name | Responsibility | Output |
|---|---|---|---|
| 01 | Hybrid architecture and Go core | Create Go core with SQLite, API, CLI, state, queue, audit, scheduler, Telegram, LLM | Compilable Go module, tests, docs |
| 02 | Python executor/tool boundary | Preserve FastAPI and expose/describe executor-role integration | Python docs/tests updated |
| 03 | Frontend console | React/Vite/Tailwind/shadcn-style control surface | Buildable frontend |
| 04 | Integration audit | Verify every requirement and commit branch | Final audit, clean branch commit |

## MAGI Operating Loop

- 审视: before each Part, compare `00_goal.md` against real files and test output.
- 执行: make the smallest vertical slice that is runnable and testable.
- 提升: update workflow summaries, docs, and next-step direction.

## OpenClaw Research Impact

Smart Search evidence from GitHub/OpenClaw and public architecture discussion points to these useful ideas for a personal version:

- Local-first gateway as a durable control plane.
- Channels are adapters; start with CLI and Telegram.
- Sessions, queues, cron/time, and audit are infrastructure concerns.
- Model provider integration should be configurable and provider-agnostic.
- Security boundaries matter when tool execution is introduced.

This project narrows those ideas to a personal Go core plus Python executor instead of copying OpenClaw's TypeScript runtime.

## Risks

- Scope is broad; prefer a working vertical slice over a large incomplete rewrite.
- SQLite schema must remain compatible with existing Python code.
- Frontend dependencies may introduce build churn; keep UI compact.
- Telegram and LLM live calls require secrets, so tests must mock HTTP.
