# Part 163 Implementation

## Changes

- `server.App.LLMConfig` and `server.App.UpdateLLMConfig` reuse the existing HTTP LLM save logic.
- Telegram command menu adds `/llm`.
- `/llm` shows provider, model, readiness, and switch examples.
- `/llm chat`, `/llm responses`, and `/llm codex` switch provider aliases to OpenAI Chat, OpenAI Responses, or Local Codex.
- Telegram replies include readiness hints but never include API keys.

## Safety

- The command only writes known provider values through fixed aliases.
- Existing base URL, model, API key, Codex command, and Codex workdir values are preserved.
- If no env file is configured, the reply says the change is runtime-only for the Telegram bot process.
