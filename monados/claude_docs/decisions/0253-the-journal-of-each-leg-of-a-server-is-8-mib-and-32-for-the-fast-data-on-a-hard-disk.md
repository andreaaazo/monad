<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0253. The journal of each leg of a server is 8 MiB, and 32 for the fast data on a hard disk

- Status: Accepted
- Date: 2027-01-01
- Area: `modules/disks`
- Decided by: the session `manager-monados`, on the delegation of the user

## Context

A *leg* is the part of an array on one disk. dm-integrity writes each block to a journal, then to its place, and keeps
the whole journal in RAM, a spare too. By itself the kernel takes 64 MiB. Analysis:
`claude_docs/reports/performance/2027-01-01-the-server-at-home.md`.

## Drivers

1. Resilient: no block half written, each disk back alone after a power cut.
2. Lightweight: 256 MiB for the whole role, on any machine (spec S18).
3. Fast: no limit of `disks-server` passed or made wider.

## Options

CI, the layers alone. Speeds against 64 MiB.

| Journal | Cuts with a fault, of 40 | Two legs of one slow disk open again, by btrfs | RAM of 2, 4, 8 legs, MiB | Large file on two NVMe | With a hard disk as partner: both legs, its leg alone |
| --- | --- | --- | --- | --- | --- |
| 64 MiB, status quo | 0 | 21-29 s | 130, 260, 520 | – | –, 0% |
| 32 | 0 | not run | 62, 123, 246 | +6% | +5%, −11% |
| 16 | 0 | 6-8 s | 32, 64, 129 | +11% | −14%, not run |
| 8 | 0 | 3-4 s | 17, 34, 68 | +2% | −35%, −43% |
| A bitmap | a torn block passes | not run | 130, 260, 520 | not run | not run |

## Decision

- Chosen: 8 MiB, and 32 for the leg of `md_fast` on a hard disk.
- Why it wins: on 2, eight disks with two NVMe take 228 MiB (computed). On 3, 8 MiB everywhere passes two
  limits with a hard disk as partner: programs written at 0.27 of plain NixOS, under 0.40; a large file at 0.24, under
  0.25 (53183973736).
- Details: `claude_docs/code/modules/disks/server.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| 64, 32, 16 everywhere | 2 | 292 MiB at 16 | – |
| 8 everywhere | 3 | the two limits | no partner were an HDD |
| 64 on that leg | 2 | past 256 from three disks | a real disk needs it |
| Bitmap | 1 | – | – |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A real hard disk loses more | a larger journal there | `disks-partner` |

## Confirmation

- The unit tests of the format; `disks-true-keys` reads the sizes; `disks-server`, its limits.

## Critique

- "8 MiB lies on a limit of `disks-server`": accepted once passed.

## Consequences

- With a hard disk as partner the role takes 259 MiB with seven disks, 267 with eight: past its 256 (computed).
- Against today: 3% fewer synced writes on the system, whose limit goes from 0.60 to 0.55; a large file
  6% slower on one NVMe (2% by the layers: the ranges overlap). With no read queue a small read waits a fifth less.

## Revisit when

- A large file on a real hard disk as partner is under a quarter of what it writes alone: ADR 0278.
