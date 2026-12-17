<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0022. The top folders are layers, and `core/` is named so

- Status: Accepted
- Date: 2026-12-13
- Area: `monados`
- Decided by: user

## Context

monados needs a layout where each folder says what it holds and which way the
dependencies go.

## Decision

- The top folders are layers: `contracts/`, `modules/`, `roles/`, `core/`, `hosts/`,
  `flake-modules/`, `installer/` and `docs/`. Dependencies point towards the schema
  (principle 2).
- The folder of what every machine needs is `core/` (the user chose it). There are no
  `utils`, `common`, `misc` or `helpers` folders, and no `src/`.
- Details: `claude_docs/principles.md`.

## Rejected

| Option | Why not |
| --- | --- |
| A `src/` folder | almost everything here is code, Nix needs no such folder, and nixpkgs, disko, flake-parts, home-manager and impermanence have none |
| `common/` as the name of `core/` | the user chose `core/` |

## Consequences

- A new top folder is a new layer: it gets its row in the table of principle 2 and in
  the map of `CLAUDE.md`.
