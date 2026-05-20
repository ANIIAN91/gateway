# Part 75 Summary

Go core now owns the Agent Registry through `GET /agents`. The frontend `Agents` page consumes that endpoint and only uses static fallback rows before data loads. The registry returns current core, LLM, Telegram, S3 Backup Server, and planned Bitwarden SSH Ops Agent descriptors without credential material.

Smoke now validates the registry contract, including the S3 Backup Server Agent route/job type and the planned Bitwarden SSH Ops Agent state.
