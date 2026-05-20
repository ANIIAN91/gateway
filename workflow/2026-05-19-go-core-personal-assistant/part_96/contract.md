# Part 96 Contract

## Objective

Remove stale exact line-count claims from current final handoff files and update file-size evidence.

## Scope

- Replace current final-output line-count claims with responsibility and threshold wording.
- Update `08_file_size_audit.md` with current `store.go` line count.
- Add workflow-doctor checks rejecting stale final-output line-count phrases.
- Update final audit, integration notes, global state, and change log.

## Non-Goals

- Do not rewrite historical Part files.
- Do not split more files in this Part.
- Do not change runtime behavior.

## Acceptance

- Current final files no longer contain stale `reduced to ... lines` claims.
- `make workflow-doctor` passes.
- `git diff --check` passes.
