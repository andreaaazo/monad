<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0070. A red gate on `main` or on the pull request of a bot opens an issue

- Status: Accepted
- Date: 2026-12-16
- Area: `ci`
- Decided by: Claude, approved by user

## Context

GitHub tells a user of the runs they started, and of a schedule the user who last changed
its cron. Here the bots start most runs: Renovate opens pull requests as `monad-deps`,
and `monad-bench` merges the results of the benchmarks. Pull request 79 stayed red for
19 hours with nobody told. When monadOS turns red after a merge of a bot, `stable` stops
moving without a sound, security fixes included.

## Decision

- `ci.yml` and `monados.yml` have a job `alert` after their gate. It runs when the gate
  failed and the run was not cancelled; in CI only on a push to `main` or on a pull
  request whose author is a bot.
- It runs the root `scripts/ci/alert`: one issue with the label `red` for each workflow
  and branch or pull request, opened at the first red and commented at each one after,
  while it is open. The owner closes it.
- The job uses the `GITHUB_TOKEN` with `issues: write`, an exception to ADR 0027: an
  environment that only `main` may use is out of reach of a pull request. In CI the job
  checks out `main`, so no code of a pull request gets that token.
- The script takes the `gh` pinned in the root `mise.toml`. So Renovate relocks the root
  too, which `task`, pinned there, already needed, and the root has its own `outdated`.
- Details: `claude_docs/topics/ci.md`.

## Rejected

| Option | Why not |
| --- | --- |
| No alert | it is the problem |
| A push notification (ntfy, email) through an action of others | a secret and a third party; ntfy on the homelab does not exist yet |
| Looking at the dashboard and at Actions by hand | what happens today |
| The step inside the gate job | the gate would check out and set up at every run, or repeat the condition on three steps |
| The `gh` of the runner image | it moves with the image, not with a lock |

## Consequences

- An alert job that is skipped on a green run; the gates still cover every job of their
  workflow but this one, which comes after them.
- The label `red` must exist on GitHub, or the job fails and says so.
- A pull request of Dependabot has a read-only token, so its alert would fail.

## Revisit when

- ntfy runs on the homelab, or the issues turn out to be ignored as the emails were.
