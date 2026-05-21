# Part 138 Implementation

Implemented HTTP memory context kind filtering.

Changes:
- `memorySubroutes` passes `kind` into `memoryContext`.
- `memoryContext` now builds `store.MemoryFilter` with scope and kind.
- `recallMemoryMessages` passes an empty kind so default LLM recall remains unchanged.
- Added `TestMemoryContextAcceptsKindFilter`.
- Updated `docs/API.md`.

This aligns HTTP `/memory/context` with Memory search and CLI context filtering.
