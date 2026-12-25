<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0115. A green run closes the issue of its red

- Status: Accepted
- Date: 2026-12-25
- Area: `ci`
- Decided by: the session `manager-sessioni-claude`, which the user delegated

## Context

- The user asked it: issues of reds already repaired stayed open for hours, as #349 and
  #240. Only a person closed them, for no reason written; 0058 stays in force.

## Drivers

1. Loud, invariant 8 of ADR 0023: no issue closes while its red stands, and a failed close
   is seen.
2. No issue holds `stable`, which waits for green runs.
3. Least privilege, invariant 5.
4. The fewest parts, from principle 10.

## Options

| Option | 1 | 2 | 3 | 4 |
| --- | --- | --- | --- | --- |
| Status quo: a person | an open issue no longer means a red | apart | `issues: write` on a red | nothing new |
| A. `alert` runs on green too, and reads the pull requests of the issues | the issue names the later red | `continue-on-error` in CI and monadOS | the same, also on a green | a longer script |
| B. A workflow of its own, on `workflow_run` or a schedule | its own `alert` when it fails | apart | the same, once | a workflow, a trigger, twice the runs |

## Decision

- Chosen: A, only for the issues of `github-actions`, by the exact title.
- Why it wins: driver 4 over B. It loses driver 2 to B, by one line in two workflows.
- `Closes #<number>` in the pull request of the fix stays (the user decided): an issue
  already closed is no error.
- Details: `claude_docs/topics/ci/alerts.md`, "How it closes".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | 1 | #349, #240 | no issue outlived its red |
| B | 4 | on `workflow_run`, a run more for each run; on a schedule, late, as below | closing needed the runs of several workflows |
| A with `pull_request: closed` | 4 | GitHub starts nothing on one in conflict (`events-that-trigger-workflows.md`) | none were in conflict |
| A with `pull_request_target: closed` | 3, 4 | a trigger whose token writes, for a case never seen | red pull requests closed unmerged |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A green of an older commit closes a newer red | the issue names its runs; a higher run id keeps it open | `test_alert.py` |
| The run ids stop growing | none: GitHub documents only that `run_number` grows | a hope, true on the 899 runs of `ci.yml` |
| A skipped or cancelled run counts as green | the `if` and `RESULTS` | `test_alert.py`, `test_docs.py` |
| A chance red closes itself, its cause unknown | the closed issue keeps its runs | none |

## Confirmation

- `../scripts/ci/test_alert.py`, and `../tools/maps` on each `alert`.

## Critique

- The strongest: a pull request closed unmerged waits hours, not the hour first written.
  Accepted: chosen again on the measure.

## Consequences

- Each green run has one more short job.
- The issue of a pull request closed unmerged waits for the next `alert`: at most 7.8 hours
  from 18 to 25 December 2026, when the hourly Renovate started each 5.5, in the median.
