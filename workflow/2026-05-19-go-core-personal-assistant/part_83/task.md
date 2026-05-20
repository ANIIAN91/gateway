# Part 83 Task

## Inspect

- Archive is intentionally soft-delete, but archived profiles were not visible from the UI/API/CLI.
- A mistaken archive could only be corrected by direct database edits or profile recreation.

## Execute

- List archived profiles separately from the active Agent Registry.
- Restore archived custom profiles without deleting audit history.
- Keep built-in Agents immutable and custom profiles descriptor-only.

## Improve

- Make custom Agent Profile lifecycle reversible while preserving the safety boundary.
