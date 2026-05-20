# Part 80 Summary

Part 80 adds soft archive for custom Agent Profiles.

## Delivered

- `POST /agents/{id}/archive` disables custom profiles without deleting rows.
- CLI `agents archive ID [REASON]` provides the same lifecycle operation.
- `/#agents` shows an archive icon only for custom Agent rows.
- Active registry/list output hides archived profiles.
- Built-in Agents are not archivable.

## Handoff

Use `/#agents` to create and archive local custom Agent Profiles. Profiles remain non-secret descriptors and still do not execute work.
