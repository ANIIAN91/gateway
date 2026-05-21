# Part 135 Implementation

Implemented a narrow Agent scan UX improvement.

Changes:
- Added `dashboardNavigation.ts` with `openDashboardHash`.
- Replaced the local Agent row hash helper with the shared helper.
- `AgentFileScanCard` now distinguishes `Preview pending`, `No profiles`, `Ready`, and `Needs review`.
- Empty scan previews render `No profiles detected` plus an `Open Commands` button that jumps to the existing local Agent profile template.
- Render/source smoke checks now cover the empty scan action.

No API, scanner, persistence, or credential behavior changed.
