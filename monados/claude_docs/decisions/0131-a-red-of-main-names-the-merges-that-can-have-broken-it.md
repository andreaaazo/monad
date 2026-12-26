<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0131. A red of `main` names the merges that can have broken it

- Status: Accepted
- Date: 2026-12-26
- Area: `ci`
- Decided by: the session `manager-sessioni-claude`, which the user delegated

## Context

- A red of `main` covers 3 merges at the median, and the issue named only its jobs.
- Of its 14 reds since 24 December 6 were intermittent faults of ours, uncounted.
- Analysis: `claude_docs/reports/devops/2026-12-26-the-ci-from-the-pull-request-to-the-release.md`, proposal 2.

## Drivers

1. Loud and true, from principle 11.
2. Least privilege.
3. The fewest parts, from principle 10.

## Options

| Option | Driver 1 | Driver 2 | Driver 3 |
| --- | --- | --- | --- |
| Status quo | the jobs alone | nothing new | nothing new |
| A. The alert reads the checks GitHub keeps | the merges, or "not known" | nothing new | a query and a rule |
| B. The alert compares the derivations of each merge | the merges | nothing new | Nix, minutes for each merge |
| C. Run the red job again | a green one buries the fault | `actions: write` | a call |

## Decision

- Chosen: A. The name of a job, `VM (slices) (true, boot)`, already says whether a pull request changed that test.
- When one does not say it, or changes what runs the test, it is "not known", and every merge is named.
- "Intermittent" only when no merge changed the test since it passed and the log names it.
- Such a test has one issue: its comments are the count, and only its cure closes it. It wins on the line of ADR 0058
  against an issue for each job: each has its own cure.
- Why it wins: driver 1 over the status quo and C, driver 3 over B.
- Details: `claude_docs/topics/ci/alerts.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 1 | 6 of 14 reds blamed no merge | a run covered one merge |
| B | driver 3 | the pull request compared them | its job stopped saying it |
| C | driver 1 | the disk fault passed 44 times of 45 | the faults were all of the runner |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The token cannot read the checks of a pull request | "not known", and every merge | `../scripts/ci/test_alert.py`; the token, only in CI |
| A renamed job | "not known" | the same test |
| A new file runs the tests, and its merge is cleared | a list by hand, red when a file is gone | the same test |
| A merge that changed an intermittent test is named | "can have" | a hope |

## Confirmation

- `../scripts/ci/test_alert.py` on the rule and the log, seen red before each fix.
- Replayed on 39 reds of `main`: of 8 slices, all intermittent, 5 said so and 3 "not known"; VM (hosts), #361, the cause.

## Critique

- A host red in CI and in monadOS had two issues, and two timeouts read the same. Accepted: the issue is of the test
  that the log names, with its last wait.

## Consequences

- A script now reads the names of the jobs. No trigger is new: `monad-events` changes nothing.
