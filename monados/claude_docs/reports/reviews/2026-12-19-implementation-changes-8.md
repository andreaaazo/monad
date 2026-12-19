<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of changes-8, 2026-12-19

- Skill: /implementa
- Commit read: `a2a46b1`, on `main`, with the change of increment 1, "Colours". Not part of
  it: `hosts/vader/host.nix`, `claude_docs/topics/ci/renovate.md`, `../armorer/`.

## Agreed

- `claude_docs/reports/reviews/2026-12-19-changes-8.md`, findings 1 to 5; finding 6 is for
  `/consegna`. Level: full, as the review; `/revisiona` next.

## Points

All two-way doors: docs and an ADR's title.

| # | Done | Files | Proof |
| --- | --- | --- | --- |
| 1 | yes: "whether it qualifies (README of the driver, chapter 22)" in the open point of Dynamic Boost | `graphics.md` | the text of `HEAD` |
| 2 | yes: TLP overwrites a `manual` level of CoreCtrl or LACT; the cost of waking a sleeping card is not measured | `power.md` | the text of `HEAD` |
| 3 | yes: the table "When another setting is worth it", four rows | `graphics.md` | the text of `HEAD` |
| 4 | yes: "The driver of AMD cards keeps ABM off, so no program can turn it on while it runs", 21 words with "it supersedes 0015" | ADR 0016, the register | the count of the cell |
| 5 | yes: "with and without a battery, on each mix of cards, on processors of both makers, on a real and a virtual machine" | `graphics.md` | `modules/graphics/tests.nix` |

- Budgets, counted whole: `graphics.md` 797 of 800, cut in five bullets to make room;
  `power.md` 1079 of 1100; ADR 0016 569 of 600. Every bullet at 40 words or less, every cell
  at 25 or less.

### The pull request against `main`

As `2026-12-19-implementation-changes-5.md`, with `-6`, `-7`, the cut of
`2026-12-19-implementation-budgets-of-the-docs.md`, and the points above.

## Mutation trial

None: no code changed.

## Surface

None.

## Rollout

As `2026-12-19-implementation-changes-5.md`.

## Checks

- On a copy of `a2a46b1` with the change: the unit tests exit 0, nix-unit 101/101; the fast
  checks exit 0 with the lint of YAML left out, which stops for want of the `uv` that `main`
  pins, on `main` alone too.

## Verified

- The counts of each file, bullet and cell. Not verified: the lint of YAML on this machine.

## Way back

As `2026-12-19-implementation-changes-5.md`.

## Independent critique

- Level: full, because the change is at the full level. The critics of `/revisiona` read it
  next.

No subagent ran: no critic at the full level, and no mutation trial, since no code changed.

## Sources

All read on 2026-12-19: the review; `HEAD` at `a2a46b1`; `task`, nix-unit 2.35.1.
