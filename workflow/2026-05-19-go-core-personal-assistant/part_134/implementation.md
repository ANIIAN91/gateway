# Part 134 Implementation

Implemented a self-contained smoke fixture for Agent scan preview memory scopes.

Changes:
- `Makefile` now passes `GO=$(GO)` into `scripts/smoke.sh`.
- `scripts/smoke.sh` now defines `GO`, creates a temporary non-secret Agent profile JSON, and runs `go run ./cmd/researchops-gateway ... agents preview` against that temp directory.
- Smoke asserts:
  - `files == 1`
  - `valid == 1`
  - `skipped == 0`
  - preview profile ID is `file-lab-server-ops`
  - preview `memory_scope` is `agent:custom-file-lab-server-ops`
  - no secret-shaped field names appear in the CLI preview payload.

The fixture is deleted through an exit trap and is never imported into the persistent Agent registry.
