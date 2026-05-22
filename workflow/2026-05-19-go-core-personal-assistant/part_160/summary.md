# Part 160 Summary

## Result

Shared process/log status diagnostics now live in `scripts/status-helpers.sh`.

## Handoff

- `make local-status PYTHON=.venv/bin/python` still shows pid files plus managed states.
- `make review-status PYTHON=.venv/bin/python` still shows managed states and Telegram log diagnostics.
- Future status-script diagnostics should reuse `scripts/status-helpers.sh`.
