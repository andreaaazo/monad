<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0053. Renovate starts again after each merge of its own

- Status: Accepted
- Date: 2026-12-22
- Area: `ci`
- Decided by: user

## Context

- `main` takes only a branch up to date, so each merge puts the other open pull requests
  behind, and only Renovate rebases its own, at its next run: GitHub starts its hourly
  cron every 5.4 hours on average.
- Analysis: `claude_docs/reports/incidents/2026-12-22-monados-red-on-main-disk-unplug.md`.

## Drivers

1. A green pull request of Renovate merges without a person or a clock.
2. `main` never receives what was not tested whole.
3. The pull requests of the owner are not put behind more often, and the fewest runs.

## Options

| Option | Driver 1 | Driver 2 | Driver 3 |
| --- | --- | --- | --- |
| Status quo | no: one a run, in each of the last four (verified) | yes | yes |
| After its own merges | yes, unless another merge comes between | yes | a run for each merge of Renovate |
| After every merge | yes | yes | no: 15 to 20 merges a day (`gh pr list`), each may put an open one behind (inferred) |
| A branch need not be up to date | yes | no | yes |

## Decision

- Chosen: `renovate.yml` starts on a push to `main` too, and its job runs for a push only
  when `monad-deps` made it.
- Why it wins: driver 1 at almost no cost on driver 3. On the times of the last four runs
  it would have emptied the queue in three (inferred). It loses when another merge comes
  between: what is left waits for the cron, accepted.
- Details: `claude_docs/topics/ci/renovate.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 1 | #169 waited 17 hours, green | GitHub kept its schedule and one pull request were open |
| After every merge | driver 3 | the critic's replay on #161 and #162 | the owner merged weekly |
| A branch need not be up to date | driver 2 | `github/docs`, "Loose" | the checks after the merge held the release alone |
| A merge queue | not offered | only for repositories of an organization (`github/docs`) | the repository moved to one |
| `workflow_run`, as before #59 | not allowed | the policy `monad-events` | never |
| A timer on the homelab | driver 1 | it still merges one a run, and no such machine exists | the cron of GitHub stopped |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| `github.event.sender` of an auto-merge is not `monad-deps[bot]` | the actor of that push is (run 51053342987); else, the cron | the first merge of Renovate after the change |
| A merge of the owner replaces a waiting run and is then skipped | `queue: max` on the group | none until seen |

## Confirmation

- `task check`: `../tools/maps/` compares the triggers, the `if` and the group.

## Critique

- The report of "Context": a run after every merge delays the owner's pull requests;
  accepted. Then
  `claude_docs/reports/reviews/2026-12-22-implementation-renovate-after-its-own-merges.md`.

## Consequences

- Each merge of the owner starts a run whose job is skipped.

## Revisit when

- Renovate runs on a machine of the owner.
