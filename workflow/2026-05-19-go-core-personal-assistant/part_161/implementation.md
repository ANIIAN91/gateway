# Part 161 Implementation

## Changes

- Makefile adds `AGENT_PROFILE_DIR`, `agents-preview`, and `agents-scan`.
- Command page Agent blocks include `make agents-preview` and `make agents-scan`.
- Render checks assert the new commands.
- README, Runbook, Review Packet, Acceptance, and final evidence mention the root-level Agent scan targets.

## Safety

- Targets call the existing non-secret preview/import CLI.
- Agent profile schema remains descriptor-only: `id`, `name`, `kind`, and `capability`.
