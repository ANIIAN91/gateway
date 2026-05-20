# Part 77 Contract: Bitwarden SSH Ops Agent Preflight

## Objective

Advance the Bitwarden SSH Ops Agent from a static planned descriptor to a safe local Agent readiness surface under the global Agents model.

## Scope

- Add a redacted Go status block for Bitwarden SSH Ops Agent local preflight.
- Add CLI and Makefile entry points for `bitwarden check` / `make bitwarden-check`.
- Update `GET /agents` so `bitwarden-ssh-ops` reflects SSH agent readiness instead of a pure placeholder.
- Add a frontend Agent settings card on `/#agents` for Bitwarden SSH Ops Agent readiness.
- Update smoke, render, review-status, docs, workflow state, and acceptance audit.

## Non-Goals

- Do not execute SSH commands.
- Do not query Bitwarden items or vault data.
- Do not print or return `BW_SESSION`.
- Do not persist Bitwarden credentials from the browser.
- Do not add a real remote operations job route in this Part.

## Acceptance Evidence

- Go tests cover redacted local Bitwarden SSH status and Agent Registry descriptors.
- Frontend build/render checks prove the Agent card renders under `/#agents`.
- Smoke validates `ops.bitwarden` status paths and Agent descriptor shape.
- `make bitwarden-check` reports local readiness without secret values.
