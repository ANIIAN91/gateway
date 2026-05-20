# Part 60 Summary

The frontend LLM tab now mirrors the CLI preflight workflow:

- runtime model is visible from `/status`;
- `make llm-check` is available as a copyable local command;
- credentialed acceptance command is listed next to the check.

This gives browser reviewers a clear path from LLM settings to local verification without exposing API keys.
