<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0153. `disks-server` judges the speed of a processor from the third run of its generation

- Status: Accepted (0231)
- Supersedes: 0141
- Date: 2026-12-26
- Area: `modules/disks`, `benchmarks`, `ci`
- Decided by: the session `manager-sessioni-claude`, which the user delegated

## Context

0141 judged a processor never seen by a limit no run gave. Analysis: action 2 of
`claude_docs/reports/incidents/2026-12-26-monados-red-on-main-synced-writes-on-an-8573c.md`.
ADRs 0113, 0119 and 0121 stand; this wins on which runs set a limit. Two-way door.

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

- Chosen: from the third. The first three runs of a generation set its limits: a later
  one never loosens them.
- A generation is the CPU family and model of `/proc/cpuinfo`: a new name of a known one, as
  6973P-C and 6975P-C, is judged at once.
- As in 0141, an EPYC keeps the common limits; a Xeon has its own where one of the three came
  within 10% of them.
- Before, page and log say so, and only the space of the programs can be red. That run is
  neutral: it skips the job `Speed judged`, as a lost signal does, so `alert` closes no issue,
  `choose` takes the last commit judged, and the next red names the merges since then.
- It loses on 2: 15 of the 35 runs.

## Rejected

| Option | Loses on | Would win if |
| --- | --- | --- |
| Status quo; the common | 1 | no generation lost more |
| From the fifth | 2, no better on 1 | a limit of three runs turned red by chance |
| From the second | 1: 4 of 27 later runs | reds cost nothing |
| Green, not neutral | 2: it closes a true red | none were red |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| Too tight a limit | twice in three measures (ADR 0121) | 0 of 22 later runs red |
| Runs not judged hold `stable`, security fixes too | `choose` is red at the next release, within a week | `test_release.py` |
| A slowdown merged meanwhile sets the limits | set them once a later commit is judged green | a hope |
| The job is renamed | red | `tools/maps` |

## Confirmation

- `test_server.py`: each limit, from `runs.csv`; `test_release.py`, `test_alert.py`: the neutral
  run.

## Critique

- `stable` could stay behind with each release green. Accepted: `choose` turns red.

## Consequences

- The user confirms, before the first server, these limits and the losses of 0141.

## Revisit when

- A judged run is red by chance.
