# Part 103 Summary

LLM memory recall is now visible and controllable from the Web UI:

- `Use Memory` defaults on and sends `include_memory`.
- Turning it off sends `include_memory:false`.
- Recalled memories returned by `/llm/chat` are shown under the reply.
- Render-check covers both the LLM page marker and a sample recalled-memory row.
