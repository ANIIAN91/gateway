# Part 147 Summary

Part 147 refined the LLM flow around provider choice and page responsibility.

- LLM provider choices now include OpenAI Chat, OpenAI Responses, and Local Codex.
- Local Codex runs through the local Codex CLI in read-only ephemeral mode and is ready without API credentials.
- OpenAI API calls accept root, `/v1`, or full endpoint base URLs for both supported API shapes.
- The Web LLM page no longer exposes Agent Memory Scope controls, while API-level scoped recall remains available.
- Tests cover Local Codex routing, OpenAI Responses routing, full endpoint URL compatibility, and saved config usage.

Next recommended step: restart the local Go core so the running UI uses the new provider routing.
