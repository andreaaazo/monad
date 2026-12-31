<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0204. An old disk is proven by its last whole moment and by a record of who was in the array

- Status: Accepted
- Date: 2026-12-31
- Area: `modules/disks`
- Decided by: the manager session, on the user's delegation

## Context

- Once each disk of a mirror was put in later, or came back once, none comes back alone (ADR 0132).
- ADR 0132 found that two histories read the same. It never compared the two counters **of the old disk**, whose distance
  tells them apart. This ADR wins on that line, and on "Once one disk of a mirror has come back, the other no longer does".
- Design: `claude_docs/reports/designs/2026-12-31-an-old-disk-and-a-cut-replace.md`, choice 1.

## Drivers

1. No confirmed write lost, a constraint of the user.
2. Essential (principle 10), and native (principle 8).
3. A disk comes back alone.

## Options

Last: disks out for nothing in 40000 stories, 2 disks, then 3.

| Option | Lost by an old disk | 2 | 3 |
| --- | --- | --- | --- |
| Status quo | none | nothing | 5638, 37406 |
| The counters | 18 of 500000 | 60 lines | not counted |
| The same, every other disk back | 1 of 2000000 | 70 lines | 2887, 37106 |
| **The counters and a record** | none of 2000000 | 130 lines, a file of the system | 2887, 33895 |
| A list of ours on each leg: number, identity | none of 280000 | a format, 1100 lines | 2547, 27827 |

## Decision

A disk that had a place comes back when:

1. the record names it: `/var/lib/monad-disks` keeps, for each array, the `Device UUID` of each leg, written by a start
   that finds the array whole, or with a leg that it lacks, and around each add. Missing, or with a leg that does not
   read, it names nobody;
2. it lists a disk in use as active, by its number;
3. `Events` is at most 1 past its `Events Cleared`, and the `Events Cleared` of that disk lies between the two.

- Why it wins: driver 1, with no format on the disks, so no one-way door. It loses to the list on driver 3: it brings back
  89% of what that would with two disks, 37% with three.
- Details: `claude_docs/code/modules/disks/roll.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| The counters without the record | 1 | two halves, each whole again by other disks, at one count | two counts could not meet |
| The list | 2 | our data in the gap that md leaves | servers of three disks waited too often |
| The number kept, by `new_dev` in sysfs | 3 | md gives the number of a replaced disk again | none was |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A kernel counts otherwise | the false history on real md | `disks-spares` |
| An add by hand, or by an older version | the record starts again when the array was whole since a reduced start | 0 of 2800000 stories, 5 of 7000000 without |
| The record of `md_fast` is in the system, maybe of another half | the counters | `roll_test.go` |

## Confirmation

- `stories_test.go`, red without each fact; `halves_test.go`; `disks-spares`.

## Critique

- "Two updates can merge": accepted, the limit is 1.
- "An add that fails takes the proof away": accepted, the record keeps the name until the add is done.
