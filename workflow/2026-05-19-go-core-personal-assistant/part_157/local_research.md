# Part 157 Local Research

## Findings

- `make local-status PYTHON=.venv/bin/python` reports `telegram_bot_pid` and `telegram_bot_managed`.
- `make review-status PYTHON=.venv/bin/python` reports Go, Python executor, and frontend pid ownership, but not Telegram bot pid ownership.
- `make handoff-check` uses `review-status`, so final user-facing evidence should include Telegram bot management there too.

## Decision

Reuse the existing `print_process_status` helper in `scripts/review-status.sh`. This keeps the output format consistent and avoids new secret-bearing runtime calls.
