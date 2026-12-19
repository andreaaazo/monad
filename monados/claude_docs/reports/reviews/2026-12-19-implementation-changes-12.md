<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of changes-12, 2026-12-19

- Skill: /implementa
- Commit read: `a2a46b1`, `main`, with the change of increment 1, "Colours". Not part of it:
  `hosts/vader/host.nix`, `claude_docs/topics/ci/renovate.md`, `../armorer/`, and the
  `.gitkeep` of `claude_docs/reports/`, deleted by another session.

## Agreed

- `claude_docs/reports/reviews/2026-12-19-changes-12.md`, findings 1 to 4. Level: full, as
  the review; `/revisiona` next.

## Points

Two-way doors: docs.

| # | Done | Files | Proof |
| --- | --- | --- | --- |
| 1 | yes: "a slice adds its line to `flake-modules/vm-tests.nix`, a host none; `test:iso` is in `flake-modules/installer.nix`" | `tests.md` | `flake-modules/vm-tests.nix` maps `nixosConfigurations` |
| 2 | yes: `1e02` covers cards to come, whose numbers grow; the driver turns off cards from GA102 on, the limit of `finegrained`; `i915` keeps Tiger Lake to Meteor Lake and Arc DG1, DG2 | `graphics.md`, `power.md` | the text of `HEAD` |
| 3 | yes: the row of `machine.nix`: "where it writes the kind of machine, read through nixpkgs" | `tests.md` | `tests/machine.nix` |
| 4 | yes: "a wide monitor, so a condition on it fails" | `graphics.md` | the mutant of the monitor in `2026-12-19-implementation-changes-10.md` |

- Budgets, counted whole: `graphics.md` 799 of 800, `power.md` 1096 of 1100, `tests.md` 799
  of 800; every bullet at 40 words or less, every cell at 25 or less. The bullet on the
  scripts of the VM tests stands alone again, as on `HEAD`.

### The pull request against `main`

As `2026-12-19-implementation-changes-5.md`, with `-6` to `-11`, the cut of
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

All read on 2026-12-19: the review; `HEAD` at `a2a46b1`; `flake-modules/`; `task`, nix-unit
2.35.1.
