<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0260. A replace that waits asks the kernel alone, and reads the disks less and less

- Status: Accepted
- Date: 2027-01-01
- Area: `modules/disks`
- Decided by: the manager session, on the user's delegation

## Context

- It wins on a line of ADR 0205: a refusal waits in the unit, "which tries again each minute". Each try read 32 MiB of each leg
  of the new disk: 45 GiB a day, for days while another disk is missing.

## Drivers

1. Lightweight: a hard disk rests while nothing can change.
2. Resilient: the data come back soon after their cause is gone.
3. Essential (principle 10).

## Options

| Option | 1 | 2 | 3 |
| --- | --- | --- | --- |
| Status quo: all of it each minute | no: 1440 tries a day | a minute | nothing |
| **The kernel each minute, then the disks, less and less** | no read, no program (reproduced, a day) | a minute; an hour at most for what only a disk can say | 60 lines |
| Less and less, all of it | 29 tries a day | up to an hour for a disk put back | 5 lines |
| Woken by udev, a slow clock behind it | the same as the chosen | at once for a disk; the end of a copy of md makes no uevent | a rule, a socket |

## Decision

- Each minute the unit looks at `/sys`, at its own files and at what is declared. While they refuse, as with a disk missing, an
  array at work or data that only a person may start, it does nothing else.
- Once they let it, it tries. One that read the disks and was refused waits a minute, then twice as long each time, an hour at
  most; a refusal of the kernel brings back the minute.
- While the new disk is not open nothing of this refuses: only a try opens it.
- It wins on 1 and 2, and loses on 3.
- Door: two-way.
- Details: `claude_docs/code/modules/disks/resume.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | 1 | 22 reads and 22 programs in ten minutes, in Go | nothing waited for days |
| Less and less, all of it | 2 | the data stay closed while it waits | they were in use |
| Woken by udev | 2, 3 | the end of a resync wakes only who polls `/proc/mdstat` (`md.c`) | every cause were a disk |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The kernel refuses what a full look would let on | nothing is refused before the new disk is open | `resume_test.go`, each place of a cut |
| It hides the words that say what to do | a copy of `look --write` with its array stopped goes to the full look | `resume_test.go` |

## Confirmation

- `TestAReplaceThatWaitsLeavesTheDisksAtRest`: a day with a disk missing, and one with a leg that does not read.
- `TestAStartGoesOnOnceTheMissingDiskIsDeclaredNoMore`: a deployment ends the wait.

## Critique

- The strongest objection: the pause held back data for an hour after their cause had gone, and the new disk was never opened
  while another was missing. Both are cured.
