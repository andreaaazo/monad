<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0009. Nix is checked by deadnix, statix and the parser of the pinned Nix

- Status: Accepted
- Date: 2026-12-11
- Area: `ci`
- Decided by: Claude, approved by user

## Context

Nix needs a static check that is pinned, strict and stable.

## Decision

- deadnix with `--fail --warn-used-underscore`, statix with every rule, and
  `nix-instantiate --parse` of the pinned Nix, which reads only
  `tools/checks/config/nix/nix.conf`.
- Details: `claude_docs/topics/ci.md`.

## Rejected

| Option | Why not |
| --- | --- |
| `nil diagnostics` for the static check | built from source, its own parser, unstable output |
