# Part 85 Summary

The frontend page map now matches the user correction:

- `/#commands` owns all Local Check Command blocks.
- `/#llm` owns LLM Settings and LLM Chat.
- `/#telegram` owns Telegram Bot Settings.
- `/` owns Core Gateway Agent.
- `/#agents` owns Agent Registry scanning, custom Agent lifecycle, S3 Backup Server Agent config, and Bitwarden SSH Ops readiness.
- The standalone S3 Backup page has been removed; legacy `#backup` falls back to Overview.

Docs now explain creating a custom Agent Profile through `POST /agents` or the Agents page, then scanning it through `GET /agents`, `GET /agents/archived`, or the `Scan Agents` button.
