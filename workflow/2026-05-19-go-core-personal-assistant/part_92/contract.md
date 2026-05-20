# Part 92 Contract

## Objective

Align the final acceptance handoff with the current UI ownership model and prevent stale ownership claims from re-entering the workflow.

## Scope

- Correct final acceptance and integration wording for LLM, Telegram Bot, Agents, and Overview page ownership.
- Add workflow-doctor checks for stale claims that Telegram Bot Settings render under Agents.
- Record this correction in global workflow state and the change log.

## Non-Goals

- Do not change current UI behavior unless the audit reveals a live mismatch.
- Do not rewrite historical Part 79 task files; those remain a record of the earlier implementation state.
- Do not add provider-backed credential tests.

## Acceptance

- `make workflow-doctor` passes and rejects the stale final-audit phrases.
- `npm run render-check` still proves the current page ownership.
- Final acceptance audit mentions Part 92 and describes LLM/Telegram settings on their dedicated pages.
