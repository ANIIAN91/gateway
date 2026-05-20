# Part 83 Summary

Part 83 adds archived custom Agent Profile visibility and restore.

## Delivered

- `GET /agents/archived` lists archived custom profiles.
- `POST /agents/{id}/restore` restores archived custom profiles.
- CLI `agents archived` and `agents restore` mirror the API.
- `/#agents` has an Archived Agent Profiles panel with restore action.

## Handoff

Use `/#agents`, `GET /agents/archived`, or `agents archived` to inspect archived profiles. Use restore to make a profile active again without creating a duplicate.
