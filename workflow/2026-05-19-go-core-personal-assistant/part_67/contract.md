# Part 67 Contract

## Goal

Make tracked secret scanning repeatable and aligned across doctor, Makefile, and acceptance documentation.

## Scope

- Add `scripts/secret-scan.sh`.
- Add `make secret-scan`.
- Make `scripts/doctor.sh` call the shared secret scan.
- Include LLM/OpenAI key patterns and Telegram bot token shape.
- Update acceptance audit and workflow records.

## Acceptance

- `make secret-scan` passes on the current tree.
- `make doctor PYTHON=.venv/bin/python` passes and uses the shared scan.
- A temporary tracked-file fixture containing a Telegram-like token makes the scan fail.
- Full no-secret acceptance remains green.
