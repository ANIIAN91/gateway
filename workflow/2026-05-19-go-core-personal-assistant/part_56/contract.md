# Part 56 Contract

## Goal

Make Telegram Bot preflight and startup reproducible from the project root with the same `.env` behavior as local Go startup.

## Scope

- Add project-level Make targets for Telegram check and foreground bot startup.
- Load the repo-root `.env` through scripts instead of requiring manual shell sourcing.
- Keep token and chat id values out of command output.
- Include Telegram preflight in the acceptance path.

## Acceptance

- `make telegram-check` runs and emits redacted JSON.
- `make telegram-check` can be verified with and without Telegram env vars.
- `make acceptance-live CHECK_LLM=0 PYTHON=.venv/bin/python` passes.
- Doctor verifies new scripts are executable and tracked with executable mode.
