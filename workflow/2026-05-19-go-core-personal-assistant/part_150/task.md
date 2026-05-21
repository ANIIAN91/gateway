# Part 150 Task

## Inspect

The LLM provider split was complete, but the workflow still had two UX edges:

- S3 and Bitwarden Agent rows opened the Command page even though their settings/status live on Agents.
- Local Codex authentication failures could still look like remote-provider key failures.

## Execute

- Support `#agents:<section>` dashboard hashes while preserving existing tab hashes.
- Mark S3 and Bitwarden Agent settings/status cards as dashboard sections.
- Route S3 and Bitwarden built-in Agent actions to the matching in-page sections.
- Add a Local Codex 401 error message that points to Codex CLI credentials instead of LLM API key storage.
- Extend frontend render-check assertions for `#agents:s3-config` and for absence of Memory Scope controls on LLM.

## Improve

The Agent page now works more like an operations surface: built-in Agent rows lead to their owned UI, while Command remains the terminal command reference.
