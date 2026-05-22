# Part 161 Review

## Review Notes

- This is an ergonomic wrapper over existing behavior.
- Existing CLI and API scan paths remain documented for transparency.
- The Make targets use the same default `../agents` directory as the Go process.

## Verification

- `make agents-preview` passes against the default `../agents` directory.
- `make agents-preview AGENT_PROFILE_DIR="$tmpdir" GO_CORE_DB="$tmpdir/gateway.sqlite"` returns `memory_scope` for a temporary non-secret profile.
- `make agents-scan AGENT_PROFILE_DIR="$tmpdir" GO_CORE_DB="$tmpdir/gateway.sqlite"` imports the temporary profile into an isolated SQLite database.
- `cd frontend && npm run build && npm run render-check` passes.
- `make secret-scan`, `make workflow-doctor`, and `git diff --check` pass.
