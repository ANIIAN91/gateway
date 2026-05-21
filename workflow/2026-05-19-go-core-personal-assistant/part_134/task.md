# Part 134 Task

1. Add `GO` passthrough to the Makefile smoke target.
2. Add a temp `*.agent.json` Agent profile fixture to `scripts/smoke.sh`.
3. Use CLI `agents preview` against that temp directory.
4. Assert preview count, profile ID, and resulting `memory_scope`.
5. Update workflow and review handoff documentation.
