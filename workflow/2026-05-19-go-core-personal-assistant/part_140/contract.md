# Part 140 Contract

## Goal

Bind Telegram ordinary chat to the Telegram Interface Agent memory scope so Telegram conversations use Agent-scoped recall instead of all-scope recall.

## Inputs

- User feedback that Telegram should behave like normal chat.
- Part 139 Telegram default chat behavior.
- Part 123/124 Agent-scoped LLM memory contract.
- Built-in Agent memory scope convention `agent:<agent-id>`.

## Scope

- Update the Telegram CLI handler's ordinary text path.
- Add regression coverage proving Telegram chat recalls `agent:telegram-interface` memory and excludes unrelated global memory.
- Update docs and workflow evidence.

## Non-Goals

- Do not change `/llm/chat` default memory behavior.
- Do not add Telegram persistence of chat transcripts.
- Do not change task command behavior.

## Acceptance

- Plain Telegram messages call LLM chat with `agent:telegram-interface` memory.
- `/task <title>` still creates tasks explicitly.
- Targeted Go tests pass.
- Workflow doctor and secret scan pass.
