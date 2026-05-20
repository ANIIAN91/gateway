# Part 102 Contract

## Objective

Harden the new memory system for multilingual content after the MAGI review pass, without changing the memory API contract or adding external dependencies.

## Scope

- Review the Part 101 memory implementation for a focused correctness gap.
- Make memory title and context truncation UTF-8 safe.
- Add tests proving Chinese memory text remains valid after truncation.
- Update workflow and final audit records for the new Part.

## Non-Goals

- Do not add vector search, embeddings, or external memory services.
- Do not change page ownership, Agent ownership, or secret handling.
- Do not broaden memory lifecycle features beyond the identified correctness fix.

## Acceptance

- Targeted Go tests for `internal/store` and `internal/server` pass.
- Workflow doctor passes after Part 102 records are added.
- Full handoff remains runnable after the change is committed.
