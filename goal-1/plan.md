# MAGI Goal Plan

## Goal Interpretation

Use the `magi_goal_runner` agent pattern and the `$magi-goal-workflow` skill to initialize a file-state-driven goal in this repository, then continue through MAGI Review / Execution / Evolution cycles.

The visible user input says to initialize from "the idea below"; the user later explicitly confirmed the intended scope as the current repository's ResearchOps Gateway acceptance/review path.

## Final Deliverable

- A numbered MAGI goal directory with `input.md`, `plan.md`, and `tasks.md`.
- A primary task queue in `tasks.md` that can be resumed safely.
- MAGI cycle records for each executed task.
- Verification evidence for each completed task.
- Current ResearchOps Gateway review/acceptance evidence using repository handoff commands.

## Non-goals

- Do not rewrite `goal-1/input.md`.
- Do not create root-level outline workflow files.
- Do not modify implementation files until the goal files exist and a task explicitly allows it.
- Do not reinterpret the confirmed scope beyond the current repository's ResearchOps Gateway acceptance/review path.

## Assumptions

- This is the first MAGI goal in this repository, so the next directory is `goal-1`.
- No `AGENTS.md` constraints are present in the current repository scope.
- The user confirmation is enough to proceed with the repository acceptance/review path.
- The outline-guided workflow is not needed yet. It may be added under `goal-1/outline/` only if acceptance work reveals complex multi-part changes.

## Context

- Repository: `researchops_gateway_agent (Copy)`.
- Existing workflow docs are under `workflow/`, but no `goal-[num]` folder existed before this goal.
- A subagent was launched as the requested `magi_goal_runner` audit agent and reported that `goal-1` is the correct next directory and no outline plugin is needed from the visible objective alone.
- Task 4 continuation launched a second read-only `magi_goal_runner` audit agent. It confirmed that Task 4 is the first unfinished task, code implementation is not safe without the omitted idea text, and no outline plugin is warranted yet.
- `goal-1/scope.md` records the current scope status: no confirmed implementation scope, with the existing repository acceptance path listed only as a candidate.
- User then confirmed: `按当前仓库的 ResearchOps Gateway 验收/交接路径继续推进`.

## Risk List

- Scope drift: acceptance or implementation work could exceed the confirmed ResearchOps Gateway review/acceptance path.
- Workflow drift: outline files could accidentally become the primary queue instead of `tasks.md`.
- Verification weakness: file presence alone does not prove MAGI cycles were followed.
- Clean-worktree risk: `make handoff-check` requires a clean worktree, but MAGI goal files are currently untracked and may make that command unsuitable until the user requests a commit or clean-tree handoff.

## Execution Strategy

1. Initialize the required MAGI files before any implementation edits.
2. Keep `tasks.md` as the only execution queue.
3. Execute one small task per MAGI cycle.
4. After every third ordinary task, run a comprehensive debug-review cycle.
5. For the confirmed scope, start with `make review-status PYTHON=.venv/bin/python`, then run the primary no-secret acceptance command `make acceptance-live CHECK_LLM=0 PYTHON=.venv/bin/python`.
6. If project complexity increases, create embedded outline files only under `goal-1/outline/`, then translate executable work back into `tasks.md`.

## Verification Strategy

- Inspect file presence and contents for `goal-1/input.md`, `goal-1/plan.md`, and `goal-1/tasks.md`.
- Use command output as validation evidence in `tasks.md`.
- For future code changes, run the smallest relevant tests first, then broader checks when shared behavior is affected.
- Treat missing or indirect evidence as incomplete.

## Rollback Strategy

- Workflow-only initialization can be rolled back by removing `goal-1/` if explicitly requested.
- Future implementation changes must record modified files and verification evidence in `tasks.md`.
- Do not revert unrelated user changes.

## Subagent Strategy

- Use subagents only for explicitly bounded sidecar work.
- The first subagent is a read-only `magi_goal_runner` audit agent.
- Do not delegate critical-path edits that the main agent can perform immediately.

## Outline-plugin Strategy

No outline plugin is active at initialization. If later work involves multiple dependent stages, module contracts, or final integration records, initialize the outline plugin under `goal-1/outline/` only and keep `goal-1/tasks.md` authoritative.

## Stop Conditions

- Stop and request user input if acceptance reveals a product decision that exceeds the confirmed review/acceptance path.
- Stop before destructive commands or unrelated rewrites.
- Stop if verification contradicts a claimed completed task.
- The previous missing-idea blocked state is resolved by user confirmation of the ResearchOps Gateway review/acceptance path.
