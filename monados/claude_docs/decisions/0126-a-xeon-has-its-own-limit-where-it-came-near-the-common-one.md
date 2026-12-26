<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0126. A Xeon has its own limit in `disks-server` where one came near the common one

- Status: Superseded by 0141
- Date: 2026-12-26
- Area: `modules/disks`, `benchmarks`
- Decided by: the session `manager-sessioni-claude`, which the user delegated; the user
  confirms before the first server

## Context

Run 51855001133, on a Xeon 6975P-C, was red: +34% CPU to read. Not ours: a green Xeon
6973P-C had the same systems (store paths). ADRs 0113, 0119 and 0121 stand; this wins on the
runs that set a limit, and on "no loss at the median". We keep, of plain NixOS:

| Cell, limit | 10 EPYC | Xeon 6973P-C | 6975P-C |
| --- | --- | --- | --- |
| CPU to read, one NVMe, 0.75 | 0.88-0.96 | 0.83-0.85 | 0.746 |
| CPU to read, two, 0.75 | 0.86-0.97 | 0.83-0.97 | 0.746 |
| programs written, two, 0.65 | 0.72-0.81 | 0.76-0.87 | 0.69 |

## Drivers

1. No loss hidden.
2. No red by chance: it stops `stable`.

## Options

1: of these cells in 14 runs, 42, how many are red when 1.3 or 1.6 times worse (replay). 2: a Xeon
as bad as the worst (model).

| Option | 1 | 2 |
| --- | --- | --- |
| Status quo | 41, 42 | half are red |
| One limit, 0.50 by 14 runs | 0, 14 | none |
| One limit, 0.61 | 13, 42 | none |
| A Xeon by its runs: 0.60, 0.50, 0.50 | 31, 38 | none |
| A Xeon at 0.60 | 34, 41 | none |

## Decision

- Chosen: a Xeon by its four runs, with the rule of ADR 0113, where one came within 10% of the
  common limit, the least difference that counts. Any other processor, known or not, keeps
  the common one; a red and the page say whose.
- Only the page shows, on a Xeon, up to +67% and +100% CPU to read, and programs written 50% slower.
- Large reads with an HDD partner get 0.70, by the first five runs, as the median of 14 loses 1%:
  10 to 30%, red before, is only in the page.
- The median counts whole percents: random writes of the fast data, 0.995, get no limit.

## Rejected

| Option | Loses on | Would win if |
| --- | --- | --- |
| One limit | 1 | an EPYC lost as much |
| A Xeon at 0.60 | 2: 13% under the worst; one new Xeon took 10% | ten runs stay over |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| Red by chance on a Xeon: 23-47% of runs, not 42-64% (model, too high: good runs count as noise); most, large reads of three HDDs | ADR 0121 | a hope |

## Confirmation

- `test_server.py`: `WhereEachLimitComesFrom` computes each limit from `runs.csv`, and replays our
  reads at 1.3 and 1.6; `Judged` has each edge.

## Critique

- Both critics: 0.60 on a Xeon hides less. Rejected.

## Consequences

- On the user's list before the first server: these limits, and losses past ADR 0113:
  programs written 43% on one NVMe, 31% on two, 49% with an HDD; the large file 57%, with an HDD
  72%; synced writes 49%; random reads 17%; CPU to write +96%.

## Revisit when

- Six more Xeon runs, or one of another generation: these are of one.
