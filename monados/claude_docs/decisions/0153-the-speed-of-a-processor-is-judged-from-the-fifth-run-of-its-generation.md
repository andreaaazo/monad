<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0153. `disks-server` judges the speed of a processor from the fifth run of its generation

- Status: Accepted
- Supersedes: 0141
- Date: 2026-12-26
- Area: `modules/disks`, `benchmarks`, `ci`
- Decided by: the session `manager-sessioni-claude`, which the user delegated; the user
  confirms before the first server

## Context

0141 judged a Xeon by its first two runs, and a processor never seen by a limit that no run
gave. The manager: with too few runs, say it, never stop `main`, never invent a limit.
Analysis: action 2 of
`claude_docs/reports/incidents/2026-12-26-monados-red-on-main-synced-writes-on-an-8573c.md`.
ADRs 0113, 0119 and 0121 stand; this wins on the runs that set a limit.

## Drivers

1. No red by the processor GitHub gives: it stops `stable`.
2. No loss hidden.

## Options

35 runs, 33 limits. 1: red runs, judged by those before each, then by all. 2: of 1155 losses
made 1.3, 1.6 and 2 times worse, those past; then those past within three runs.

| Option | 1 | 2 |
| --- | --- | --- |
| Status quo | 2, 0 | 291, 702, 924; 37, 75, 89% |
| The common limits for all | 7, 7 | 315, 716, 929; 38, 75, 89% |
| From the fifth run of a generation | 0, 0 | 237, 581, 740; 34, 72, 87% |
| The same, the EPYC as one | 0, 0 | 265, 643, 816; 36, 73, 88% |
| From the third | 0, 0 | 291, 702, 924; 37, 75, 89% |

As they came, 2 is lower: 274, 671, 913 for 0141, and 118, 279, 342 from the fifth run, which
judged 13 of 35. Limits set by three runs turned none of 20 later ones red: five is the number
asked for, that of ADR 0113, not one these runs prove.

## Decision

- Chosen: a generation with five runs in `runs.csv` is judged; on another, page and log say
  so, and are red only on the space of the programs.
- It loses on 2: 7 of 35 runs are not judged (8573C, EPYC 9V45). A loss stays, so the next
  judged run sees it.
- The artifact of a run names its processor. The `alert` of monadOS counts its runs: at five,
  with fewer in `runs.csv`, it opens an issue, never red.
- As in 0141: an EPYC keeps the common limits; a Xeon has its own, by ADR 0113, where it came
  within 10% of them; synced writes of two NVMe have 0.50, large reads with an HDD partner
  0.70; the median counts whole percents.

## Rejected

| Option | Loses on | Would win if |
| --- | --- | --- |
| Status quo, the common | 1 | no generation lost more |
| The EPYC as one | 1: Zen 5 judged by Zen 3 and 4 | it stayed rare |
| From the third | five was asked for | the user prefers 2 |
| A job for the count | a second one that writes | `alert` lost its permissions |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A run not judged is green after a true red: it closes the issue, and `stable` can take it | the next judged run is red | none: a hope |
| The count is by model, the judgement by generation: a false issue for Granite Rapids, none for a new pair | count by `GENERATIONS` | not done |
| Nobody adds the runs | the issue | `test_count_runs.py`; on GitHub, a hope |

## Confirmation

- `test_server.py`: each limit and count, from `runs.csv`.
- `tools/maps`: the name of the artifact, the step that counts.

## Critique

- "From the third" was rejected on a number of another rule. Accepted: the true one is above.

## Consequences

- On the user's list before the first server: these limits, and the losses in "Consequences" of
  0141.

## Revisit when

- The issue opens.
