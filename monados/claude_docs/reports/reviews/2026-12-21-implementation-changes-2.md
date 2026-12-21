<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of changes, 2026-12-21

- Skill: /implementa
- Commit read: `310ebbf`, the worktree `tlp-intel-min-perf`.

## Agreed

- `claude_docs/reports/reviews/2026-12-21-changes-2.md`, findings 1 to 4, with the user's
  answer on 1. Level: full, as the review; `/revisiona` next, the second review of the work.

## Points

Two-way doors: the doc of a path; no code changed.

| # | Done | Files | Proof |
| --- | --- | --- | --- |
| 1 | yes: the floor not measured, with its sources and the trial on a laptop with Dynamic Boost; the budget 1250 | `power.md` | 1185 of 1250 words |
| 2 | yes: "not set yet (increment 7, ADR 0013)" | `power.md` | the review |
| 3 | yes: the floor at 100 after a revert | `power.md` | `10-tlp-func-cpu:375-382` |
| 4 | yes: the row "floor of an Intel CPU, % of its top turbo" | `power.md` | the review |

- Every bullet at 40 words or less, every cell at 25, no line past the width of the doc.

## Mutation trial

None: no code changed.

## Surface

None.

## Rollout

As `2026-12-21-implementation-the-two-tlp-profiles-at-their-extremes.md`.

## Checks

- In the worktree: the fast checks exit 0; the unit tests exit 0, nix-unit 115/115.

## Verified

- The text against the review; the counts. Nothing else to verify: no code changed.

## Way back

Revert the commit.

## Independent critique

- Level: full. The critics of `/revisiona` read it next.

No subagent ran: no critic at the full level, and no mutation trial, since no code changed.

## Sources

All read on 2026-12-21: the review; `310ebbf`; TLP 1.10.2; `task`, nix-unit 2.35.1.
