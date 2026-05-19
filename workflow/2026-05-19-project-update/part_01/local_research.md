# Local Research

## Purpose

Map the revised plan onto the current repository.

## Findings

- `src/researchops_gateway/api.py` builds services through `build_services()` and stores them on `app.state.services`.
- `src/researchops_gateway/cli.py` centralizes service construction for CLI commands.
- `SQLiteStorage` already owns connection setup and schema initialization, so it is the right place for DB readiness.
- Existing tests use temporary SQLite databases and can be extended with API tests.
- The existing `.venv` has pytest and FastAPI TestClient dependencies available.

## Implementation Impact

- Add a small storage method instead of direct SQL in API.
- Put report assembly in a new module to avoid CLI importing API.
- Test `/ready` with temporary config files and patched storage health for failure mode.

