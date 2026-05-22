#!/usr/bin/env bash
set -euo pipefail

WORKFLOW_DIR="${WORKFLOW_DIR:-workflow/2026-05-19-go-core-personal-assistant}"
LINE_LIMIT="${WORKFLOW_LINE_LIMIT:-600}"

fail() {
	echo "workflow doctor: $*" >&2
	exit 1
}

require_file() {
	local path="$1"
	if [ ! -s "$path" ]; then
		fail "missing or empty file: $path"
	fi
}

require_text() {
	local needle="$1"
	local path="$2"
	if ! grep -Fq "$needle" "$path"; then
		fail "missing expected text in $path: $needle"
	fi
}

reject_text() {
	local needle="$1"
	local path="$2"
	if grep -Fq "$needle" "$path"; then
		fail "stale text found in $path: $needle"
	fi
}

require_file "$WORKFLOW_DIR/00_goal.md"
require_file "$WORKFLOW_DIR/01_global_plan.md"
require_file "$WORKFLOW_DIR/02_global_research.md"
require_file "$WORKFLOW_DIR/03_outline.md"
require_file "$WORKFLOW_DIR/04_global_state.md"
require_file "$WORKFLOW_DIR/05_change_log.md"
require_file "$WORKFLOW_DIR/06_global_review.md"
require_file "$WORKFLOW_DIR/07_architecture_rules.md"
require_file "$WORKFLOW_DIR/08_file_size_audit.md"
require_file "$WORKFLOW_DIR/final/integration.md"
require_file "$WORKFLOW_DIR/final/acceptance_audit.md"
require_file "$WORKFLOW_DIR/final/final_review.md"
require_file "$WORKFLOW_DIR/final/final_output.md"
require_file "$WORKFLOW_DIR/final/verification_evidence.md"
require_file "$WORKFLOW_DIR/final/recent_magi_evidence.md"

mapfile -t parts < <(find "$WORKFLOW_DIR" -maxdepth 1 -type d -name 'part_[0-9]*' | sort -V)
if [ "${#parts[@]}" -eq 0 ]; then
	fail "no part directories found under $WORKFLOW_DIR"
fi

expected=1
latest=0
for part in "${parts[@]}"; do
	base="${part##*/}"
	number="${base#part_}"
	expected_label="$(printf "%02d" "$expected")"
	if [ "$number" != "$expected_label" ]; then
		fail "non-contiguous part directory: got $base, expected part_$expected_label"
	fi
	for name in contract.md task.md implementation.md review.md summary.md; do
		require_file "$part/$name"
	done
	latest=$expected
	expected=$((expected + 1))
done

latest_label="$(printf "%02d" "$latest")"
if ! grep -Eq "(Part ${latest}|Part ${latest_label}|part_${latest_label})" "$WORKFLOW_DIR/04_global_state.md"; then
	fail "global state does not mention latest part: part_$latest_label"
fi

if ! grep -Eq "(Part ${latest}|Part ${latest_label}|part_${latest_label})" "$WORKFLOW_DIR/final/acceptance_audit.md"; then
	fail "acceptance audit does not mention latest part: part_$latest_label"
fi

require_text "Frontend page ownership matches user correction" "$WORKFLOW_DIR/final/acceptance_audit.md"
require_text "LLM settings on LLM, Telegram settings on Telegram Bot" "$WORKFLOW_DIR/final/acceptance_audit.md"
require_text "verification_evidence.md" "$WORKFLOW_DIR/final/final_output.md"
require_text "Python tests passed" "$WORKFLOW_DIR/final/final_output.md"
require_text "Python tests passed" "$WORKFLOW_DIR/final/verification_evidence.md"
require_text "Current Handoff Gate" "$WORKFLOW_DIR/final/verification_evidence.md"
require_text "recent_magi_evidence.md" "$WORKFLOW_DIR/final/verification_evidence.md"
require_text "Recent MAGI Spiral Evidence" "$WORKFLOW_DIR/final/recent_magi_evidence.md"
reject_text "Agent-owned Telegram settings" "$WORKFLOW_DIR/final/acceptance_audit.md"
reject_text "renders \`/#agents\` with Telegram Bot Settings" "$WORKFLOW_DIR/final/acceptance_audit.md"
reject_text "renders \`/#telegram\` / \`?tab=telegram\` without that settings form" "$WORKFLOW_DIR/final/acceptance_audit.md"
reject_text "Python 19 passed" "$WORKFLOW_DIR/final/final_output.md"
reject_text "Python 19 passed" "$WORKFLOW_DIR/final/verification_evidence.md"
reject_text "reduced to 240 lines" "$WORKFLOW_DIR/final/final_output.md"
reject_text "reduced to 402 lines" "$WORKFLOW_DIR/final/final_output.md"
reject_text "to 121 lines" "$WORKFLOW_DIR/final/final_output.md"

while IFS= read -r file; do
	count="$(wc -l < "$file")"
	if [ "$count" -gt "$LINE_LIMIT" ]; then
		fail "workflow file exceeds ${LINE_LIMIT} lines: $file ($count)"
	fi
done < <(find "$WORKFLOW_DIR" -type f -name '*.md' | sort)

while IFS= read -r file; do
	case "$file" in
		docs/ORIGINAL_PLAN.md|frontend/package-lock.json)
			continue
			;;
	esac
	if [ ! -f "$file" ]; then
		continue
	fi
	count="$(wc -l < "$file")"
	if [ "$count" -gt "$LINE_LIMIT" ]; then
		fail "tracked file exceeds ${LINE_LIMIT} lines without exception: $file ($count)"
	fi
done < <(git ls-files)

echo "workflow doctor ok"
