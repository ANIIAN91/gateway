# Part 82 Summary

Part 82 adds custom Agent Profile editing.

## Delivered

- `POST /agents/{id}` updates custom profile name, kind, and capability.
- CLI `agents update ID NAME [KIND] [CAPABILITY]` provides the same update path.
- `/#agents` shows an edit icon only for custom Agent rows.
- Render and smoke checks now cover custom-only edit wiring.

## Handoff

Use `/#agents` or `agents update` to correct local custom Agent Profile descriptors. Profiles remain non-secret registry entries and do not execute work.
