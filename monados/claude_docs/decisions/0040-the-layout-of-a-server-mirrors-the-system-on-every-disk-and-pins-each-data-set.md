<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0040. The layout of a server mirrors the system on every disk and pins each data set in the host; a lone fast disk mirrors its data with LVM raid1 and integrity

- Status: Superseded by 0041
- Supersedes: 0038
- Date: 2026-12-20
- Area: `modules/disks`
- Decided by: user

## Context

The review `claude_docs/reports/reviews/2026-12-20-design-the-disks-of-the-server.md`
found that the shape of ADR 0038, tiers derived from the kinds, leaves a lone fast disk
unmirrored and moves every tier when a faster disk joins (finding 1), against R2 and R5.
The analysis: `claude_docs/reports/designs/2026-12-20-the-disks-of-the-server.md`.
The user chose the new shape, "Sì, questa forma (Recommended)", and for a lone fast disk
first "Specchio md con HDD write-mostly (Recommended)", then, told that btrfs DUP takes
half of it, "LVM raid1 con integrità (Recommended)", on 2026-12-20.

## Drivers

1. Resilient: any disk may die, R2; a disk added moves no other, R5.
2. Fast: the fast data read from the fast disk, R6.
3. Optimized: the space of the fast disk.

Constraint of the owner: never lose data, so a bad block is repaired.

## Options

| Option | Resilient | Fast | Optimized |
| --- | --- | --- | --- |
| Status quo: ADR 0038 | a lone fast disk unmirrored | yes | yes |
| One pool of every disk | yes | reads by `pid` | yes |
| System on every disk, sets pinned; a lone fast disk with md and DUP | yes | yes | half the fast disk |
| The same; a lone fast disk with LVM raid1 and integrity | yes | yes | about 1% for integrity (Plan, `lvmraid.7`) |

## Decision

- Chosen: each disk an ESP, a system member and a data member; the system md RAID1 on every
  disk, slower kinds write-mostly; each disk's set written in the host at format; a fast
  set of one disk is an LVM raid1 with integrity and a write-mostly partner.
- Why it wins: on all three drivers; it loses on Minimal, with three stacks.
- Details: the design above, choices 2 and 3.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| ADR 0038 | driver 1 | the review, finding 1 | every kind had two disks |
| One pool | driver 2 | `sysfs.c:1320-1324` | btrfs could prefer a device without its experimental build |
| md with DUP for a lone fast disk | driver 3 | half the disk to the second copy | LVM's integrity failed its VM test |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| lvm2 2.03.41 is built without integrity, or `100%FREE` leaves it no room | md with DUP instead, back to the owner | the VM test of increment D |

## Confirmation

- The VM tests of increments C and D: a disk pulled under writes loses nothing, a leg
  corrupted is read right, and a disk added moves no set.

## Critique

- `claude_docs/reports/reviews/2026-12-20-design-the-disks-of-the-server-2.md`: findings
  1 and 2, blocking, accepted: md `repair` can overwrite the good leg of the system, and
  LVM turns integrity off to replace a leg; `/progetta` changes the shape.

## Consequences

- The installer asks each disk's set and the partner, once the server role exists.

## Revisit when

- btrfs reads from a preferred device without its experimental build.
