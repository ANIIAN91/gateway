# Part 149 Contract

## Objective

Split the remaining mixed Store core file before it becomes a growth bottleneck.

## Scope

- Keep DB open/init/health behavior in `store.go`.
- Move task instance behavior into `tasks.go`.
- Move audit log behavior into `audit.go`.
- Move ID/time/scanner helpers into `ids.go`.
- Move schema and required table list into `schema.go`.
- Preserve all public store APIs and database schema.
- Update file-size and final handoff records.

## Non-Goals

- Do not change storage schema.
- Do not change task, audit, job, memory, or Agent profile behavior.
- Do not add migrations.
