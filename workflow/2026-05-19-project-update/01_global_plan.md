# Global Plan

## Initial Plan Before smart-search

Local inspection found a small FastAPI/SQLite gateway MVP with tests and docs. The safest update path is:

1. Preserve existing task and scheduler behavior.
2. Improve runtime operability by adding a readiness check.
3. Fill the missing `.env.example` referenced by README.
4. Add focused tests and docs.

## Analysis Pass

- Scope risk: replacing configuration with Pydantic Settings would touch many call sites and is unnecessary for this update.
- Coupling risk: readiness should depend on a narrow storage health interface, not on API internals.
- Test risk: API tests should use FastAPI `TestClient` and a temporary config/db path.
- File-size risk: all touched files are far below 600 lines.

## Revised Plan After smart-search

External evidence confirms that FastAPI supports normal `TestClient` tests and recommends lifespan for startup/shutdown resources. This update does not need a full lifespan refactor because the existing `create_app()` already builds services eagerly and tests can instantiate the app directly.

Final route:

1. Add `SQLiteStorage.healthcheck()` as the storage-owned readiness primitive.
2. Add `researchops_gateway.health.build_readiness_report()` as a shared API/CLI adapter.
3. Add `GET /ready`, leaving `GET /health` as lightweight liveness.
4. Add CLI `health` for local non-HTTP verification.
5. Add `.env.example`, README/API/acceptance docs, and focused tests.

## Review Gates

- `python -m pytest -q` inside the existing `.venv`.
- Manual CLI health command.
- Manual API readiness via `TestClient` covered by tests.

