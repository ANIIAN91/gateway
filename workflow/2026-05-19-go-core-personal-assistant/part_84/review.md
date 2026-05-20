# Part 84 Review

## Checks

- `cd go-core && go test ./internal/store ./internal/server`
- `make smoke CHECK_LLM=0 PYTHON=.venv/bin/python`
- `make review-status PYTHON=.venv/bin/python`
- `make workflow-doctor`
- `make local-stop && make acceptance-live CHECK_LLM=0 PYTHON=.venv/bin/python`
- `make secret-scan`
- `git diff --check`

## Findings

- Review-status initially failed against an old-style empty archived response because `agent_profiles` was `null`.
- The store now returns empty arrays, and review-status/smoke defensively treat legacy `null` as empty.
- Live acceptance was run after restarting the local stack so the empty-array behavior was served by the current Go binary.

## Follow-Up

- Full live acceptance should be run with a restarted Go process before committing.
