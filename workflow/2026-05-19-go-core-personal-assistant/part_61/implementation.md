# Part 61 Implementation

- `TelegramPanel.tsx` now exports `TelegramSettingsCard`.
- `TelegramPanel` and `OverviewPanel` both render the same card.
- `OverviewPanel` no longer uses a summary-only Telegram status card or Settings handoff button.
- `scripts/smoke.sh` checks that Overview includes the reusable `TelegramSettingsCard` marker.

## Verification

```bash
cd frontend && npm run build
make smoke CHECK_LLM=0 PYTHON=.venv/bin/python
```
