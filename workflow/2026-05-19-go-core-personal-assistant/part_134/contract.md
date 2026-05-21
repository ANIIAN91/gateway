# Part 134 Contract

## Goal

Make live smoke coverage for Agent scan preview memory scopes self-contained.

## Scope

- Pass the configured Go command into `scripts/smoke.sh`.
- Add a temporary non-secret Agent profile fixture inside smoke.
- Assert `agents preview` returns the expected file-derived custom Agent ID and `memory_scope`.
- Keep the check read-only and isolated from the real configured Agent profile directory.

## Non-Goals

- Do not change Agent scan API behavior.
- Do not change frontend Agent scan UI behavior.
- Do not import the temporary fixture into the persistent registry.
- Do not add credentials or executable custom Agent behavior.

## Acceptance

- `make smoke CHECK_LLM=0 PYTHON=.venv/bin/python` passes with the self-contained fixture.
- Existing no-secret safety checks remain intact.
- Workflow and review docs mention the latest Part.
