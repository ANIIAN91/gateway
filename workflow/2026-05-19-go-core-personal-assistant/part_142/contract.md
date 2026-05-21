# Part 142 Contract

## Goal

Improve the user flow around task cleanup and status/error readability after the user observed raw LLM JSON errors and missing task deletion.

## Inputs

- User screenshot showing `{"error":"llm request failed: 401 Unauthorized"}` in the LLM page.
- User request that corresponding tasks should be deletable.
- User request that status should become natural language.
- Existing Part 141 Telegram command menu registration.

## Scope

- Add an audited task deletion path through Go API and frontend Tasks UI.
- Render task status values as natural-language labels in the UI.
- Unwrap backend JSON error responses in the frontend and map common LLM provider authorization failures to actionable text.
- Return Telegram `/status` as a natural-language summary instead of raw JSON.
- Keep Telegram command menu registration intact.

## Non-Goals

- Do not verify live LLM credentials during passive `/status`, because that would make status calls depend on provider availability.
- Do not delete task audit history.
- Do not change task state-machine transition rules.

## Acceptance

- `DELETE /tasks/{id}` removes the task from task lists and records audit evidence.
- The Tasks page exposes a delete action and renders `waiting_confirm` as `Waiting for confirmation`.
- LLM 401 errors show natural-language guidance rather than raw JSON.
- Telegram `/status` returns a human-readable summary.
- Targeted Go tests, frontend build/render-check, workflow doctor, and secret scan pass.
