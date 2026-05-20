# Part 79 Implementation

## Go Core

- Added `/agent/config/llm` and `/agent/config/telegram`, plus compatibility aliases under `/config/*`.
- LLM save writes `RESEARCHOPS_LLM_BASE_URL`, `RESEARCHOPS_LLM_API_KEY`, and `RESEARCHOPS_LLM_MODEL` to ignored `.env` and updates the runtime LLM client.
- Telegram save writes `RESEARCHOPS_TELEGRAM_TOKEN` and `RESEARCHOPS_TELEGRAM_CHAT_ID` to ignored `.env`.
- Read responses return config/status flags but never return API keys or Bot tokens.
- Agent Registry now advertises `/agent/config/llm` and `/agent/config/telegram`.

## Frontend

- Agents page LLM card now saves Base URL, Model, and API Key.
- Agents page Telegram card now saves Bot Token and Allowed Chat ID.
- Overview no longer renders `Telegram Bot Settings`.
- Telegram Bot page renders `Telegram Runtime` status only.
- LLM page renders chat only; LLM settings are owned by Agents.

## Verification Harness

- Render check asserts settings are under `/#agents` and absent from Overview/Telegram pages.
- Smoke checks frontend save markers and Agent config routes.
