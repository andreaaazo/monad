<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0023. A capability is a slice turned on by a role, not part of `core/`

- Status: Accepted
- Date: 2026-12-13
- Area: `modules`
- Decided by: user

## Context

Several capabilities would run on every machine today, the store of Nix grows on any of
them, but a server will have a structure of its own.

## Decision

- Code goes to `core/` only when every machine needs it. Every other capability is a
  slice in `modules/`, off by default, turned on by a role.
- The Nix slice is a slice too, even if the store of every machine grows (the user
  decided).
- Details: `claude_docs/code/modules.md`.

## Rejected

| Option | Why not |
| --- | --- |
| Audio in `core/` | a server is silent |
| Network in `core/` | a server may want another network |
| Boot in `core/` | a server may want another boot loader |
| The Nix slice in `core/` | a server will have a structure of its own (the user decided) |
| Bluetooth in `core/` | it serves keyboards, mice and headphones, and a server does not want it |

## Consequences

- What NixOS or facter turn on by themselves reaches a role without the slice: `core/`
  must then turn it off (see the open points of
  `claude_docs/code/modules/bluetooth.md`).
