<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0226. A spare comes back beside a number that md gives once

- Status: Accepted
- Date: 2026-12-31
- Area: `modules/disks`
- Decided by: the manager session, on the user's delegation

## Context

- ADR 0129 leaves out each spare that lists an empty place, as a copy on it may have been cut: so a disk whose add is cut
  before its place waits for a command by hand. This ADR wins on it for a spare that a number proves.
- Design: `claude_docs/reports/designs/2026-12-31-an-old-disk-and-a-cut-replace.md`.

## Drivers

1. No confirmed write lost, a constraint of the user.
2. Nothing typed by hand.
3. Essential (principle 10).

## Options

Random stories, full of cut copies; the second column, spares left out for nothing in 120000. "Design" counts in its
stories, which held less: 90694 for the status quo.

| Option | 1 | 2 | 3 |
| --- | --- | --- | --- |
| Status quo | as ADR 0129 | 97714 | nothing |
| **The number, against the free place alone** | none lost by it in 2800000 | 36371 | 10 lines |
| The number, against the bitmap too | a copy cut, with the last good block | 29940 (design) | 8 lines |
| The same, or one update that wrote both | 1 write in 1050000 | 25961 (design) | 60 lines, and the notes of `modules/boot` |
| No LUKS header where its data start | 16 more of 200000: new writes land before the copy | fewer | a read |

## Decision

The free place that a spare lists, a sign of ADR 0129, does not hold it out when a whole disk in use has the number 0 or
1, never given again, and the spare lists it (the argument of ADR 0123). The sign of its bitmap holds, as before.

- Why it wins: driver 1 as it is, and almost two thirds of driver 2.
- Details: `claude_docs/code/modules/disks/roll.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | 2 | a new disk cut 0.2 s after a start stayed out (CI, inferred) | the number proved nothing |
| One update that wrote both, by its second and count | 1 | two halves whose last starts had lost the clock, both written at second 3, count 45: the next start, its clock right, erased two writes | md wrote an identity of each update |
| The bitmap put aside too | 1 | part of a copy may hold a block that no longer reads elsewhere | a read went before a spare |
| The LUKS header | 1 | the table | new writes waited for the copy |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| md gives 0 or 1 again | only to an array born with one disk, whose `raid_disks` then differs | `halves_test.go` |

## Confirmation

- `halves_test.go`, `cut_test.go`, `roll_test.go`; `disks-spares`, a cut before the place, beside numbers 0 and 2.

## Critique

- "A spare with part of a copy is written over with no read first": accepted, the bitmap counts.
- "The stories give each update its own time": accepted; with clocks that restart they lost a write.

## Consequences

- Beside later numbers alone a spare cut before its place keeps the command of the journal, but for a cut `replace`
  (ADR 0205).
