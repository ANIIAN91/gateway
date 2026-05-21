# Part 126 Summary

Part 126 added CLI parity for audited Memory Forget.

Outputs:
- `memory forget ID [REASON]` calls `Store.ForgetMemory` and returns the forgotten memory JSON.
- CLI tests prove the command removes the memory and writes `forget_memory` audit evidence.
- Command page, Runbook, API, review packet, and final workflow records mention the CLI path.

This keeps Memory hygiene consistent across Web, API, and terminal workflows without changing storage, scanner rules, Agent execution, or credential handling.
