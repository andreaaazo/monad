<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0097. GitHub requires pinned actions, approves every outside contributor, runs only the five events of the workflows, and reports vulnerabilities privately

- Status: Accepted
- Supersedes: 0093
- Date: 2026-12-16
- Area: `ci`
- Decided by: Claude, approved by user

## Context

ADR 0093 allowed four events in the Actions policy, and left open whether a policy
counts `workflow_call` apart. The REST reference lists `workflow_call` among the events
a policy restricts (`github/docs`, `src/rest/data/fpt-2026-03-10/actions.json`, "Create a
repository Actions policy", `allowed_events`, read on 2026-12-16), and the benchmarks
run through `workflow_call` (`.github/workflows/monados-benchmarks.yml`). The same
reference has no field for the admin bypass of an environment in "Create or update an
environment" (`deployments.json`). On 2026-12-16 the user asked Claude to apply the
settings with the owner's login.

## Drivers

1. Security, from principle 16: GitHub refuses every event the workflows do not use.
2. Correctness, from principle 11: no run of the workflows is blocked once the policy is
   active.
3. Reversible, from principle 17: each setting is one request or one toggle.

## Options

| Option | Security | Correctness | Reversible |
| --- | --- | --- | --- |
| Status quo: ADR 0093, four events | every other event refused | the benchmarks would be blocked once "Active", from the reference | yes |
| Five events: `push`, `pull_request`, `schedule`, `workflow_dispatch`, `workflow_call` | every other event refused | every workflow keeps its trigger, read in `.github/workflows/` | yes |
| No event policy | events held by zizmor's `dangerous-triggers` only | yes | yes |

## Decision

- Chosen, the settings of ADR 0093 with five events:
  - "Require actions to be pinned to a full-length commit SHA";
  - "Report a vulnerability", where `SECURITY.md` sends reports;
  - the label `red`;
  - no rule `code_quality` in `main-branch`;
  - `can_admins_bypass: false` on `monad-release`;
  - approval of the workflows of every outside contributor;
  - Dependabot security updates off, its alerts on;
  - the Actions policy `monad-events`, which allows `push`, `pull_request`, `schedule`,
    `workflow_dispatch` and `workflow_call`, in "Evaluate" until a week passes with
    nothing blocked, then "Active".
- Claude applied them on 2026-12-16 through the REST API with the owner's login, at the
  owner's request, all but the admin bypass of `monad-release`, which the API cannot set
  and the owner unticks on GitHub.
- Why it wins: it refuses as much as four events and blocks no workflow. It loses
  nothing against the status quo.
- Details: `claude_docs/topics/ci/github.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo, four events | correctness | `workflow_call` is an event of `allowed_events`, and monadOS calls the benchmarks with it | GitHub did not count a called workflow apart |
| No event policy | security | a new `workflow_run` or `issue_comment` would run, held by a linter only | a feature of GitHub needed many events |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The policy blocks a run once "Active" | a week in "Evaluate" first | the policy insights page, before "Active" |
| A setting drifts back | Settings compares them every day (ADR 0096) | `task settings:check`, in line with GitHub after they were applied on 2026-12-16 |

## Confirmation

- `.github/settings.json`, rewritten after they were applied, holds each of them, the
  allowed events included; Settings compares it with GitHub every day.

## Critique

- `claude_docs/reports/reviews/2026-12-16-chore-claude-docs-and-skills.md`, the review of
  `e81ae00` at the full level, with two critics. The strongest objection, finding 1,
  blocking: `.github/settings.json` recorded `can_admins_bypass: true` on `monad-release`,
  which GitHub no longer had, so Settings would turn red on the merge. It ended accepted:
  `task settings` regenerated the file from GitHub
  (`claude_docs/reports/reviews/2026-12-16-implementation-workflow-alignment.md`, proposal
  1).

## Consequences

- A new trigger, such as `workflow_run`, needs the policy changed first, then
  `task settings`.

## Revisit when

- The policy has passed a week in "Evaluate" with nothing blocked: then "Active".
