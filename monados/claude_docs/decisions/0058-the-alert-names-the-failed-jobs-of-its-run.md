<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0058. The alert names the failed jobs of its run

- Status: Accepted
- Date: 2026-12-23
- Area: `ci`
- Decided by: user

## Context

- Each red of a workflow adds "Red again" and a link to one issue. Under #157 and #179 the
  cause moved from ISO to VM (hosts) to VM (slices), and no comment said so.
- Analysis: `claude_docs/reports/devops/2026-12-23-the-slices-job-and-the-ci.md`, proposal 4.

## Drivers

1. Loud, invariant 8 of ADR 0023: the message says what failed, and never fails to come.
2. Least privilege, invariant 5.
3. The fewest parts, from principle 10.

## Options

| Option | 1 | 2 | 3 |
| --- | --- | --- | --- |
| Status quo | the run must be opened | `issues: write` | nothing new |
| A. The names in the issue and in each comment | yes | `actions: read` too | one call to GitHub |
| B. An issue for each job | yes, each closed alone | as A | up to 16 issues for one merge, closed by hand |

## Decision

- Chosen: A. The script lists the jobs of its run that ended in anything but success, a
  skip or neutral. When GitHub lists none, the message is written all the same and says so.
- Why it wins: driver 1 over the status quo, driver 3 over B. It loses driver 2 to the
  status quo by one permission that only reads, on a public repository.
- The gate is always among the names: leaving it out by name would leave nothing when a job
  was skipped, the red that only the gate sees.
- So is a job that failed and turned nothing red, as Propose the result, which is
  `continue-on-error`: GitHub gives its conclusion as `failure`, and no field tells it
  apart. Hence "Failed jobs", not "Red jobs".
- Details: `claude_docs/topics/ci/alerts.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | 1 | the comments of #157 and #179 | a workflow had one job |
| B | 3 | 4 of 16 red runs had two red jobs | each job had its own owner |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The names cannot be read, and the alert is lost | the failure is caught, and the message says it | seen with a stand-in that refuses the call; no test that lasts, as for every script of `../scripts/ci/` |

## Confirmation

- `tools/maps` compares the permissions of each `alert`. Nothing in `task check` fails when
  the names are dropped from the script.

## Critique

- The message called red a Propose the result that blocks nothing (shown on the API with
  another repository). Accepted: the word changed, and the case is said here.

## Consequences

- An `alert` reads the runs of the repository, which anyone can read.

## Revisit when

- GitHub names the failed jobs in a notification that reaches the owner.
