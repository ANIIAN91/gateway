# Change Log

| Time | Source | Original Design | Change | Reason | Impact | Rollback |
|---|---|---|---|---|---|---|
| 2026-05-19 | smart-search + local inspection | `/health` only returned static liveness | Add separate `/ready` and CLI `health` readiness report | Distinguish process liveness from storage readiness | API, CLI, storage, docs, tests | Remove new health adapter and endpoints |

