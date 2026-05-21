# Part 141 Contract

## Goal

Make Telegram's slash-command experience visible and diagnosable by registering Bot API commands on startup and exposing command/help replies inside chat.

## Inputs

- User screenshot showing Telegram's command menu.
- User question about commands disappearing and new API/commands not reporting a cause.
- Existing Telegram handler from Parts 139 and 140.

## Scope

- Register Telegram commands through `setMyCommands` when long polling starts.
- Add `/help` and `/commands` replies.
- Add `/tools` to show available executor tools.
- Surface `setMyCommands` errors instead of silently hiding menu registration failures.
- Update docs and workflow evidence.

## Non-Goals

- Do not call BotFather or manage Telegram UI cache directly.
- Do not add unrelated skill execution.
- Do not change ordinary text chat or `/task` semantics.

## Acceptance

- Bot startup posts a command menu payload to the Telegram Bot API.
- Telegram handler lists available commands in chat.
- `/tools` lists executor capabilities when available and returns a readiness message otherwise.
- Targeted Go tests pass.
