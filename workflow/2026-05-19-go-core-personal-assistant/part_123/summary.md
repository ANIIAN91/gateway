# Part 123 Summary

Part 123 connected Agent-scoped Memory to LLM Chat.

Outputs:
- `/llm/chat` accepts optional `memory_scope`.
- Omitting `memory_scope` preserves the prior all-scope memory recall behavior.
- LLM memory recall can now be restricted to a scope such as `agent:s3-backup-server`.
- A Go test proves scoped recall excludes unrelated global memory.
- Memory and LLM pages share `AgentMemoryScopeButtons`.
- API/Runbook docs mention scoped LLM memory recall.

Custom Agents still remain non-executing registry descriptors; this change only controls memory recall scope.
