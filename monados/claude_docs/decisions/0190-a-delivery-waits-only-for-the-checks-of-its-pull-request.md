<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0190. A delivery waits only for the checks of its pull request

- Status: Accepted
- Date: 2026-12-31
- Area: `.claude/skills`
- Decided by: user

## Context

- ADR 0051 says: "While the long tests are red on the default branch, the skills merge only the repair." This ADR
  wins on that line alone.
- The user decided, 2026-12-26, and again on 2026-12-27 and 2026-12-31: the checks of `main` take too long, so a
  delivery waits only for those of its pull request. A constraint.
- monadOS takes 65 minutes at the median, CI on a pull request 11.6
  (`claude_docs/reports/devops/2026-12-30-the-runs-of-main-that-pile-up.md`).
- 32 of 72 pull requests waited over 15 minutes once green, 29% of that with `main` red, and no change had brought 20
  of 37 reds (`claude_docs/reports/devops/2026-12-26-the-ci-from-the-pull-request-to-the-release.md`).

## Drivers

1. No fault reaches a deployment unseen (principles 4 and 11).
2. The works that are ready ship.

## Options

| Option | Driver 1 | Driver 2 |
| --- | --- | --- |
| Status quo: on a red `main` only the repair | `stable` wants both gates green | every work waits |
| A. Only the checks of the pull request | the same `stable`; a second red can hide behind the first | nothing waits |
| B. On a red `main`, only the works that do not touch what is red | the same; fewer hidden reds | those works wait |
| C. The long tests of the merge before, ended | the same; each red has one merge | 65 minutes a merge |

## Decision

- Chosen: A. A red `main` gets its repair at once, by `/sre-indaga`, in parallel; a delivery adds no red of its own.
- GitHub asks the same: `main-branch` wants `Gate` and GitGuardian green on a branch up to date, nothing of the state of
  `main`; `monadOS Gate` holds `stable` alone (the live rules, 2026-12-31).
- A slice or a host red on `main`, not changed by a pull request, is not red there (`claude_docs/topics/ci/slices.md`).
- Why it wins: driver 2; `stable`, not the merge, holds driver 1.
- Details: `claude_docs/skills.md`.

## Rejected

| Option | Loses on | Would win if |
| --- | --- | --- |
| Status quo | driver 2 | a merge reached the machines by itself |
| B | driver 2, and the constraint | the reds of the ISO and the benchmarks often hid another |
| C | driver 2 | the long tests took minutes |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A new red hides behind the old one | `stable` waits for both cures; the issue names the merges that changed a red job, all of them for the ISO and the benchmarks (ADR 0131) | `../scripts/ci/test_alert.py`; not yet seen on GitHub |
| `main` stays red, and the machines get no update | the issue `red`; `/consegna` names `/sre-indaga` | a hope |

## Confirmation

- None for the skills, which no check reads; `task settings:check` holds what GitHub asks.

## Critique

- Strongest objection: `Gate` runs neither the ISO nor the benchmarks, which B would guard. Accepted, and said above; the
  constraint still leaves B out.

## Consequences

- Renovate, which already went on (the user decided, 2026-12-23), is no exception any more.
- A red that a pull request meets too, as a lint of `main`, still stops it: that check is its own.
