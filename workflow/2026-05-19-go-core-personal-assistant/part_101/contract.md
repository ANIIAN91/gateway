# Part 101 Contract

## Objective

Add an OpenClaw-inspired local memory system to the gateway without weakening existing Agent ownership, secret hygiene, or local-first safety boundaries.

## Scope

- Add SQLite-backed durable memory entries with scope, kind, title, content, tags, source, and recall timestamps.
- Expose local memory APIs for list, create, search, get, and bounded context retrieval.
- Register a `Memory Core Agent` in `/agents`.
- Add CLI memory commands and a frontend Memory page.
- Let `/llm/chat` recall relevant local memories by default, with `include_memory:false` opt-out.
- Add tests and smoke/render/review coverage.

## Non-Goals

- Do not add embedding providers, vector databases, or external memory services.
- Do not store provider credentials or remote server secrets in memory-specific config.
- Do not give custom Agent Profiles execution capability.
- Do not change S3, Telegram, LLM, or Bitwarden page ownership.

## Acceptance

- Go tests cover memory store/API/status/LLM recall.
- Frontend build and render-check cover the Memory page.
- Smoke verifies `/memory`, `/memory/context`, `memory-core`, and frontend markers.
- Full handoff-check passes after commit.
