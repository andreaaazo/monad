<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0141. `disks-server` judges a processor by its generation, and one never seen by the widest limit

- Status: Superseded by 0153
- Supersedes: 0126
- Date: 2026-12-26
- Area: `modules/disks`, `benchmarks`
- Decided by: the session `manager-sessioni-claude`, which the user delegated; the user
  confirms before the first server

## Context

A Xeon 8573C was red by no change of ours, past a limit that no run of it set. Analysis:
`claude_docs/reports/incidents/2026-12-26-monados-red-on-main-synced-writes-on-an-8573c.md`. ADRs 0113,
0119 and 0121 stand; this wins on the runs that set a limit. Synced writes keep, of plain NixOS:

| Layout, old limit | 21 EPYC | 5 Granite Rapids | 2 Emerald Rapids |
| --- | --- | --- | --- |
| one NVMe, 0.75 | 0.80-0.86 | 0.80-0.84 | 0.73-0.81 |
| two, 0.30 | 0.67-0.84 | 0.51-0.68 | 0.31-0.45 |

## Drivers

1. No loss hidden.
2. No red by chance: it stops `stable`.

## Options

1: red when 1.3, 1.6, 2 times worse, of 56 synced writes. 2: an 8573C red (model).

| Option | 1 | 2 |
| --- | --- | --- |
| Status quo | 29, 30, 32 | 37-49% |
| One limit, 0.60 and 0.25 | 2, 29, 30 | 4-7% |
| A row for the 8573C | 28, 29, 32 | 4-7% |
| By generation, two NVMe at 0.50 | 28, 49, 53 | 4-7% |

A processor never seen, of 924 cells (a known one: 237, 568, 738); 2: three runs, by the others' limits:

| Judged by | 1 | 2 |
| --- | --- | --- |
| the common | 254, 579, 741 | red |
| the widest | 143, 523, 715 | red |
| the widest less 10% | 25, 317, 633 | green |

## Decision

- Chosen: synced writes of two NVMe at 0.50, by the EPYC runs; each generation of Xeon by its own, with
  the rule of ADR 0113, where one came within 10% of the common limit. An EPYC keeps that: the rule would widen three, but no run is past.
- A processor never seen: the widest known less 10%, the least difference that counts; a measure with
  no limit stays red.
- It loses on 1, most at 1.3 times. The first run on a known processor sees it as before.
- Page and log say whose limit it was.
- As in 0126: large reads with an HDD partner get 0.70; the median counts whole percents.

## Rejected

| Option | Loses on | Would win if |
| --- | --- | --- |
| All others | 1 or 2 | an EPYC lost as much |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| Two runs set the 8573C: 10% red; a wide limit lasts | again at five | a hope |

## Confirmation

- `test_server.py`: each limit, from `runs.csv`.

## Critique

- At 1.3 times a known processor sees 237 cells, not most. Accepted, written.

## Consequences

- On the user's list before the first server: these limits, and losses past ADR 0113: programs written
  46% on one NVMe, 31% on two, HDD 49%; read 38%, HDD 33%; the large file 57%, HDD 72%, three
  HDDs 40%; synced writes 27%, two NVMe 69%; random reads 18%, HDD 35%; large reads of the fast data
  37%; CPU to write +96%.

## Revisit when

- Five runs of the 8573C, or of a new processor.
