# Change Log

| Time | Source | Original Design | Change | Reason | Impact | Rollback |
|---|---|---|---|---|---|---|
| 2026-05-19 | User request | Directory was not a Git repository | Initialized Git, added `.gitignore`, committed baseline, created `feature/go-core-personal-assistant` | User requested Git initialization and feature branches | Repository workflow | Remove `.git/` only if user explicitly asks |
| 2026-05-19 | User objective | Python owned gateway MVP | New target assigns stable gateway core to Go and leaves Python as executor/tool runtime | Match active objective | Architecture and docs | Keep Python MVP intact while adding Go |
