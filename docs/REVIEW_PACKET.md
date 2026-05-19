# REVIEW PACKET

## Current State

- Branch: `feature/go-core-personal-assistant`
- Primary acceptance command: `make acceptance CHECK_LLM=0 PYTHON=.venv/bin/python`
- Go core: `http://127.0.0.1:18789`
- Python executor: `http://127.0.0.1:8000`
- Frontend: `http://127.0.0.1:5173`

## What To Run

The live acceptance path expects the Go core, Python executor, and frontend to be running. If they are not already up, start them first:

```bash
make go-start
make python-serve PYTHON=.venv/bin/python
make frontend-dev
```

`python-serve` and `frontend-dev` are foreground commands, so run them in separate terminals or keep existing local service processes running.

Run the no-secret acceptance path:

```bash
make acceptance CHECK_LLM=0 PYTHON=.venv/bin/python
```

This runs:

- `make doctor`
- workflow integrity checks for Part continuity, required handoff files, and file-size governance
- Python tests
- Go tests
- frontend production build
- live smoke against Go core, Python executor, and frontend
- invalid LLM input smoke that does not require provider credentials

Check live status:

```bash
make review-status PYTHON=.venv/bin/python
curl -sS http://127.0.0.1:18789/status
```

Expected high-level state:

- `ok=true`
- queue has no pending/running/failed jobs
- queue worker is disabled unless explicitly enabled
- Telegram status shows whether bot token and chat filter are configured

## Optional LLM Provider Acceptance

The current background Go core may not have provider credentials loaded. To test a real OpenAI-compatible provider call, add values to the ignored local `.env` or export them in the shell:

```bash
RESEARCHOPS_LLM_BASE_URL=...
RESEARCHOPS_LLM_API_KEY=...
RESEARCHOPS_LLM_MODEL=...
```

Then restart and run the credentialed smoke:

```bash
make go-stop
make go-start
make acceptance CHECK_LLM=1 PYTHON=.venv/bin/python
```

Do not commit `.env`.

## What To Inspect

- Architecture summary: `docs/HYBRID_ARCHITECTURE.md`
- Operator runbook: `docs/RUNBOOK.md`
- Acceptance checklist: `docs/ACCEPTANCE.md`
- Frontend Telegram tab: `http://127.0.0.1:5173/`
- Final workflow output: `workflow/2026-05-19-go-core-personal-assistant/final/final_output.md`
- Post-window completion audit: `workflow/2026-05-19-go-core-personal-assistant/part_39/implementation.md`

## Acceptance Decision

After running the checks above, choose one:

- Accept: reply that the project is accepted.
- Request changes: list concrete issues or missing behavior.
- Run credentialed LLM acceptance: provide or configure runtime LLM settings through the ignored `.env` or shell environment, then run the optional LLM provider acceptance path.

The active workflow goal should be marked complete only after an explicit accept decision.

## Known Scope Limits

- Telegram live behavior requires credentials and is not exercised by automated tests.
- Docker Compose currently starts the Python compatibility API / executor only.
- This is a first personal-version vertical slice, not full OpenClaw parity.
- The active thread goal should only be marked complete after user acceptance.
