<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0024. The composition root wires every layer, from one list of modules

- Status: Accepted
- Date: 2026-12-13
- Area: `flake-modules`
- Decided by: user

## Context

The hosts, the docs, the tests and the benchmarks need the same modules, and the
frameworks (disko, home-manager, impermanence) must reach the slices without opening
every input to them.

## Decision

- `flake-modules/nixos-modules.nix` says once what monados is made of:
  `nixosModules.slices` and `nixosModules.default` (the user decided).
- The frameworks are wired there; `inputs` never reaches a module.
- The composition root has no logic: no conversions, no conditions.
- Details: `claude_docs/code/flake-modules.md`.

## Rejected

| Option | Why not |
| --- | --- |
| `inputs` through `specialArgs` | any slice could reach any input; the composition root wires disko |
| A shorthand conversion in `mkHost` | logic in the composition root; the user rejected it |
