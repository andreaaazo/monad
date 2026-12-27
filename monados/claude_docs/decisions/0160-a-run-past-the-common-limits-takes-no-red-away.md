<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0160. A run past the common limits takes no red away

- Status: Accepted
- Date: 2026-12-27
- Area: `ci`, `release`, `modules/disks`
- Decided by: the session `manager-sessioni-claude`, which the user delegated

## Context

A Xeon has limits wider than the common ones (ADR 0153). A red on an EPYC could close at the
next run on a Xeon, with the loss there, and `stable` took it. This wins on the line of 0153
where each run judged closes an issue and moves `stable`. Two-way door.

## Drivers

1. No loss hidden: only a run as strict takes a red away.
2. `stable` leaves no healthy run: it holds security fixes too.

## Options

Of the 37 runs of `runs.csv`, 8, all healthy and on a Xeon, are past a common limit. Then each
cell with a limit, made 1.3, 1.6 and 2 times worse, over each pair of runs: how often the one
after a red passes.

| Option | Healthy runs `stable` leaves, with no red | Losses it takes after a red |
| --- | --- | --- |
| Status quo | 0 of 37 | 31%, 17%, 7% |
| A: such a run is always neutral | 8 of 37 | 18%, 9%, 5% |
| B: it closes no issue, and `stable` takes it | 0 of 37 | 31%, 17%, 7% |
| C: it takes no red away | 0 of 37 | 18%, 9%, 5% |

## Decision

- Chosen: C. Such a run closes no issue, and `stable` takes it unless `disks-server` was red,
  before or after it, since the last run within the common limits.
- `server.py` says `judged-past-common`: `Speed judged` is skipped, which makes `alert`
  neutral, and the job `Speed past the common limits` tells `choose`. A lost signal runs neither:
  neutral, as in 0153.
- `choose` reads each run, whatever its end, and its attempts in order: a red run again counts.
- It costs 0.28 more runs of wait after a cure.

## Rejected

| Option | Loses on | Would win if |
| --- | --- | --- |
| A | 2: 22% of the runs | few healthy runs were past one |
| Status quo; B | 1: the loss reaches the machines | a red did not already hold `stable` |
| `choose` reads the open issue | 1: `alert` can fail to open it | it could not |
| Only the same generation takes a red away | 2: 3 to 13 of 37 runs each | GitHub let us choose the processor |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The issue of another red stays open too | the next run within them closes it: 29 of 37 | the runs |
| `stable` waits after a cure | `choose` names the run to start again | `test_release.py` |
| A loss seen first on a Xeon reaches `stable` | none: A alone holds it | open point of `claude_docs/code/modules/disks.md` |

## Confirmation

- `test_server.py`: what each run says; `test_release.py`: what `choose` takes; `test_alert.py`: a
  skipped `Speed judged` closes nothing; `tools/maps`: both jobs, whole.

## Critique

- `choose` took such a run when the red came after it. Accepted: a red on either side holds it.

## Consequences

- A generation that loses less can still pass with the loss there: 9% at 1.6 times.

## Revisit when

- A red closes with no cure.
