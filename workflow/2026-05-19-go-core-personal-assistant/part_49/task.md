# Part 49 Task

## Objective

Expose and verify the executor URL used by Go core so local acceptance cannot be misled by an old ready process.

## Checklist

- [x] Inspect Go status payload, tests, frontend type, smoke, and start scripts.
- [x] Add `config.python_executor_url` to Go status.
- [x] Add server tests for the field.
- [x] Update frontend typing and API docs.
- [x] Make smoke require `config.python_executor_url`.
- [x] Make `start-go-core` validate the executor URL before reusing a ready process.
- [x] Make `review-status` print the Go configured executor URL.
- [x] Run final verification and commit.

## Status

Part 49 complete; implementation and default acceptance passed after restarting the Go core.
