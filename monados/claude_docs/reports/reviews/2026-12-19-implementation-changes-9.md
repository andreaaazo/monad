<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of changes-9, 2026-12-19

- Skill: /implementa
- Commit read: `a2a46b1`, `main`, with the change of increment 1, "Colours". Not part of it:
  `hosts/vader/host.nix`, `claude_docs/topics/ci/renovate.md`, `../armorer/`.

## Agreed

- `claude_docs/reports/reviews/2026-12-19-changes-9.md`, findings 1 and 2. Level: full, as
  the review; `/revisiona` next.

## Points

Two-way doors: a doc and an ADR.

| # | Done | Files | Proof |
| --- | --- | --- | --- |
| 1 | yes: "TLP 1.11 maps `_ON_AC` to `_ON_PRF` and `_ON_BAT` to `_ON_BAL` (`rename.conf`), keeps `_ON_SAV`", and the slice then moves every key at once | `power.md` | `rename.conf` at `1.11.0`, read in the review |
| 2 | yes: the status quo of ADR 0016 has wrong colours "from when a program turns ABM on" | ADR 0016 | `amdgpu_dm.c`, the reset of the connector |

- Budgets, counted whole: `power.md` 1074 of 1100, that bullet 36 words; ADR 0016 571 of 600.

### The pull request against `main`

As `2026-12-19-implementation-changes-5.md`, with `-6` to `-8`, the cut of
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

- The two lines against their sources; the counts. Not verified: the lint of YAML here.

## Way back

As `2026-12-19-implementation-changes-5.md`.

## Independent critique

- Level: full, because the change is at the full level. The critics of `/revisiona` read it
  next.

No subagent ran: no critic at the full level, and no mutation trial, since no code changed.

## Sources

All read on 2026-12-19: the review; `HEAD` at `a2a46b1`; `task`, nix-unit 2.35.1.
