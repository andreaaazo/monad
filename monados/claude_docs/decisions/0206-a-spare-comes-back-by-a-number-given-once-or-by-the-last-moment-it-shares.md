<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0206. A spare comes back by a number given once, or by the last moment it shares with a disk in use

- Status: Accepted
- Date: 2026-12-31
- Area: `modules/disks`
- Decided by: the manager session, on the user's delegation

## Context

- ADR 0129 leaves out each spare that lists an empty place, as a copy on it may have been cut: so the new disk of a
  `replace` cut before its place waits for a command by hand. This ADR wins on it for a spare that one of two facts proves.
- Design: `claude_docs/reports/designs/2026-12-31-an-old-disk-and-a-cut-replace.md`, choice 2.

## Drivers

1. No confirmed write lost, a constraint of the user.
2. Nothing typed by hand.
3. Essential (principle 10).

## Options

Random stories, full of cut copies; the second column, spares left out for nothing in 120000.

| Option | 1 | 2 | 3 |
| --- | --- | --- | --- |
| Status quo | as ADR 0129 | 90694 | nothing |
| **The two facts** | none lost by them in 280000 | 25961 | 25 lines |
| No LUKS header where its data start: never copied | 16 more of 200000: new writes land before the copy begins | fewer | a read |
| `erase` typed in `replace` | as the person | a command | 100 lines |

## Decision

A spare comes back, with no look at the signs of ADR 0129, when a disk in use:

- has the number 0 or 1, never given again, and the spare lists it (the argument of ADR 0123); or
- was last written, before this start, at the same time and count as the spare: one update of md wrote both, so they were
  in one array to the end. Not when the notes of the start say that a clock was lost.

- Why it wins: drivers 2 and 3, with driver 1 as it is.
- Details: `claude_docs/code/modules/disks/return.md`.

## Rejected

- Status quo, on 2. The LUKS header, on 1. `erase`, chosen on 2026-12-26 and never built, on 2.

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The same count and second in two halves | only a clock that restarts brings it: then it does not count | `return_test.go` |

## Confirmation

- `cut_test.go`, `return_test.go`; `disks-spares`, a cut before the place, beside numbers 0 and 2.

## Critique

- "The stories give each update its own time": accepted, the clock is a condition.

## Consequences

- A spare that misses the first start after the cut, beside numbers above 1, keeps the command of the journal.
