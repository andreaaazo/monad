<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0008. Every Nix that does work is the pinned one

- Status: Accepted
- Date: 2026-12-11
- Area: `flake.nix`
- Decided by: user

## Context

The Nix of the machine differs from one PC to another, and from CI.

## Decision

- The Nix of the machine only bootstraps the Nix of `flake.lock`; builds and evaluations
  pass `--no-update-lock-file`.
- What passes on the PC must pass in CI (the user decided): `flake:check` and
  `test:unit` read the repo through `git+file://`, and `flake:check` uses an empty store
  in memory.
- Details: `claude_docs/code/flake.md`.

## Rejected

| Option | Why not |
| --- | --- |
| Docker or a devShell to pin Nix | the bootstrap through `flake.lock` pins it without either |
