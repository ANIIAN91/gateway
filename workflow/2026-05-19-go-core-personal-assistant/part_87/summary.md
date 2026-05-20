# Part 87 Summary

Agent scan now has a diagnostic preview layer:

- `GET /agents/scan` reports local scan directory health without importing profiles.
- `POST /agents/scan` remains the import action.
- The Agents page shows an `Agent File Scan` status card with directory, valid file count, and scan errors.
- `make review-status` reports scan directory, file count, valid profile count, and error count.
- Smoke validates the preview shape without changing user Agent profiles.
