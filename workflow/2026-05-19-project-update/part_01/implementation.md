# Implementation

## Implementation Target

Runtime readiness and environment setup improvements for the existing ResearchOps Gateway Agent.

## Process

1. Added `SQLiteStorage.healthcheck()` to verify a SQLite connection and required tables.
2. Added `researchops_gateway.health.build_readiness_report()` to keep readiness payload assembly out of API and CLI internals.
3. Added `GET /ready` to the FastAPI app. It returns 503 when readiness fails.
4. Added CLI `health`, printing JSON and exiting nonzero on failure.
5. Updated `.env.example`, README, API docs, acceptance checklist, Makefile, and dev dependencies.
6. Added tests for `/health`, `/ready`, readiness failure, and CLI health output.

## Produced Artifacts

- `src/researchops_gateway/storage/database.py`
- `src/researchops_gateway/health.py`
- `src/researchops_gateway/api.py`
- `src/researchops_gateway/cli.py`
- `tests/test_api_health.py`
- `.env.example`
- `README.md`
- `docs/API.md`
- `docs/ACCEPTANCE.md`
- `Makefile`
- `pyproject.toml`

## Verification

```bash
.venv/bin/python -m pytest -q
```

Result: `13 passed in 0.88s`.

```bash
.venv/bin/python -m researchops_gateway health
```

Result: JSON report with `"ok": true` and database `"missing_tables": []`.

## Dependency Boundaries

The new dependency direction is one-way:

```text
SQLiteStorage.healthcheck -> health.build_readiness_report -> API / CLI
```

No task state, scheduler, executor, parser, or policy behavior was changed.

## File Split Decision

No file approached 500 lines. No split needed.

