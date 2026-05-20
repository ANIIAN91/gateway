# Part 59 Contract

## Goal

Add a redacted local LLM configuration preflight for OpenAI-compatible providers.

## Scope

- Add a Go CLI `llm check` command that does not make provider network calls.
- Add a project-root `make llm-check` wrapper that loads `.env` while preserving explicit shell LLM env values.
- Add tests for missing key, ready config, and invalid base URL cases.
- Include LLM local preflight in review-status and acceptance.

## Acceptance

- Missing API key returns `ready: false`.
- Explicit base URL/API key/model returns `ready: true`.
- Output never prints the API key.
- `make acceptance-live CHECK_LLM=0 PYTHON=.venv/bin/python` passes.
