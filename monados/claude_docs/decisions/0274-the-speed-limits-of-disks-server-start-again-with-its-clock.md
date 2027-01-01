<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0274. The speed limits of disks-server start again with its clock

- Status: Accepted
- Date: 2027-01-01
- Area: `modules/disks`, `benchmarks`
- Decided by: the session `manager-monados`, on the delegation of the user, each lower number included

## Context

`disks-server` measures otherwise: the clock of the processor, the whole wait of a read, an HDD with blocks of 4096
bytes, disks warmed first. Each limit of speed came from runs by a slow clock, which hid part of what a layer costs. ADRs
0113, 0119, 0121, 0153 and 0160 stand; this says which runs their rules read.

## Drivers

1. No loss hidden.
2. No red by chance: it stops `stable`.
3. `stable` moves: it holds security fixes.

## Options

| Option | 1 | 2 | 3 |
| --- | --- | --- | --- |
| Status quo: the runs of 2026 judge | yes | each run on an EPYC red for small reads | until a cure of nothing |
| A. The new runs set every limit | a noisy run widens one (0113) | yes | yes |
| B. As A, and under 2026 only by a decision, row by row | yes | yes | yes |

## Decision

- Chosen: B. `runs.csv` starts again with twelve runs of one commit (run 53183973736, its base side; the number after the
  commit is the pair): nine EPYC of three generations, three Xeon. Most limits are tighter.
- **Three are lower than in 2026: the loss was hidden, and is now seen.** The same stacks on one runner give 0.84 to 0.93
  of plain NixOS by the old clock, 0.73 to 0.83 by the true one (run 53143651975): the old numbers were of another ruler.
  - Small reads, 32 at once: 0.55, from 0.75 on one NVMe and 0.80 on two. The EPYC give 0.62 to 0.77.
  - Small synced writes on one NVMe: 0.65, from 0.75. One Xeon gives 0.65, the others 0.76 to 0.82.
- Where the rule would give less than in 2026 and no run is past, the number of 2026 stays. Two rows with none get one,
  for noise alone.
- The large write of an NVMe and its CPU are read by rounds 2 and 3: in three runs of 24 the first was still slow.
- The CPU saved to write the fast data must stay 1.05: 1.08 at worst.
- It loses on 3 for a generation with fewer than three runs: neutral until then, and `runs-2026.csv` stays its ceiling.
- Details: `claude_docs/code/modules/disks.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | 2 | nine EPYC of nine | the clock moved no share |
| A | 1 | rows widened by noise | none were noisy |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A limit goes lower to let a result through | only by a line of `DECIDED` | `test_limits.py` |

## Confirmation

- `test_limits.py`: each limit from its runs, none under 2026 but by a decision.

## Critique

- The way out was shut: limits waited for a judged run, and none could be. Accepted: the first come from Compare.

## Consequences

- What stays: small reads at 32 on NVMe, 0.62 to 0.77 of plain on an EPYC.

## Revisit when

- Each generation of 2026 has three runs here: then `runs-2026.csv` goes.
