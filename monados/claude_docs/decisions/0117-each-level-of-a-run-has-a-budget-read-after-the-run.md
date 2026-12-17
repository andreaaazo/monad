<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0117. Each level of a run has a budget in dollars and minutes, read after the run and never enforced, and Claude Sonnet 5.5 is tried on `/consegna` after five measured runs

- Status: Accepted
- Date: 2026-12-17
- Area: `claude_docs`
- Decided by: user

## Context

- ADR 0116 measures the cost of each run; a measure with no target asks for no act. The
  design, its options and its critique:
  `claude_docs/reports/designs/2026-12-17-cost-and-speed-of-the-skills-2.md`, choices C1
  and C3, and its "To decide" 3, which the user answered yes, as recommended, on
  2026-12-17: the budgets $3 and 15 min, $10 and 30 min, $20 and 60 min, as starts, and a
  trial of Claude Sonnet 5.5 on `/consegna` after five measured runs. This ADR comes with
  increment 1.

## Drivers

1. Fail loud, from principle 11: a level that costs more than its budget is seen, not
   found by chance.
2. Measured, from principle 18: each budget is a start, set again from the runs.
3. Precision first, from the user's request: no budget stops a run that a machine needs.

The user's choice is a constraint: the three numbers, and a budget that never blocks.

## Options

| Option | Fails loud | Measured | Precision |
| --- | --- | --- | --- |
| Status quo: no target | no | no | kept |
| Budgets per level, read after the run: the reply says when a run is over, and `--due` signals a level whose last five runs have a median over its budget | yes, in the reply and in `--due` | yes: starts, set again after ten runs of a level | kept: nothing is cut short |
| `--max-budget-usd` and `--max-turns` at dispatch | yes, by stopping | yes | lost: a run stops half done; and both work "in print mode only" (`cli-reference.md`), while a lane runs `--bg` |
| One budget for every run | yes | yes | kept, but light and full differ by about seven times |

## Decision

- Chosen: light $3 and 15 min, normal $10 and 30 min, full $20 and 60 min, all kinds at
  the list price; the reply of a run names it when over; `claude_docs/checks --due`
  prints a line for `/staff-pianifica claude_docs` when the median of the last five
  costed runs of a level is over its budget, in dollars or minutes. A trial of Claude
  Sonnet 5.5 on `/consegna`, whose gates are scripts, once five of its runs are measured.
- Why it wins: it sees an overrun at each run and a trend at five, and stops nothing. It
  loses on enforcement, which the flags give only in print mode.
- Details: `claude_docs/skills/learning.md`, "The cost".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | fails loud | the baseline was seen only by the coordinator, by hand | never |
| The flags at dispatch | precision | print mode only (`cli-reference.md`); a half run leaves a lane to redo | a lane ran in print mode and a stop could resume |
| One budget | measured | a light run would never trip it, a full one always | the levels cost the same |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The numbers are wrong for the work | starts, set again after ten runs of each level | an open point of `claude_docs/skills/learning.md` |
| One costly run sounds the alarm | the median of five, not the mean | the first case of the budgets table: one run over, the median at the budget, no line |
| The median compares the wrong runs | the last five by date, and only those of the level | the cases of the budgets table, four runs and the first five over with the last five under, and the case of `--due` on planted runs of two levels out of the order of their dates |
| The trial of Claude Sonnet 5.5 is never started | `/consegna` writes its lines into the bodies of the pull requests, which `/staff-pianifica claude_docs` counts with `gh` | none in the checks: a hope until its first plan |
| A budget pushes a run to skip a gate | read after the run, never enforced; precision is the first driver of the design | an escape traced to a run under budget, counted by `--metrics` |

## Confirmation

- `claude_docs/checks` fails when the budget gives another line on six planted lists of
  runs: at the budget, a cent over, minutes over and out of order, minutes at the budget,
  four runs, and the first five over with the last five under; and when `--due` gives
  another line on planted reports of two levels out of the order of their dates.

## Critique

- The critic of `claude_docs/reports/reviews/2026-12-17-implementation-cost-and-speed-of-the-skills.md`,
  "Independent critique", found that nothing counts the runs of `/consegna` for the trial
  (finding 6), accepted: `/staff-pianifica claude_docs` counts them in the bodies of the
  pull requests; and that the boundaries of the median and `--due` had no case (finding
  5), accepted: the cases above.

## Consequences

- A run over budget is said in its reply; a level over budget for five runs reaches the
  user through the coordinator, which shows each line of `--due`.

## Revisit when

- Ten runs of a level are measured, or the trial of Claude Sonnet 5.5 on `/consegna`
  ends.
