# Part 35 Implementation

## Layer 1

Improve runtime configuration injection for local Go core startup.

## Layer 2

- `.env` loading.
- URL fallback.
- Documentation.

## Layer 3

- Added `ENV_FILE` support to `scripts/start-go-core.sh`.
- Loaded env vars before startup without printing values.
- Derived default direct-script `GO_URL` from `RESEARCHOPS_GO_ADDR`.
- Documented `.env` LLM setup in README and runbook.

## Verification

```bash
bash -n scripts/start-go-core.sh
ENV_FILE=<temp nonsecret env> scripts/start-go-core.sh
make doctor PYTHON=.venv/bin/python
make verify PYTHON=.venv/bin/python
```

Result: passed.
