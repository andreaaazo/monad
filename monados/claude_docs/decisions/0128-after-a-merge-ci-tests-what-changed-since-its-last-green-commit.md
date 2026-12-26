<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0128. After a merge CI tests what changed since its last green commit

- Status: Accepted
- Date: 2026-12-26
- Area: `ci`
- Decided by: the session `manager-sessioni-claude`, which the user delegated

## Context

- On a push CI tested no slice and no host: monadOS runs them all, 57 minutes at the median, and the next merge
  cancelled 66 of its last 110 runs. That holds only while each pull request is tested on the `main` it enters.
- It wins on two lines of ADR 0054: a push tests nothing; a base that does not evaluate is red.
- Replayed: the 121 merges of 24 to 26 December, slices alone.
- Analysis: `claude_docs/reports/devops/2026-12-26-the-ci-from-the-pull-request-to-the-release.md`, proposal 1a.

## Drivers

1. A broken `main` is red until its cure, and says so soon, from principle 11.
2. A merge that breaks nothing costs little, from principle 14.
3. The fewest parts, from principle 10.

## Options

| Option | Driver 1 | Driver 2 | Driver 3 |
| --- | --- | --- | --- |
| Status quo | an hour later, by monadOS | nothing | nothing new |
| A. Since the last commit whose CI passed | yes, in 14 minutes | 34 of 121 merges test something | a script, `actions: read` |
| B. Since the commit before | no: the next merge skips the broken slice | 24 of 121 | a word |
| C. Every one, at each push | yes | 18 jobs a merge | a word |

## Decision

- Chosen: A. A run red, cancelled or not over is not green, so its changes are tested again.
- With no such commit, or no comparison, all is tested, on a pull request too: a `main` that does not evaluate lets its
  repair in.
- Why it wins: driver 1 over the status quo and B, driver 2 over C. It loses driver 3.
- Details: `claude_docs/topics/ci/slices.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 1 | 66 of 110 runs of monadOS cancelled | the ruleset stayed strict |
| B | driver 1 | a green run closes the issue | a red stopped the merges |
| C | driver 2 | 97 of 121 merges change no slice | the tests took under 3 minutes |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A green commit left something untested | one without the script does not count, so the first tests all | `../scripts/ci/test_last_tested.py` |
| A test red by chance turns `main` red: 0.3 to 1.5 a day (inferred) | "Re-run failed jobs", then its cure | a hope |
| Merges in a row repeat what is not over: ten in ten minutes take 251, not 44 | none: all over in 23 minutes | the replay |

## Confirmation

- `tools/maps` on the job; `../scripts/ci/test_last_tested.py` and `scripts/test/test_changed.py` on the rule.

## Critique

- While the ruleset is strict, it repeats tests that passed. Accepted: it goes loose only after this.
- The green runs before tested no host, as the `r2d2` of #395. Accepted: the first run tests all.

## Consequences

- The CI of `main` lasts 7.6 minutes at the median, from 7.0, and 14.3 at p90, from 9.4.
- `strict_required_status_checks_policy` can go off: only the user does it.
