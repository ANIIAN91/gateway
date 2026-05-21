# Part 142 Implementation

## Changes

- Added `Store.DeleteTask`, `tasks.Service.Delete`, and HTTP `DELETE /tasks/{id}`.
- Added frontend `api.deleteTask`, dashboard hook wiring, and a Tasks page delete button.
- Added `taskStatusLabel` so internal states render as natural-language labels.
- Added frontend error unwrapping and LLM 401/403/404 guidance.
- Changed Telegram `/status` to return a readable gateway summary.

## Notes

LLM `/status` remains a local configuration readiness check. A provider can still reject a configured key at request time; the LLM Chat error now explains that distinction instead of showing raw JSON.
