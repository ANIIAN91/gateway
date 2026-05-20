# Part 89 Summary

CLI Agent scanning now has a read-only preview path:

- `agents preview [DIR]` returns the same non-mutating preview information as `GET /agents/scan`.
- `agents scan [DIR]` remains the import path.
- Command page and docs now show preview-before-import for both HTTP and CLI workflows.
- A CLI test proves preview does not create Agent Profile records.
