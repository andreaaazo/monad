<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0270. The roll names the disk that enters, so an erased one comes back

- Status: Accepted
- Date: 2027-01-01
- Area: `modules/disks`
- Decided by: the manager session, on the user's delegation

## Context

- mdadm erases the superblock of a disk just before it writes the one with which the disk enters (`write_init_super1`,
  `super1.c`, 4.6). A power cut between the two leaves a disk with none: no rule knows it, it stays out, and the journal gives
  no command. ADR 0263 left this moment open.
- It lasts 1.1 ms on average, seen in 97 of 100 adds in a virtual machine: 7 in 100 of the length of an add. Of cuts spread
  over the minute after a start that brings a disk back, one in some 50000 falls there, far less than one in a thousand.
- Incident: `claude_docs/reports/incidents/2027-01-01-a-disk-cut-as-it-enters-stays-out.md`.

## Drivers

1. No last good copy erased (Resilient), a constraint of the user.
2. The data back alone, nothing typed (Resilient).
3. Essential (principle 10).

## Options

| Option | 1 | 2 | 3 |
| --- | --- | --- | --- |
| Status quo | yes | no, and no command | nothing |
| **A line in the roll, before each add** | yes: judged before the add, then the read | yes | a line in a file that each add writes already |
| Any declared disk with no superblock enters, after the read | no: nothing shows that it has no write of its own | yes | fewer lines |
| A file for the add | yes | yes | a file, and its removal |
| The journal gives the command | yes | no | a sentence |

## Decision

- Chosen: the roll, which `enrolls` writes before each add, ends with `enters <leg>`, and keeps that line of each other leg
  still out; a leg that is in has none.
- A leg with the first 512 bytes of its superblock all zero, as mdadm leaves them, and named by that line, waits for
  `monad-disks-read`, as by ADR 0263, then enters; at once beside two whole disks. With no line, or another name, it stays out.
- `look` opens such a disk too, at the place of the data that mdadm gives each leg of an array (VM).
- It wins on 2, and loses on 3 to the status quo.
- Details: `claude_docs/code/modules/disks/roll.md`.

## Rejected

The status quo and the sentence lose on 2; any disk with no superblock, on 1; a file, on 3.

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A line left by an add that failed names a disk erased later by hand | it was proven to have no write of its own, and the read goes first | `roll_test.go` |
| An older version reads the line | it drops what it does not know (`parsed`) | read |

## Confirmation

- `roll_test.go`: the line, the wait, the read, two disks that were entering; `halves_test.go`; `look_test.go`.
- `disks-spares`: one erased by hand, the line typed, beside two whole disks: how mdadm and md take it back.

## Critique

- "The add of any other disk wipes the one line, and the first stays out for ever" (important, two critics, true: unit): the
  roll keeps the line of each.

## Revisit when

- mdadm writes the new superblock over the old one.
