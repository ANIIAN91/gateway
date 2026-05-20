# Part 81 Task

## Inspect

- Part 80 added source-level smoke markers for the custom Agent archive action.
- The main App SSR render uses fallback built-in Agents before async data loads, so it cannot prove a custom Agent row renders the archive button.

## Execute

- Import `AgentPanel` in the render-check script.
- Render it with a fake built-in Agent and a fake custom Agent.
- Assert `Archive Lab Server Ops` appears.
- Assert `Archive Core Gateway Agent` does not appear.

## Improve

- Make future regressions in custom-vs-built-in archive visibility fail during the normal frontend verification path.
