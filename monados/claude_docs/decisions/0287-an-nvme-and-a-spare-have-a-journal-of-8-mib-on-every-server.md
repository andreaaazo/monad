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
only with two fast disks, since a hard disk as partner wrote programs a third slower. It says that no table measures the
system there: **false**, "One NVMe and its partner, an HDD" writes the programs on it. Its trial of 32 MiB had left that leg
at 8. A lone disk has one leg: its size changes only by installing again.

## Drivers

1. Resilient: no block half written (0 of 40 cuts at 8).
2. Fast: 0.90 of today or more, set before the trial; what no run measured stays.
3. Lightweight: 256 MiB for the role (S18).

## Options

Over 64 on each leg, median and lowest run; MiB past plain NixOS, computed.

| NVMe and its partner, a hard disk | 2: programs, large file (53210090940, four runs) | 3: two disks; eight |
| --- | --- | --- |
| 64 and 64, status quo | 1 | 379; 806 |
| 8 and 8 | 0.51 (0.47), 0.72 (0.60) | 153; 241 |
| 8 and 32 | 0.82 (0.77), 0.88 (0.76) | 198; 286 |
| **8 and 64** | 0.99 (0.96), 1.01 (0.99) | 266; 354 |

A lone NVMe: **8** writes a large file at 0.98 (0.95) and synced at 0.97 (0.65; 53141334433, twelve runs); 249 MiB become 136.

## Decision

- Chosen: 8 MiB on every NVMe, every spare, and with two fast disks. A hard disk or an SSD that is the partner, or fast
  alone, keeps the kernel's.
- Why it wins: on 2, only the hard disk's size counts. It loses on 3 to 8 and 32, by 68 MiB.
- With an NVMe in use, the encryption above a mirror has no read queue.
- Details: `claude_docs/code/modules/disks/format.md`.

## Rejected

- Status quo: loses on 3. 8 and 8, 8 and 32: on 2; they would win if S18 weighed more than a fifth of the speed.

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A leg of 64 does not enter an array born at 8 | 64 MiB of room (ADR 0278) | `disks-joined` measures it; in `disks-partner` a leg takes 64, then an NVMe of 8 joins it |
| A spare on a hard disk takes a fast disk's place | it gives it back to the new one | until then, "8 and 8" |

## Confirmation

- The unit test of each kind in each place; `disks-true-keys` and `disks-halves` read the kernel; `disks-server`.

## Critique

- "Hard disks alone go back to 676 MiB", "SSDs change unmeasured": accepted, neither does.

## Consequences

- **S18 stays broken with a partner**, by 10 MiB with two disks, 98 with eight.
- A lone NVMe reads a large file at 0.92, and a small read waits 0.83 of before (53183973736, twelve pairs).
- A disk that becomes the partner gets its size, as it joins only blank.

## Revisit when

- Two hard disks at 8 write programs under 0.90 of 64: never measured.
- 56 MiB on the partner holds 0.90: with two disks it fits S18.
