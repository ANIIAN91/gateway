# Part 157 Contract

## Objective

Complete the all-service restart evidence chain by making `make review-status` show Telegram bot process ownership, not only `make local-status`.

## Scope

- Add Telegram bot pid-file reporting to `scripts/review-status.sh`.
- Update acceptance/review documents that describe local process ownership.
- Record the MAGI review/execute/improve cycle in workflow files.

## Non-Goals

- Do not change runtime restart behavior from Part 156.
- Do not expose Telegram tokens, chat IDs, or LLM API keys.
- Do not add a new process supervisor.
