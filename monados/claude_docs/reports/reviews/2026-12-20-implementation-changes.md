<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of changes, 2026-12-20

- Skill: /implementa
- Commit read: `a2a46b1`, `main`, with the change of increment 1, "Colours". Not part of it:
  `hosts/vader/host.nix`, `claude_docs/topics/ci/renovate.md`, the deleted `.gitkeep` of
  `claude_docs/reports/`, `../armorer/`.

## Agreed

- `claude_docs/reports/reviews/2026-12-20-changes.md`, findings 1 and 2, with the user's
  answer on 1; 3 and 4 are for `/consegna`. Level: full, as the review; `/revisiona` next.

## Points

Two-way doors: docs.

| # | Done | Files | Proof |
| --- | --- | --- | --- |
| 1 | yes: `- Budget: 1150 words (the user decided, 2026-12-20)`; the sources back beside their facts: `ucsi/psy.c`, `tlp-func-base.in`, `45-tlp-func-gpu`, `xe_pci.c`, `tlp.conf.in`, `amdgpu_pm.c`, `tlp.nix`, `tlp.rules.in` | `power.md` | `git show HEAD:monados/claude_docs/code/modules/power.md` |
| 2 | yes: "beside NVIDIA older than GA102, whose card otherwise never turns off", wrapped | `graphics.md` | the text of `HEAD` |

- Budgets, counted whole: `power.md` 1101 of 1150, `graphics.md` 797 of 800; every bullet at
  40 words or less, no line past the width of the doc. ABM is named once in "Left out" now,
  its keeper in "Rejected".

### The pull request against `main`

As `2026-12-19-implementation-changes-5.md`, with `-6` to `-12`, the cut of
`2026-12-19-implementation-budgets-of-the-docs.md`, and the points above; names, counts and
descriptions as the code and the last run have them.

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

- Each source against the text of `HEAD`; the counts. Not verified: the lint of YAML here.

## Way back

As `2026-12-19-implementation-changes-5.md`.

## Independent critique

- Level: full, because the change is at the full level. The critics of `/revisiona` read it
  next.

No subagent ran: no critic at the full level, and no mutation trial, since no code changed.

## Sources

All read on 2026-12-20: the review; `HEAD` at `a2a46b1`; `task`, nix-unit 2.35.1.
