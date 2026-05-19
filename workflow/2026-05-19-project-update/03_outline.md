# Outline

## Part Matrix

| Part | Responsibility | Inputs | Outputs | Dependencies | Acceptance |
|---|---|---|---|---|---|
| 01 Runtime readiness update | Add readiness reporting, env example, docs, and tests | Goal, plan, research evidence, current source files | Code changes, docs, tests, summary | No previous parts | Tests pass; CLI/API readiness works; docs updated |

## Dependency Direction

The update should flow from storage to shared health adapter to API/CLI surfaces:

```text
SQLiteStorage.healthcheck -> health.build_readiness_report -> API / CLI
```

No task parser, state machine, scheduler, or executor behavior should depend on the new health adapter.

