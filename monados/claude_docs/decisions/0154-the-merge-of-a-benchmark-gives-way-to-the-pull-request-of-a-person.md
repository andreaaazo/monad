<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0154. The merge of a benchmark gives way to the pull request of a person

- Status: Accepted
- Date: 2026-12-26
- Area: `ci`, `benchmarks`
- Decided by: the session `manager-sessioni-claude`, which the user delegated

## Context

`main` takes only a branch up to date (the user decided). The CI of a result, 8 minutes, ends
before that of a person, 15, which starts again once it merges: 10 of 44 did. Proposal 1 of
`claude_docs/reports/devops/2026-12-26-the-wait-for-a-machine-and-the-last-job.md`. It wins on
two lines of ADR 0073: a result that cannot merge awaits the owner, and Data kept, for a result
not yet on `main`.

## Drivers

1. A person never starts again for a result.
2. The alarm never gives way, and no pull request stays open.
3. Least privilege: `monad-bench` gets no permission.
4. No wait added.

## Options

The 44 results of 19 to 26 December, replayed.

| Option | Restarts left | Results closed | Permission | Wait |
| --- | --- | --- | --- | --- |
| Status quo | 10 | 0 | none | none |
| A. Close at any look before the merge | 0 | 13 | none | none |
| B. Close once the result is green | 0 | 11 | reads checks | none |
| C. Wait until no person is up to date | 0 | 0 | none | 25 minutes, then open |

## Decision

- Chosen: A. For 25 minutes `../scripts/ci/auto-merge` looks every 10 seconds for a pull
  request of a person up to date, neither a draft nor from a fork: with one, it closes the
  result, then comments why and what got worse.
- Red or green, that one counts, until the next merge puts it behind: the App cannot read
  checks.
- Before Propose, `history:add` warns in the run of each worse result that opens an entry.
- A closed result loses its line: carrying it on costs 60 lines and a token in each Propose.
  The limits of speed count its samples, 90 days in the artifact, never the entries.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | 1 | 10 restarts | branches may be behind |
| B | 3 | GitHub asks `checks: read` | the App had it already |
| C | 2, 4 | the queue of 26 December | queues were short |
| Renovate too | essential only | GitHub merges its own | it used `auto-merge` |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| Branches may be behind, and results close for nothing | a test holds the rule of `main` | `test_main_still_takes_only_a_branch_up_to_date` |
| GitHub refuses the list, not yet tried with this token | the result merges, its run warns | `test_a_list_that_never_comes_merges_it_and_says_so` |

## Confirmation

- `test_auto_merge.py`, `test_history.py`.

## Critique

- A refused list was silent, a refused close left false comments, no comment said what got
  worse (important): fixed.
- 13 of 44 hides the busy days (important): accepted, below.

## Consequences

- On busy days most results close, 8 of 11 since 25 December. The next run opens an entry if
  they still differ, with a later commit.

## Revisit when

- `main` takes a branch that is behind, or a history gets no entry for weeks.
