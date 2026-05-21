# Part 131 Summary

Part 131 added memory scope visibility to Agent scan preview.

Outputs:
- `GET /agents/scan` preview profiles include resulting non-secret `memory_scope`.
- CLI `agents preview` includes the same field.
- The Agents page scan card shows copyable preview memory scopes before import.
- Tests and docs cover the read-only preview behavior.

This improves scan-before-import review and makes custom Agent Memory/LLM usage clearer without changing scanner file schema or enabling custom Agent execution.
