# Part 91 Summary

LLM runtime readiness is now visible through the central status path:

- `/status.llm` reports redacted base URL host, model, API-key configured flag, and ready flag.
- LLM Settings displays runtime readiness and base URL host.
- Smoke and review-status now assert/print runtime LLM readiness separately from local `.env` preflight.
