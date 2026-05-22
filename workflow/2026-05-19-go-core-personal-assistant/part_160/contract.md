# Part 160 Contract

## Objective

Reduce duplicated shell status diagnostics while preserving current local and review status output.

## Scope

- Extract shared status helpers for pid ownership and recent log errors.
- Source the helper from `local-stack-status.sh` and `review-status.sh`.
- Keep `local-status` pid-file output and `review-status` concise pid output unchanged.
- Update workflow docs and file-size audit.

## Non-Goals

- Do not change service lifecycle behavior.
- Do not change status field names.
- Do not expose secrets.
