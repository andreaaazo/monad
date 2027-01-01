<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0287. Each leg of a server has a journal of 8 MiB, but on a hard disk in use

- Status: Accepted
- Supersedes: 0253
- Date: 2027-01-02
- Area: `modules/disks`
- Decided by: the session `manager-monados`, on the delegation of the user

## Context

dm-integrity keeps in RAM the journal of each leg, the part of an array on one disk: 64 MiB by the kernel. ADR 0253 gave 8
only with two fast disks, since a hard disk as partner wrote programs a third slower, for no known cause. It says that no
table measures the system of such a server: **false**, "One NVMe and its partner, an HDD" writes the programs there. Its
trial of 32 MiB had left that leg at 8, and so failed.

A lone disk has one leg: its size changes only by installing again.

## Drivers

1. Resilient: no block half written (0 of 40 cuts, at 8 and at 64).
2. Fast: no limit of `disks-server` passed; at least 0.90 of today, set before the trial.
3. Lightweight: 256 MiB for the whole role (spec S18).

## Options

Written with a hard disk as partner, over 64 and 64 (`layers-programs`, 53210090940, four runs, two processors, medians):

| NVMe and hard disk, MiB | 2: programs, large file, synced | 3, computed: lone; partner, two disks; eight |
| --- | --- | --- |
| 64 and 64, status quo | 1 | 249; 379; 806 |
| 8 and 8 | 0.51, 0.72, 0.79 | 136; 153; 241 |
| 8 and 32 | 0.82, 0.88, 0.97 | 136; 198; 286 |
| **8 and 64** | 0.99, 1.01, 0.99 | 136; 266; 354 |

## Decision

- Chosen: 8 MiB on every leg, but the kernel's own on a hard disk in use: `type` `hdd`, in the fast set or named as
  `partner` by the host.
- Why it wins: on 2, the hard disk's size counts for all, the NVMe's for nothing. It loses on 3 to 8 and 32, by 68 MiB,
  accepted for 2.
- Above every mirror the encryption reads with no queue of its own, but on an `ssd`.
- Details: `claude_docs/code/modules/disks/format.md`.

## Rejected

| Option | Loses on | Would win if |
| --- | --- | --- |
| Status quo | 3 | – |
| 8 and 8, 8 and 32 | 2 | S18 weighed more than a fifth of the speed |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A leg of 64 does not enter an array born at 8 | 64 MiB of room (ADR 0278) | `disks-joined`, born with one disk, measures it; in `disks-partner` a leg takes 64, then an NVMe of 8 joins it |
| A leg of 8 enters an array born at 64 | it is larger | none |
| A spare on a hard disk, of 8, takes the place of a fast one | it gives it back once the dead disk is replaced | until then, the row "8 and 8" |

## Confirmation

- The unit tests of the format; `disks-true-keys` and `disks-halves` read each leg in the kernel; `disks-server`, where the
  hard disk has 20 MiB by its size: 64 is measured by the trial alone.

## Critique

- PENDING

## Consequences

- **S18 stays broken with a partner**, by 10 MiB with two disks, 98 with eight.
- A hard disk that becomes the partner gets its own size, as a disk joins only blank. A partner that becomes a spare keeps
  64 until it is formatted again.
- Two fast hard disks go back from 8, never measured on them, to 64.

## Revisit when

- A real hard disk as partner writes programs as fast with less.
