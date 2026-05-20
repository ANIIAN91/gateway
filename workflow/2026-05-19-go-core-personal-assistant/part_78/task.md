# Part 78 Task

## Inspect

- The backend Agent Registry is dynamic for built-ins, but users still cannot add additional Agent entries.
- The user's direction explicitly says Agents can be multiple: S3 backup server agent, Bitwarden SSH ops agent, and others.
- The safe next step is a descriptor/profile layer, not work execution.

## Execute

- Persist non-secret custom Agent Profiles in SQLite.
- Return custom profiles from `GET /agents` with `custom=true`.
- Allow `POST /agents` and frontend `Create Agent Profile`.
- Keep custom profiles unavailable for execution until a later audited work contract exists.

## Improve

- This establishes an extensible Registry surface while preserving the security boundary created in Parts 74-77.
