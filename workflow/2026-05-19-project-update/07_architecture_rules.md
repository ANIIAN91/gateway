# Architecture Rules

## Boundary Rules

- Storage owns direct SQLite connectivity checks.
- Health reporting adapts service objects into a safe public report.
- API and CLI expose the report but do not inspect SQLite internals directly.
- Task parser, state machine, scheduler, executor, and notifier remain unchanged unless a test exposes a direct compatibility issue.

## Three-Layer Decomposition

| Layer | Unit | Responsibility |
|---|---|---|
| 1 | Runtime readiness update | Improve operability without changing task semantics |
| 2 | Storage health | Verify SQLite connection and required tables |
| 2 | Shared report | Build a non-secret health payload from services |
| 2 | API/CLI surfaces | Expose readiness over HTTP and local command |
| 2 | Docs/tests | Make the behavior discoverable and verified |
| 3 | Atomic operations | `SELECT 1`, table existence scan, 503 response, CLI exit code, TestClient assertions |

## File Size Rule

All generated and modified files must stay under 600 lines. Split before 500 lines if a file grows unexpectedly.

