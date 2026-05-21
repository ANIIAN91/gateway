# Part 142 Summary

Part 142 improved task cleanup and status readability.

- Tasks can now be deleted through `DELETE /tasks/{id}` and the Tasks page.
- Task states render as natural-language labels in the UI.
- LLM provider authorization failures no longer surface as raw JSON.
- Telegram `/status` now returns a readable summary.

Next recommended step: add explicit Telegram memory commands such as `/remember` and `/memory` once the user confirms the Telegram chat flow feels correct.
