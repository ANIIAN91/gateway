# Part 162 Summary

## Result

Telegram slow replies are now diagnosable from the bot log:

```text
telegram update processed: update_id=... kind=chat handler_ms=... send_ms=... total_ms=...
```

Plain chat also sends Telegram `typing` feedback while Local Codex or the selected LLM provider generates the answer.
