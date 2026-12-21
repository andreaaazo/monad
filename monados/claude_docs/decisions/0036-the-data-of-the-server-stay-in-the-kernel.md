<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0036. The data of the server stay in the kernel: mirrors, or parity over a check of each block, weighed by the design

- Status: Accepted
- Date: 2026-12-19
- Area: `modules/disks`
- Decided by: user

## Context

The owner asks for the most space with redundancy, and never to lose data, so a corrupted
block is repaired. ZFS and bcachefs are rejected for `/` of the workstation, being out of
the kernel (`claude_docs/code/modules/disks.md`, "Rejected", the user decided). In the
kernel:

- the parity of btrfs "should not be used in production" (btrfs-progs 7.3,
  `btrfs-man5.rst:468-469`), and its mirrors keep half the space or less
  (`mkfs.btrfs.rst:512-531`);
- md parity over dm-integrity: a corrupted block becomes a read error (Linux 6.18,
  `dm-integrity.rst:18-26`), and md writes the right data back from the other disks
  (mdadm-4.4, `md.4:759-762`).

The analysis: `claude_docs/reports/specs/2026-12-19-the-disks-of-the-server.md`. The user
first leaned to a file system out of the kernel, asked on the false premise that the
kernel had no parity with repair; told of it, chose "Solo nel kernel (Recommended)" on
2026-12-19.

## Drivers

1. Up-to-date, a design characteristic: a module out of the kernel must build for every
   kernel the project ships.
2. Space, a priority of the owner and the design characteristic "Optimized".

Constraint of the owner: never lose data, so a corrupted block is repaired.

## Options

| Option | Up-to-date | Space |
| --- | --- | --- |
| Status quo, no server | n/a | none |
| In the kernel: mirrors or parity over a check | in the kernel | half, or (N−1)/N to (N−2)/N |
| Out of the kernel too | a module to follow each kernel | the same range |
| Mirrors only | in the kernel | half |

## Decision

- Chosen: in the kernel. The design weighs mirrors against parity over a check of each
  block, by benchmark; a file system out of the kernel stays rejected for the server too.
- Why it wins: on driver 1, and it keeps the space of parity open. It may lose speed:
  the check costs writes, which the design measures.
- Details: the spec of the disks of the server, until the layout has its doc.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Out of the kernel too | driver 1 | the rejection in `disks.md` | no option in the kernel kept the data |
| Mirrors only | driver 2 | the profiles of `mkfs.btrfs.rst` | the check costs more speed than the owner accepts |
| The parity of btrfs | the constraint | `btrfs-man5.rst:468-469` | upstream calls it fit for production |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The check slows writes | the design measures it | `task bench:disks`, server scenarios |
| A power cut during a parity write | the design closes it | a VM test that cuts the power under writes |

## Confirmation

- None yet: the layout of the server does not exist.

## Critique

- `claude_docs/reports/specs/2026-12-19-the-disks-of-the-server.md`, "Independent
  critique": the strongest objection, that the first question rested on a false premise,
  was accepted, and the user chose again.

## Consequences

- The design weighs two options in the kernel, each with its benchmark.

## Revisit when

- A file system with parity and repair enters the kernel, or no option in it keeps the
  data in its VM test.
