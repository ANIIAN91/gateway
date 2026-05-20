# Part 74 Contract: Agent Global Settings Ownership

## Objective

Correct the UI ownership model after user review: S3 server configuration belongs to global Agent settings, not the S3 backup evidence page.

## Scope

- Add a frontend `Agents` page with an Agent Registry surface.
- Represent the current core, LLM, Telegram, and S3 backup capabilities as Agent entries.
- Include a planned Bitwarden SSH Ops Agent entry without claiming implementation.
- Move S3/OSS config saving under `S3 Backup Server Agent`.
- Keep `#backup` focused on enqueuing read-only S3 backup evidence checks.
- Make `/agent/config/s3` the canonical Go route for the frontend while preserving `/config/s3` compatibility.
- Update render checks, live smoke markers, docs, and workflow state.

## Non-Goals

- Do not implement a persistent multi-agent registry backend in this Part.
- Do not add Bitwarden SSH operations yet.
- Do not store S3 secrets in browser state beyond transient form inputs.
- Do not remove the compatibility `/config/s3` endpoint.

## Acceptance Evidence

- Frontend render check proves `/#agents` and `?tab=agents` render Agent Registry and S3 Backup Server Agent settings.
- Frontend render check proves `/#backup` renders evidence enqueue controls without the S3 config save form.
- Go server tests cover `/agent/config/s3` persistence/redaction behavior.
- Live smoke checks `/agent/config/s3` redaction and frontend source markers for Agents and S3 evidence separation.
- Docs describe `/#agents` as the S3 config save location and `/#backup` as evidence enqueue.
