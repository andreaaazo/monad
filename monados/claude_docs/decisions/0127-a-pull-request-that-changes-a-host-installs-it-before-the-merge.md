<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0127. A pull request that changes a host installs it before the merge

- Status: Accepted
- Date: 2026-12-26
- Area: `ci`
- Decided by: the session `manager-sessioni-claude`, which the user delegated

## Context

- ADR 0054, decided by the user, runs before the merge the slice tests a pull request changes, and leaves VM (hosts),
  the ISO and the benchmarks after it. This one wins on VM (hosts) alone; the rest of 0054 stands.
- What changed: #361 broke the install of `vader`, unseen until `main` (run 51882645908); and VM (hosts) is now
  measured, 5.2 minutes at the median.
- Analysis: `claude_docs/reports/devops/2026-12-26-the-ci-from-the-pull-request-to-the-release.md`, proposal 3. Not
  built yet: `/devops-implementa`.

## Drivers

1. A host that no longer installs never reaches `main`, from principle 11.
2. A pull request that changes no host waits for nothing more, from principle 14.
3. The fewest parts, from principle 10.

## Options

| Option | Driver 1 | Driver 2 | Driver 3 |
| --- | --- | --- | --- |
| Status quo | no: #361 (verified) | yes | nothing new |
| A. The hosts whose derivation changes | yes: #361 changed the one of `vader` (verified) | yes: 53 of the last 59 merges changed none (verified) | a job, and the hosts in the list |
| B. The hosts, always | yes | a job more at each run, 5.2 minutes beside a Test of 7 (measured) | a job |

## Decision

- Chosen: A, needed by `Gate`, by the rule of the slices: `drvPath` against the base, a job that always runs and whose steps
  test `changed`.
- Why it wins: driver 1 over the status quo, driver 2 over B. It loses driver 3, accepted for a fault that took an hour to
  show and stopped `stable`.
- Details: `claude_docs/topics/ci/slices.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 1 | run 51882645908 | no change of a slice could break a host |
| B | driver 2 | 53 of 59 merges change no host | the derivation of a host changed at most merges |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The derivation holds the commit, so every merge changes it | the hosts are evaluated through `path:`, with no revision, as `test:host` does | 53 of 59 merges left them unchanged |
| An intermittent red blocks a pull request | "Re-run failed jobs"; none of the hosts in 45 runs since 24 December | a hope past them |

## Confirmation

- To write with the job: the rule of `tools/maps` that holds the job of the slices, on this one too.

## Critique

- One critic, on the report: the evidence first named the wrong run, since the issue #389 had opened on an earlier red.
  Accepted, corrected here; the check itself, "would have caught #361", it confirmed.

## Consequences

- A pull request that changes a host, or nixpkgs, installs it: about 7 minutes, less than the slices it also changes.
