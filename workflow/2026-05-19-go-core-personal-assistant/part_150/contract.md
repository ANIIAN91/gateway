# Part 150 Contract

## Objective

Tighten the LLM and Agent usage flow after provider-mode support.

## Scope

- Keep the LLM page free of Agent Memory Scope controls.
- Make Agent Registry S3 and Bitwarden actions stay inside the Agents page and jump to their matching settings/status sections.
- Keep Command page local check commands available, but avoid using Command as the primary S3 settings path.
- Clarify Local Codex 401 guidance without exposing credentials or changing provider contracts.
- Add render-check coverage for the LLM page and the new Agent hash subroute.

## Non-Goals

- Do not change LLM provider API payloads.
- Do not change Agent profile scan validation or add custom Agent execution.
- Do not move S3, Telegram, or LLM settings between pages.
