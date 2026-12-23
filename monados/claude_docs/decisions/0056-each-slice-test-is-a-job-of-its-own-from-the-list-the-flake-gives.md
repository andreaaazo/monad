<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0056. Each slice test is a job of its own, from the list the flake gives

- Status: Accepted
- Supersedes: 0044
- Date: 2026-12-23
- Area: `ci`
- Decided by: user

## Context

- Both events of "Revisit when" of ADR 0044 came: the eight tests in turn take 41 of the 60
  minutes of VM (slices), and their timeouts sum to 105.
- One red repeats all 41, and the name of the job does not say which test failed.
- The user decided the split on 2026-12-22, this form on 2026-12-23. Analysis:
  `claude_docs/reports/devops/2026-12-23-the-slices-job-and-the-ci.md`, proposal 1.

## Drivers

1. A test never lacks time because of another, from principle 11.
2. A new slice changes no workflow, invariant 1 of ADR 0023.
3. Feedback speed, from principle 14: a red repeats and names one test.
4. The fewest parts, from principle 10.

## Options

| Option | 1 | 2 | 3 | 4 |
| --- | --- | --- | --- | --- |
| Status quo | no: 105 in 60 (verified) | yes | no: 41 minutes | one job |
| A. A matrix from the flake | yes | yes | yes: about 14 (inferred) | one more job, about 40 s |
| B. A matrix by hand, held by `tools/maps` | yes | no | yes | a list and its check |
| C. The tests at once in one job | no: 4 CPUs for all | yes | in part | a scheduler |
| D. 120 minutes | to 120 | yes | no | one job |

## Decision

- Chosen: A. List the slices runs `task test:slice -- --list`, the names of
  `test-slice.entries`; VM (slices) is a matrix on them, each `task test:slice -- <test>`.
- Why it wins: 1 and 3 over the status quo, 3 over D, 2 over B, 1 over C. It loses 4 to the
  status quo: 40 seconds.
- Each keeps 60 minutes: `boot` alone may take 40, and the build stays outside a
  `globalTimeout` (ADR 0044).
- Details: `claude_docs/topics/release.md`, "monadOS".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | 1, 3 | run 51119906908 | the tests took 4 minutes |
| B | 2 | a new test changes `monados.yml` | the list job failed by itself |
| C | 1 | `supported-github-runners.md` of `github/docs` | jobs were scarce |
| D | 3 | one job, one re-run | few tests stayed |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A test in the flake that no job runs | the matrix is the list | `tools/maps`, seen red on a list by hand and on an `exclude` |
| A merge starts 20 jobs, the limit of the Free plan (plan not verified) | more wait in line | the first runs: a hope until then |
| A `globalTimeout` over 60 | none | none |

## Confirmation

- `tools/maps`: the jobs `list` and `slices` compared, and `monadOS Gate` needing both.

## Critique

- Only part of the two jobs was compared: a checkout of `stable` passed. Accepted: their
  steps are now compared whole.

## Consequences

- The tests before the merge (ADR 0054) take the same list and task.

## Revisit when

- Jobs wait minutes in line, or a test passes 40.
