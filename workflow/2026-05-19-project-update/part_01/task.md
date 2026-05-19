# Task

## Objective

Implement the runtime readiness update defined in `contract.md`.

## Contract Interpretation

The project already initializes SQLite during service construction. This Part should add explicit health reporting without changing initialization or task state behavior.

## Checklist

- [x] Add `SQLiteStorage.healthcheck()`.
- [x] Add shared `researchops_gateway.health` report builder.
- [x] Add API `/ready`.
- [x] Add CLI `health`.
- [x] Add `.env.example`.
- [x] Update docs.
- [x] Add tests.
- [x] Run verification.

## Layer-2 Breakdown

| Capability | Output |
|---|---|
| Storage readiness | SQLite connection/table status |
| Shared report | Non-secret readiness payload |
| API surface | `/ready` endpoint |
| CLI surface | JSON health command |
| Documentation | README/API/acceptance/env example |
| Verification | API/storage/CLI tests |

## Current Status

Implementation complete.

## Status Sentence

第一部分完成，运行健康检查已实现并验证。

## Execution Record

- Added storage readiness checks.
- Added API and CLI readiness surfaces.
- Updated environment example and documentation.
- Added FastAPI `TestClient` and CLI health tests.
- Verified with `.venv/bin/python -m pytest -q`.

