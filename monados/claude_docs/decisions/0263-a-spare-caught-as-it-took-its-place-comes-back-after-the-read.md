<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0263. A spare caught as it took its place comes back after the read

- Status: Accepted
- Date: 2027-01-01
- Area: `modules/disks`
- Decided by: the manager session, on the user's delegation

## Context

- ADR 0226 keeps one sign of ADR 0129: a spare whose bitmap is not all marked stays out, as part of a copy may hold the
  last good block. A person types a command, the fast data closed meanwhile. This ADR wins on that line.
- An add writes in steps: mdadm a superblock, then its bitmap (`super1.c`, 4.6); md its own bitmap, then the superblock with
  the place (`md_update_sb`, Linux 6.18.71). A power cut between two leaves such a spare, with nothing of its own.
- 0226 says when this would win: "a read went before a spare". ADR 0139 has that read.
- Incident: `claude_docs/reports/incidents/2027-01-01-a-disk-cut-as-it-enters-stays-out.md`.

## Drivers

1. No last good copy erased (Resilient), a constraint of the user.
2. The data back alone, nothing typed (Resilient).
3. Essential (principle 10).

## Options

| Option | 1 | 2 | 3 |
| --- | --- | --- | --- |
| Status quo | yes | no (VM) | nothing |
| **The read, then the add** | yes: a lost block keeps it out (unit) | yes (VM) | 32 lines more, no new unit |
| At once, when the bitmap is one update ahead | no: md copies beside that write (`md_start_sync`) | yes | a field of each leg |
| The bitmap put aside | no (ADR 0226) | yes | a line less |
| The chosen one, its record kept until the place | no: after a cut past the place it vouches 7 days for writes that no read saw | yes, with no second read | a line |

## Decision

- Chosen: beside a whole disk in use with the number 0 or 1, which the spare lists, a bitmap not all marked, or none yet,
  asks for `monad-disks-read` first, as for an old disk; beside two whole disks the spare enters at once.
- So does a block that the disk in use could not write, for a spare that would enter but for it.
- Any other spare stays out, with no read.
- It wins on 2, at no cost on 1, and loses on 3.
- Details: `claude_docs/code/modules/disks/roll.md`.

## Rejected

The status quo loses on 2, the others on 1. One update ahead would win if md wrote the superblock before it copies; the
record kept, if it named each write since.

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The spare has a write of its own | the number 0 or 1 | 50000 random stories: none of the 28650 that entered; 9 lose a write, 10 before, by ADR 0129 |
| A second read, of hours | none: it ends alone | accepted in ADR 0231, for 0139 |

## Confirmation

- `roll_test.go`, `cut_test.go`; `disks-spares`, beside two disks; `disks-closed`, on true data.

## Critique

- "Beside a disk in use with a block not written it never gets the read" (blocking, true: unit): the second line of the
  decision.

## Consequences

- Still open: mdadm first erases the old superblock (`super1.c`). A cut there leaves a disk that nothing names, out with no
  command: ADR 0270, next.
- Beside later numbers alone the command of the journal stays, but for a cut `replace` (ADR 0205).
