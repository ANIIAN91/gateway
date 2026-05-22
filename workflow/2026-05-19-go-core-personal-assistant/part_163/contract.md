# Part 163 Contract

## Objective

Let Telegram switch the LLM chat backend between OpenAI Chat, OpenAI Responses, and Local Codex.

## Scope

- Add a Telegram `/llm` command for current backend status.
- Add `/llm chat`, `/llm responses`, and `/llm codex` switch commands.
- Reuse the existing LLM Runtime Agent config update path so Web/API and Telegram semantics stay aligned.

## Non-Goals

- Do not return API keys in Telegram replies.
- Do not add a second independent Telegram-only credential store.
- Do not change ordinary chat memory scope.
