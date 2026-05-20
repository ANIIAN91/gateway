# Part 113 Contract

## Objective

Finish the dashboard inline-state simplification by moving the remaining Agent scan and Command copy status text to the shared primitive.

## Scope

- Extend `DashboardInlineState` for scan/copy success states.
- Replace local inline success/failure spans in `AgentPanel` and `CommandPanel`.
- Preserve scan/copy state machines, summaries, clipboard behavior, button behavior, and page markers.

## Non-Goals

- No changes to Agent scanning APIs.
- No changes to Command page command content.
- No new notification/toast layer.

## Acceptance

- Frontend build and render-check pass.
- Frontend source smoke still passes.
- Full no-secret acceptance passes.
- Workflow/final records mention Part 113.
