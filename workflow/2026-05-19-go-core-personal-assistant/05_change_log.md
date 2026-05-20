# Change Log

| Time | Source | Original Design | Change | Reason | Impact | Rollback |
|---|---|---|---|---|---|---|
| 2026-05-19 | User request | Directory was not a Git repository | Initialized Git, added `.gitignore`, committed baseline, created `feature/go-core-personal-assistant` | User requested Git initialization and feature branches | Repository workflow | Remove `.git/` only if user explicitly asks |
| 2026-05-19 | User objective | Python owned gateway MVP | New target assigns stable gateway core to Go and leaves Python as executor/tool runtime | Match active objective | Architecture and docs | Keep Python MVP intact while adding Go |
| 2026-05-20 | MAGI review loop | Workflow integrity was manually reviewed | Added `scripts/workflow-doctor.sh`, `make workflow-doctor`, and doctor integration | Prevent stale state, missing Part handoff files, or undocumented file-size drift | Workflow and acceptance gates | Remove workflow doctor integration if it blocks intended future workflow changes |
| 2026-05-20 | MAGI review loop | Live acceptance required manual foreground services | Added local stack lifecycle scripts and `make acceptance-live` | Make no-secret live acceptance self-starting and repeatable | Local operations, review packet, runbook | Keep foreground targets available; remove stack targets if replaced by a supervisor |
| 2026-05-20 | MAGI review loop | `review-status` failed before it could guide users when Go was down | Made status fetching non-fatal and aligned the primary review command with `acceptance-live` | Improve pre-acceptance diagnostics | Review handoff and scripts | Revert if strict failure is preferred for CI-only usage |
| 2026-05-20 | MAGI review loop | Local stack URLs could diverge from overridden service ports | Derived URLs from host/port variables and passed the matching Go bind address | Keep local acceptance reliable under port overrides | Makefile and runbook | Revert only if fixed default URLs are preferred |
