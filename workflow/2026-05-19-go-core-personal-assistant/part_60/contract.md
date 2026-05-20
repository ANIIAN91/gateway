# Part 60 Contract

## Goal

Expose LLM runtime model and local preflight commands in the frontend.

## Scope

- Keep the existing LLM chat form.
- Add an LLM Settings surface showing the runtime model from `/status`.
- Add a copyable local command block using `make llm-check` and credentialed acceptance.
- Add smoke markers so the frontend LLM settings surface cannot silently disappear.

## Acceptance

- Frontend LLM tab includes `LLM Settings`.
- Frontend LLM tab shows `Runtime Model`.
- Frontend LLM tab includes `make llm-check`.
- Frontend build and live smoke pass.
