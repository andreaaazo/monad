<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of changes 2, 2026-12-21

- Skill: /implementa
- Commit read: `f0790c1`, the worktree `tlp-intel-min-perf`.

## Agreed

- `claude_docs/reports/reviews/2026-12-21-changes-3.md`, findings 1 to 3, which the user
  chose to fix before the delivery; 4 has no fix. Level: full; `/consegna` next, no review.

## Points

Two-way doors: the doc of a path; no code changed.

| # | Done | Files | Proof |
| --- | --- | --- | --- |
| 1 | yes: the floor after a revert, at 100, or at the top without turbo once on battery | `power.md` | `intel_pstate.c:1652-1658` |
| 2 | yes: the speed kept on mains; the cap of `nvidia-powerd` wins; the trial where Dynamic Boost acts, and its rule | `power.md` | `intel_pstate.c:2896-2905`; the design's "Rollout" |
| 3 | yes: "The governor is not set"; the open point names the gate of ADR 0013 | `power.md` | ADR 0013, "Decision" |

- `power.md`: 1200 of 1250 words; every bullet at 40 or less, no line past its width.

## Mutation trial

None: no code changed.

## Surface

None.

## Rollout

As `2026-12-21-implementation-the-two-tlp-profiles-at-their-extremes.md`.

## Checks

- In the worktree: the fast checks exit 0; the unit tests exit 0, nix-unit 115/115.

## Verified

- Each fact against its source above. Nothing else: no code changed.

## Way back

Revert the commit.

## Independent critique

- Level: full. No new review: the user chose these fixes after the second review.

No subagent ran: no critic, and no mutation trial, since no code changed.

## Sources

All read on 2026-12-21: the review; `f0790c1`; ADRs 0006, 0013; Linux v6.18.68
`intel_pstate.c`, by `gh api`; `task`, nix-unit 2.35.1.
