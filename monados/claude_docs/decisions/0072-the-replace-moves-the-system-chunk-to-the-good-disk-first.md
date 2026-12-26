<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0072. The replace moves the SYSTEM chunk to the good disk first

- Status: Accepted
- Date: 2026-12-24
- Area: `modules/disks`
- Decided by: Claude, the session that coordinates the works: the user, asked to choose among A,
  B and C, delegated it in person ("you choose the most correct one")

## Context

- It wins on four lines of 0059, the user's, by the same delegation: the order start, empty,
  start; "touches nothing else"; "The refusal of the kernel is the test"; "Deleting files is not
  one".
- With one writable disk and SYSTEM, the map of the chunks, last, the copy runs out of room.
- Analysis: `claude_docs/reports/incidents/2026-12-24-monados-red-on-main-disks-server-replace.md`.

## Drivers

1, the last copy is never at risk; 2, the fewest steps by hand; 3, no result by timing; 4, the
fewest parts.

## Options

In VMs, from 1 GiB unallocated.

| Option | 1 | 2 | 3 | 4 |
| --- | --- | --- | --- | --- |
| Status quo | whole | after two copies | 2 of 14 CI runs red | none |
| A SYSTEM moves first, when last | moves 16 KiB; no abort in 30 | none, or some room | 27 of 27 | a command, a second mount |
| B stop before the copy | whole | files away, a balance: 6 of 6 | from some 10 GiB | a threshold |
| C a temporary third device | read-only in 2 of 6 | none | 28 of 28 | a file, a loop, a recovery |

## Decision

- Chosen: A. `replace` waits for a balance cut halfway and drops the empty chunks. With one
  writable disk and SYSTEM after the data of the dead one, it runs `btrfs balance start --force -s`.
  Then it copies, once. It never moves data or METADATA.
- After the copy it restores RAID1. Refused, it tries once more on a new mount, where the kernel
  counts the room of the new disk. Failed again, it gives the data back and ends in error with
  the risk, the steps and `status`.
- Why it wins: 2 and 3. It loses on 1: SYSTEM keeps one copy when a disk has less unallocated than
  a tenth of the btrfs, 1 GiB at most, so the steps ask for 2; that disk dying first loses all.
- Details: `claude_docs/code/modules/disks/room.md`.

## Rejected

| Option | Loses on | Evidence |
| --- | --- | --- |
| B | 2 | stops replaces that would pass |
| C | 1, 4 | cut before its removal, two good disks refuse a plain mount |
| `commit=1` | 3 | 11 of 14 refused |
| A speed limit | 3 | refused: chunks count, not bytes |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A cut at any step | written before the old one goes; the kernel resumes | 55 images, 36 cuts, 22 of a critic: every file whole |
| METADATA last too | one start | refused, unharmed, 8 of 8 |
| Under 1 GiB | files away, a balance | refused, unharmed; `disks-grown` |

## Confirmation

- `disks-server`: SYSTEM last, the room asserted; then one copy, and the printed steps.

## Critique

- The steps for the second copy ended refused again. Accepted: they name the room, and
  `disks-server` runs them.

## Consequences

- Empty chunks go before each copy.
