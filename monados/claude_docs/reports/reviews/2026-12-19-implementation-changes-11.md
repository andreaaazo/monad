<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of changes-11, 2026-12-19

- Skill: /implementa
- Commit read: `a2a46b1`, `main`, with the change of increment 1, "Colours". Not part of it:
  `hosts/vader/host.nix`, `claude_docs/topics/ci/renovate.md`, `../armorer/`.

## Agreed

- `claude_docs/reports/reviews/2026-12-19-changes-11.md`, findings 1 to 5, all minor. Level:
  full, as the review; `/revisiona` next.

## Points

Two-way doors: docs and an ADR.

| # | Done | Files | Proof |
| --- | --- | --- | --- |
| 1 | yes: the monitor of the case like `vader` is "wider on purpose" | `graphics.md` | `tests.nix`, `hosts/vader/facter.json` |
| 2 | yes: "a slice or host adds its line to `flake-modules/vm-tests.nix`" | `tests.md` | `flake-modules/installer.nix` wires `test:iso` |
| 3 | yes: "(the user decided)" beside ADRs 0004, 0006 and 0008 | `graphics.md`, `power.md` | the ADRs, "Decided by: user" |
| 4 | yes: "`1e02`, the lowest device of the open modules, is the limit (README of the driver)" | `graphics.md` | `report.nix` |
| 5 | yes: `boot.extraModprobeConfig` loses on principle 12, free text, applied by kmod before the command line | ADR 0016 | kmod v31, `libkmod-config.c` |

- Budgets, counted whole: `graphics.md` 799 of 800, `power.md` 1087 of 1100, `tests.md`
  796, ADR 0016 600; every bullet at 40 words or less, every cell at 25 or less.

### The pull request against `main`

As `2026-12-19-implementation-changes-5.md`, with `-6` to `-10`, the cut of
`2026-12-19-implementation-budgets-of-the-docs.md`, and the points above; names and
descriptions as the code has them.

## Mutation trial

None: no code changed.

## Surface

None.

## Rollout

As `2026-12-19-implementation-changes-5.md`.

## Checks

- On a copy of `a2a46b1` with the change: the unit tests exit 0, nix-unit 102/102; the fast
  checks exit 0 with the lint of YAML left out, which stops for want of the `uv` that `main`
  pins, on `main` alone too.

## Verified

- Each line against its source; the counts. Not verified: the lint of YAML here.

## Way back

As `2026-12-19-implementation-changes-5.md`.

## Independent critique

- Level: full, because the change is at the full level. The critics of `/revisiona` read it
  next.

No subagent ran: no critic at the full level, and no mutation trial, since no code changed.

## Sources

All read on 2026-12-19: the review; `HEAD` at `a2a46b1`; `task`, nix-unit 2.35.1.
