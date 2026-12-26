<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0153. `disks-server` judges the speed of a processor from the third run of its generation

- Status: Accepted
- Supersedes: 0141
- Date: 2026-12-26
- Area: `modules/disks`, `benchmarks`, `ci`
- Decided by: the session `manager-sessioni-claude`, which the user delegated; the user
  confirms before the first server

## Context

0141 judged a processor never seen by a limit no run gave. With too few runs, the benchmark
must say so, and never stop `main`. Analysis: action 2 of
`claude_docs/reports/incidents/2026-12-26-monados-red-on-main-synced-writes-on-an-8573c.md`.
ADRs 0113, 0119 and 0121 stand; this wins on the runs that set a limit. Two-way door.

## Drivers

1. No red by the processor GitHub gives: it stops `stable`.
2. No loss hidden.

## Options

35 runs, each judged by those before it, then by all: false reds; runs judged; of 1155 losses
made 1.3, 1.6 and 2 times worse, those past.

| Option | Reds | Judged | Past, by those before | Past, by all |
| --- | --- | --- | --- | --- |
| Status quo | 2, 0 | 35 | 274, 671, 913 | 291, 702, 924 |
| The common limits for all | 7, 7 | 35 | 315, 716, 929 | 315, 716, 929 |
| From the fifth run | 0, 0 | 13 | 118, 279, 342 | 237, 581, 740 |
| From the third | 0, 0 | 20 | 168, 414, 530 | 294, 704, 928 |

## Decision

- Chosen: from the third. The first three runs of a generation set its limits, for good: a
  slower one later is red, and never loosens them.
- As in 0141, an EPYC keeps the common limits; a Xeon has its own where one of the three came
  within 10% of them.
- Before, page and log say that the speed is not judged; only the space of the programs can be
  red.
- Such a run is neutral: it skips the job `Speed judged`, so `alert` closes no issue, `choose`
  takes the last commit judged, and the next red names the merges since then.
- It loses on 2 for the first three runs of a generation: 15 of the 35.
- An issue that asks for the limits at the third is a change of its own.

## Rejected

| Option | Loses on | Would win if |
| --- | --- | --- |
| Status quo; the common | 1 | no generation lost more |
| From the fifth | 2, no better on 1 | a limit of three runs turned red by chance |
| From the second | 1: 4 of 27 later runs | reds cost nothing |
| Green, not neutral | 2: it closes a true red, and `stable` takes it | none were red |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| Too tight a limit | twice in three measures (ADR 0121) | 0 of 22 later runs red, two after the choice |
| Runs not judged hold `stable`, security fixes too | three for each generation, once added | who adds them: a hope |
| The job is renamed | `choose` wants it green, else fails | `tools/maps`, `test_release.py` |

## Confirmation

- `test_server.py`: each limit, from `runs.csv`.
- `test_release.py`, `test_alert.py`: a run not judged is never chosen, nor the last green.

## Critique

- CRITIQUE

## Consequences

- On the user's list before the first server: these limits, and the losses in "Consequences" of
  0141.

## Revisit when

- A judged run is red by chance.
