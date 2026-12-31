<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0121. A loss of `disks-server` past its limit is measured twice more, and the median counts

- Status: Accepted (0231)
- Date: 2026-12-25
- Area: `modules/disks`, `benchmarks`
- Decided by: the session `manager-sessioni-claude`, which the user delegated; the user
  confirms before the first server

## Context

ADR 0113, which stands, fails the benchmark on one measure, of three rounds. Run 51833879190
(#375) was red on random writes of the fast data: −19%. The green 51824777612 booted the same
two systems (store paths) on the same processor: no change of ours.

| Processor | What ten runs keep of plain NixOS there |
| --- | --- |
| EPYC 7763 | 1.03, 1.04, 1.03, 1.02, 1.00, 0.81 (red) |
| EPYC 9V74 | 1.02, 1.00 |
| Xeon 6973P-C | 0.93, 0.99 |

Rounds of ours fall alike in two green runs, and recover in the same boot: cause unknown.

## Drivers

1. No loss hidden (principle 18).
2. No red by chance, which stops `stable`: under 5% of runs.
3. CI time: 90 minutes a job.

## Options

1 is the mean of the cells with no limit, 15% slower. 2 is drawn from the ten runs, the noise
in the rounds; then by the model of the report of #364, which counts it twice, between the runs
too. One run of ten was red.

| Option | 1: caught | 2: red by chance | 3: minutes more |
| --- | --- | --- | --- |
| Status quo | 87% | 21%, 41% | 0 |
| Two more, only for a red | 84% | 4%, 15% | 3 on average, 51 at most |
| Always three measures | 89% | 7%, 19% | 62 |
| Two more, each after a restart | the same | not drawn | 53 at most |

## Decision

- Chosen: when a table would fail, its two layouts are measured twice more, and each measure
  is judged on the median of three differences, one not clear as none.
- It loses on 1: at worst 26 of 100, not 40. A loss of 30% is always caught.
- Driver 2 is not proven: 4% or 15%. What remains is a drop that lasts a whole run.
- The log names the loss, the page shows the three differences, the samples keep the nine
  rounds: same format. No limit moves.

## Rejected

| Option | Loses on | Would win if |
| --- | --- | --- |
| Status quo | 2 | no round fell alone |
| Always three | 3: 93 minutes of 90 | a round took a third |
| After a restart | 3: no margin | a red came back three times in one boot |
| A limit for this cell | 1 | its median were under 1 |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A drop that lasts a run | none | none: a hope |
| Every table fails: 82 minutes | `globalTimeout` of 85 | times of the logs, added |

## Confirmation

- `MeasuredAgain`, in `test_server.py`: which measures of three make a red.

## Critique

- Both critics: the 4% assumes a drop in the rounds. Accepted: both numbers stand. A loss
  cleared left no trace: now the log and the page.

## Revisit when

- Two reds by chance in twenty runs, or the same loss three times in one.
