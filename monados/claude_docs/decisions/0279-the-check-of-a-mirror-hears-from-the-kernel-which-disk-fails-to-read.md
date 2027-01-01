<!--
SPDX-FileCopyrightText: 2027 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0279. The check of a mirror hears from the kernel which disk fails to read

- Status: Accepted
- Date: 2027-01-01
- Area: `modules/disks`
- Decided by: the session `manager-monados`, which the user delegated

## Context

- ADR 0262 left one case open: a sector that a disk does not read, met by the monthly check alone. md mends it in silence: `errors` stays 0
  and dm-integrity counts nothing (trial, Linux 6.18.71, `scsi_debug`). `mismatch_cnt` names no disk.
- It is the usual sign of a disk that dies, and the check is the only reader of the slower disk of a mixed mirror.

## Drivers

1. The disk is named, on every kind of disk.
2. No good disk is accused: the owner would replace it.
3. What cannot be known is said, never `whole`.
4. The least new access (principle 16).

## Options

| Option | Every kind of disk | No good one accused | Access |
| --- | --- | --- | --- |
| Status quo | no | yes | none |
| A. `ioerr_cnt` before and after | SATA, SAS, USB | no: it counts each command that fails | none |
| **B. The event `block_rq_error` while the check runs** | yes, but an NVMe one of more paths, which is said | yes: disk, sector, read or write | `instances` of the tracing, for the check |

## Decision

- Chosen: B. The check opens a folder in `/sys/kernel/tracing/instances`, and counts the reads that failed in the partition of each leg.
- `status` names the disk with the count, its set whole, until a full check hears none.
- What the kernel does not say, or dropped, stops no check, and `status` says so.
- Of the confined units of the disks, that of the check alone sees the tracing, and writes in `instances` alone.
- It wins on 1 and 2 over A. It loses on 4: who breaks into that unit, root already, traces the kernel.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| A | 1, 2 | an NVMe or virtio disk has no such file; the trial: one more for each failed command | each disk had it, for reads alone |
| The kernel's log | 2, 3 | text, and drops lines | it had fields and lost none |
| A read of each leg by itself | none | each disk is read twice | the check did not read both |
| SMART | 4 | a program and a service more | nothing else read the disks |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The words of the event change | what does not read is `deaf`, and said | `TestACheckCountsTheReadsThatADiskFails` |
| A killed check loses what it heard | the end of its unit keeps it | `TestAKilledCheckKeepsWhatItHeard` |
| Another partition is blamed | the sector is looked for in the leg | the same test, one sector before and after |

## Confirmation

- `check_test.go`, `testChecksAMirrorWithNoMoreThanItNeeds`, and `fail_to_read` of `disks-scrubbed`, on an NVMe pair and a SATA one.

## Critique

- A check that heard nothing took back a name (important). Accepted.
- Dropped lines and unknown disks passed as whole (important). Accepted: `deaf`.
- A killed check lost what md had mended (important). Accepted: `end-check`.
