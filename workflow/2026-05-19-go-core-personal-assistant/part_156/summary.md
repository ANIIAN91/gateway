# Part 156 Summary

## Result

Restart now means all managed local services: Telegram bot, Go core, Python executor, and Web frontend.

## Handoff

- Use `make telegram-start` / `make telegram-stop` for the background Telegram bot process.
- Use `make local-restart PYTHON=.venv/bin/python` to restart the whole local stack, including Telegram when configured.
- Telegram `/restart` queues that all-service restart after replying; Telegram may briefly disconnect while the new bot starts.
- Check `logs/restart-all-services.log` for `/restart` execution and `logs/telegram-bot.log` for Telegram polling/menu errors.
