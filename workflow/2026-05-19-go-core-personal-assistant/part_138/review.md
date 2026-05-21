# Part 138 Review

## MAGI Review

### 1. 审视

Memory search and CLI context supported kind filtering, but HTTP `/memory/context` only accepted scope. That made API and CLI behavior diverge for Agent-scoped memory workflows.

### 2. 执行

Added `kind` to the context endpoint and covered mixed-case kind input so normalization continues to work.

### 3. 提升

The Memory API is now more consistent across Web/API/CLI surfaces, while LLM recall remains scoped only by `memory_scope` unless a future feature explicitly adds kind selection.

## Residual Risk

The frontend Memory panel still uses search rather than context output. That is acceptable for now because context is primarily consumed by API, CLI, and LLM recall paths.
