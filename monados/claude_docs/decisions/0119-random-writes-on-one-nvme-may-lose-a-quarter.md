<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0119. Random writes on a server's one NVMe may lose 25% against plain NixOS

- Status: Accepted (0231)
- Date: 2026-12-25
- Area: `modules/disks`, `benchmarks`
- Decided by: the session `manager-sessioni-claude`, which the user delegated; the user
  confirms before the first server

## Context

ADR 0113, which stands, leaves this loss out, unsaid, though its five runs have it. With no
row in `LIMITS`, a clear 10% fails the benchmark. The analysis:
`claude_docs/reports/incidents/2026-12-25-disks-server-cpu-on-a-xeon.md`.

| Processor | 4 KiB random writes, % lost by run, none clear |
| --- | --- |
| EPYC 7763 | 5.6, 5.8, 8.0, 4.9 |
| EPYC 9V74 | 4.1, 4.7 |
| Xeon 6973P-C | 12.7, 2.4 |

## Drivers

1. No loss hidden.
2. No red by chance: it stops `stable`.
3. Small.

A constraint: the format of ADR 0113.

## Options

| Option | 1 | 2: red by chance (model) | 3 |
| --- | --- | --- | --- |
| Status quo | yes | here 18% of runs, any measure 52% | none |
| A row at 0.75 | past 25% | 0, any 41% | one line |
| A row at 0.85 | past 15% | 0.3%, any 41% | one line |
| By processor | tightest | unknown: two Xeon runs | larger |

The model overstates: before the CPU rows it wants 5 reds in 8 runs, not 1. Here there was
none: at most 31% a run, at 95%.

## Decision

- Chosen: 0.75, by the rule of ADR 0113, on its five runs or on all eight.
- It wins on 2, and loses on 1: 10 to 25% is only written in the page.
- The format buys that a second disk joins with no reformat. That its md and dm-integrity
  cost this is inferred: on two disks, compressed, they keep 100 to 106% of one.
- `runs.csv`, beside `server.py`, says where each limit comes from: 28 from five runs, this
  from all, three of CPU at 0.61 from a decision (the report); or why there is none: a
  smallest gain, or no loss at the median, nor 10% on a processor. Random reads of the fast
  data lost 15%, then gained 16%, on one processor: noise.

## Rejected

| Option | Loses on | Would win if |
| --- | --- | --- |
| Status quo | 2 | not all 8 runs lost |
| 0.85 | the rule of ADR 0113; near the worst run | ten runs lost no more |
| By processor | 3 | ten runs of each were kept |
| Six rounds | 2: 17% | the median, 5%, were 0 |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| It grows to 25% unseen | the page lists it from 10% | none: a hope |
| A new measure is forgotten | it needs its line | added alone: red (trial) |

## Confirmation

- `WhereEachLimitComesFrom`, in `test_server.py`: each limit computed again, each measure of
  each table there, no loss without a limit.

## Critique

- One median of all runs passed the loss of the incident, on a Xeon alone. Accepted: each
  processor is read too.

## Consequences

- A new measure enters `runs.csv` with no run.

## Revisit when

- A run loses over 25%: red.
- Ten runs are kept: rows set again.
- The first server, before its data: all here is simulated.
