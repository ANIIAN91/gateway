# Part 36 Contract

## Name

Go startup DB path alignment.

## MAGI Position

- 审视: `.env.example` defines `RESEARCHOPS_DB_PATH` relative to the repository root, while Go core starts from `go-core/`.
- 执行: Make `start-go-core.sh` consume `RESEARCHOPS_DB_PATH` with repository-root-relative semantics.
- 提升: Keep local `.env` behavior aligned with documented examples.

## Responsibilities

- Preserve `GO_CORE_DB` override.
- Use `RESEARCHOPS_DB_PATH` when `GO_CORE_DB` is unset.
- Translate repository-root-relative paths for the `go-core/` working directory.
- Document the path rule.

## Boundaries

- Startup helper and docs only.
- No database migration.
- No secret handling changes.

## Acceptance Criteria

- Temp `.env` with `RESEARCHOPS_DB_PATH=data/gateway.sqlite` can start Go core.
- Non-LLM smoke passes after restart.
- Full verification passes.
