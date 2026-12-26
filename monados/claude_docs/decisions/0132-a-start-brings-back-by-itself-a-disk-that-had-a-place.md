<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0132. A start brings back by itself a disk that had a place, and never says how to erase a half

- Status: Accepted
- Date: 2026-12-26
- Area: `modules/disks`
- Decided by: the session `manager-sessioni-claude`, which the user delegated

## Context

The design `claude_docs/reports/designs/2026-12-25-the-halves-of-the-disks-of-a-server.md` wants an old disk back
alone. So far only spares came back: this ADR wins on the numbers of ADR 0129.

## Drivers

1. No confirmed write lost.
2. A disk comes back alone.
3. Fail loud (principle 11).

## Options

How many of 500000 random stories (`cut_test.go`, 3 to 5 disks, no bad blocks) lose a write:

| Option | A return erases its only copy | No disk has it at the end |
| --- | --- | --- |
| Status quo: only spares come back | 31 | 125024 |
| **A. The rule of ADR 0123 for every disk; the signs of ADR 0129 for spares only** | 48, each by a spare | 105882 |

## Decision

- Chosen: A. The superblock of a disk that had a place tells a cut copy (`RECOVERY_OFFSET`). More disks back
  leave more spares with a cut copy later: the 17.
- **Once one disk of a mirror has come back, the other no longer does**: a person replaces it.
- A half stays out, unwritten, with no command that erases it. The unit fails only when a read or mdadm does.
- Details: `claude_docs/code/modules/disks/return.md`.

## For the user to sign, before the first server

- **A block that no longer reads on the disk in use, and that nobody found, is erased on the old disk too** (VM).
  The monthly check makes it rare; `status` names the disks. **No server goes into use before the next
  increment**, which reads all of that disk first: the user signs what is left.
- The 48: 10 stories in 100000, 15 with the bitmap always blind.

## Why a disk that came back proves nothing

Its number is above 1, and a superblock says which numbers were in use, not which disks. Two histories of A and
B, B back as 2 (VM):

1. A goes out, B runs. A holds nothing new.
2. B goes out. A writes; a new disk, 2 again, dies as it is copied. Then B runs. A holds the only copy.

Both read the same: number, place, `Events Cleared`, a lower counter on A. Trusting all four loses a write in 209
to 523 of 50000 stories with 3 or 4 disks, none with 2: these replace no living disk.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | 1, 2 | the counts | a return cost more than a missing copy |
| Trust a number above 1 | 1 | the two histories | md wrote who had it |
| Mark all the bitmap, then `--re-add`: the number stays | 3 | 350000 stories lose none; a mark missing makes a false copy | second returns were common |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The mount gives up before the unit ends | it waits 180 s | `testMountsTheDataOfAServerWithoutWaiting` |

## Confirmation

- `return_test.go`, `cut_test.go`, `disks-halves`, `disks-spares`.

## Critique

- "It erases the last good copy of a block": true; the gate above.

## Consequences

- While the unit is failed, an update wants `--continue-on-activation-failure`.
