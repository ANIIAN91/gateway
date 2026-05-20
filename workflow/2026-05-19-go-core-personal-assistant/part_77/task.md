# Part 77 Task

## Inspect

- The user clarified that S3 server saving is an Agent global setting and that multiple agents should coexist, including S3 backup and Bitwarden SSH operations.
- Part 75 created backend-owned Agent descriptors, but Bitwarden SSH Ops Agent remained a static planned row.
- Part 76 added queue safety; the next low-risk step is local readiness, not remote execution.

## Execute

- Implement `ops.bitwarden` status from local environment only.
- Treat `SSH_AUTH_SOCK` / `RESEARCHOPS_SSH_AUTH_SOCK` as the readiness boundary.
- Report `BW_SESSION` only as a boolean configured flag.
- Surface the state through CLI, Makefile, review-status, `/agents`, and frontend `/#agents`.

## Improve

- Keep Agent expansion modular: S3 owns backup server config, Bitwarden owns SSH ops readiness.
- Leave future remote SSH job execution behind a separate contract with confirmation and audit gates.
