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
  and dm-integrity counts nothing (trial, Linux 6.18.71, two disks of `scsi_debug`). `mismatch_cnt` rises, and names no disk.
- It is the usual sign of a disk that dies. The check is the only reader of the slower disk of a mixed mirror, and of blocks that no program
  reads in any.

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
| **B. The event `block_rq_error` while the check runs** | yes | yes: disk, sector, read or write | the tracing folder, for the check |

## Decision

- Chosen: B. The check opens a folder of its own in `/sys/kernel/tracing/instances`, hears that one event, counts the reads that failed in the
  partition of each leg, and closes it.
- `status` names the disk with the count, its set whole, until a full check hears none.
- A kernel that does not give the event stops no check, and `status` says so.
- The unit of the check alone sees the folder, and only while it runs: the other units of the disks have it hidden.
- It wins on 1 and 2 over A. It loses on 4: who breaks into that unit, root already, could trace the kernel.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| A | 1, 2 | an NVMe or virtio disk has no such file; the trial: one more for each failed command | each disk had it, for reads alone |
| The kernel's log | 2, 3 | text, and it drops lines under a flood | it had fields and lost none |
| A read of each leg by itself | none | each disk read twice | the check did not read both already |
| SMART | 4 | a program and a service more | nothing else read the disks |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The words of the event change with a kernel | what does not read as now is `deaf`, and said | `TestACheckCountsTheReadsThatADiskFails` |
| A killed check goes on listening | the unit closes the folder, and the next check too | `TestACheckEndsWhatAKilledOneLeft` |
| The other partition of the same disk is blamed | the sector is looked for in the leg | the same test, one sector before and after |

## Confirmation

- `check_test.go`, `testChecksAMirrorWithNoMoreThanItNeeds`, and `fail_to_read` of `disks-scrubbed`, on an NVMe pair and a SATA one.
