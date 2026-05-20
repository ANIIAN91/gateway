# Part 89 Contract

## Goal

Add a non-mutating CLI Agent scan preview so terminal users can inspect local Agent profile files before importing them.

## Scope

- Add `agents preview [DIR]` to the Go CLI.
- Reuse the existing backend preview shape from `GET /agents/scan`.
- Prove the CLI preview does not write Agent Profiles into SQLite.
- Update Command page, docs, smoke markers, and workflow records.

## Non-goals

- No new profile fields.
- No executable Agent routes.
- No secret-bearing scan behavior.

## Acceptance

- CLI test proves `agents preview` returns detected profiles and leaves `agents list` empty.
- Command page exposes both preview and import commands.
- Go tests, frontend build/render-check, workflow doctor, live acceptance, secret scan, and handoff-check pass.
