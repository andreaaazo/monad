<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0287. An NVMe and a spare have a journal of 8 MiB on every server

- Status: Accepted
- Supersedes: 0253
- Date: 2027-01-02
- Area: `modules/disks`
- Decided by: the session `manager-monados`, on the delegation of the user

## Context

dm-integrity keeps in RAM the journal of each leg, the part of an array on one disk: 64 MiB by the kernel. ADR 0253 gave 8
with two fast disks alone, of any kind. It says that no table measures the system beside a partner: **false**, "One NVMe and
its partner, an HDD" writes the programs on it. Its trial of 32 MiB left that leg at 8. A lone disk changes its size only by
installing again.

## Drivers

1. Resilient: no block half written (0 of 40 cuts at 8).
2. Fast: 0.90 of 64 or more, set before the trial; what no run measured stays.
3. Lightweight: 256 MiB for the role (S18).

## Options

Over 64 on each leg, median and lowest run; MiB past plain NixOS, computed.

| NVMe and its partner, a hard disk | 2: programs, large file (53210090940, four runs) | 3: two disks; eight |
| --- | --- | --- |
| 64 and 64, status quo | 1 | 379; 806 |
| 8 and 8 | 0.51 (0.47), 0.72 (0.60) | 153; 241 |
| 8 and 32 | 0.82 (0.77), 0.88 (0.76) | 198; 286 |
| **8 and 64** | 0.99 (0.96), 1.01 (0.99) | 266; 354 |

- Two fast hard disks at 8: 0.60 (0.58), 0.63 (0.55; 53219529146, four runs).
- A lone NVMe at **8**: large file 0.98 (0.95), synced 0.97 (0.65; 53141334433, twelve runs); 249 MiB become 136.

## Decision

- Chosen: 8 MiB on every NVMe and every spare. A hard disk or an SSD in use keeps the kernel's.
- Why: on 2, only the hard disk's size counts. It loses on 3.
- With an NVMe in use, the encryption above a mirror has no read queue.
- Details: `claude_docs/code/modules/disks/format.md`.

## Rejected

- Status quo: on 3. 8 and 8, 8 and 32: on 2.

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A leg of 64 does not enter an array born at 8 | 64 MiB of room (ADR 0278) | `disks-joined`, by size; `disks-partner`, on an array that runs |
| A spare on a hard disk takes a fast disk's place | the new disk takes it back | until then, "8 and 8" |

## Confirmation

- The unit test of each kind in each place; `disks-true-keys` and `disks-halves` read the kernel; `disks-server`.

## Critique

- "Hard disks alone take 676 MiB": accepted, said below.

## Consequences

- **S18 stays broken with a partner**, by 10 MiB with two disks, 98 with eight; and by eight fast hard disks or SSDs, 676.
- A lone NVMe reads a large file at 0.92 of before, and a small read waits 0.83 (53183973736, twelve pairs). On an EPYC 9V45,
  with no limits yet, one run read it at 0.794 of plain NixOS, past the common 0.80 (53218480254).
- A disk that becomes the partner gets its size, as it joins only blank.

## Revisit when

- After the release (53219529146): a SATA SSD at 8 writes as at 64 (1.14, 1.00). 56 on the partner fits S18 with two
  disks and holds programs (1.02, one run 0.86); unproved for a large file, as 32 held it too.
