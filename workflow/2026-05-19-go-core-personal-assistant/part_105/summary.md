# Part 105 Summary

Memory recall/filtering is better protected:

- Memory `kind` filters now normalize before querying.
- Store tests cover mixed-case kind filters.
- Server tests prove LLM memory recall can be disabled per request without injecting a system memory message.
