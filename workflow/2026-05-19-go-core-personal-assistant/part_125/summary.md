# Part 125 Summary

Part 125 added an audited Memory Forget lifecycle.

Outputs:
- `Store.ForgetMemory` deletes a memory in a transaction and records `forget_memory` audit evidence.
- `DELETE /memory/{memory_id}` exposes local memory forgetting through the Go API.
- The Memory page has a two-step Forget/Confirm control for each memory row.
- Command/API/Runbook/ReviewPacket docs mention the delete path.
- Tests and render/source smoke cover the lifecycle.

This improves long-running memory hygiene without changing memory schema, Agent execution, scanner rules, or credential handling.
