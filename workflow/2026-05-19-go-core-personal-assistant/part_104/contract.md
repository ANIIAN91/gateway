# Part 104 Contract

## Objective

Expose the memory system's existing scope and kind controls in the Web Memory page so the UI matches the backend contract and remains extensible for multiple Agents.

## Scope

- Let the Memory page create entries with an explicit scope.
- Let Memory search send optional scope and kind filters.
- Keep the existing list, create, and search API shapes backwards compatible.
- Add render-check markers for the new Memory filters.
- Update workflow and final audit records for the new Part.

## Non-Goals

- Do not change the SQLite schema or backend memory search behavior.
- Do not add Agent-specific automatic memory routing yet.
- Do not add memory delete/edit lifecycle controls in this Part.

## Acceptance

- Frontend build passes.
- Frontend render-check proves scope/kind filter controls render.
- Full handoff passes after commit.
