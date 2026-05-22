# Part 160 Local Research

## Findings

- `scripts/local-stack-status.sh` and `scripts/review-status.sh` carried near-identical `print_process_status` and `print_recent_log_error` functions.
- The only behavioral difference was that local status prints the pid-file path while review status does not.
- Both scripts need to keep emitting the same public field names because handoff checks and user troubleshooting depend on them.

## Decision

Create `scripts/status-helpers.sh` with:

- `print_process_status LABEL PID_FILE [SHOW_PID_FILE]`
- `print_recent_log_error LABEL LOG_FILE`

The optional third argument preserves the local-status pid-file detail without adding another helper.
