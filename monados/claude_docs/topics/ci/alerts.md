<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Alerts

How a red workflow reaches the owner, and how its issue closes. A part of
`claude_docs/topics/ci.md`.

## The job alert

- Each workflow that runs on `main` or a schedule has a job `alert`, for when the jobs it
  needs all succeeded or one failed, never for a run cancelled or skipped; `tools/maps`
  compares its `if` and its step.
- In CI it runs only on a push to `main` or on a pull request whose author is a bot
  (`user.type == 'Bot'`): a person sees the red of their own pull request.
- Why: GitHub notifies only who started a run, or who created or last changed a schedule
  (`notifications-for-workflow-runs.md` of `github/docs`), so nobody for a run of a bot.
- Rejected: a push notification, which needs a third party and a secret; the `gh` of the
  runner, which moves with the image.

## The issue

- The job runs `../scripts/ci/alert`: one issue with the label `red` for each workflow and
  branch or pull request, titled `<workflow> is red on <place>`, opened at the first red
  and commented at each one after, while it is open.
- Both name the jobs that failed, also a Propose the result that turned nothing red, or say
  that GitHub listed none (ADR 0058); the issue links to "When a Check Fails" of
  `../CONTRIBUTING.md`.
- The script lists the issues by label and author, `github-actions[bot]`, so it never
  touches one of a person; with the REST API, since `gh issue list` reads the search index
  (`list.go` of gh 2.108.0), late: a red could comment an issue just closed.
- It uses the `gh` pinned in the root `mise.toml`, so Renovate relocks the root too.
- The label `red` must exist on GitHub, or the job fails; `../.github/settings.json`
  records it.
- The setup installs no tool of a module, which may be the very red to report.

## How it closes

- A green run closes the issue of its workflow and place, and names itself there (ADR
  0115). Green is `success` for each job that `alert` needs.
- Not when the issue names a run with a higher id: on `main` the CI of an older commit can
  end green after a newer one is red. A run repeated green closes its own red.
- Each run of any `alert` also closes the issues of the pull requests merged or closed:
  after a merge with Labels, otherwise hours later at worst (ADR 0115).
- A skipped job is no green: the issue of monadOS Release waits for a release.
- The pull request of the fix may close it first, with `Closes #<number>` (the user
  decided); a later red opens a new issue.
- When GitHub refuses, `alert` is red, and its log names each issue left open and the
  command to close it; a later run tries again, and may repeat the comment.
- In CI and monadOS `alert` has `continue-on-error`: `scripts/release/choose` takes only
  green runs, and an issue left open must not hold `stable`. On a red the gate still
  turns the run red.

## The token

- The job writes with the `GITHUB_TOKEN`, `actions: read` and `issues: write`, compared by
  `tools/maps`, one of two exceptions to one App for each job that writes
  (`claude_docs/topics/ci.md`): an environment that only `main` may use is out of reach of
  a pull request.
- In CI the job runs as the pull request defines it (`events-that-trigger-workflows.md` of
  `github/docs`). It checks out `main`, for the script of `main`; a pull request that
  changes the job is bound by two things.
- A pull request from a fork gets no write token (`forked-write-permission.md` of
  `github/docs`; this repository is public).
- Only the owner, `monad-deps` and `monad-bench` write a branch other than `main` and
  `stable`, by the ruleset `side-branches` (`claude_docs/topics/ci/github.md`).

## Order

- In CI each push has a concurrency group of its own, and the script takes no lock: two red
  pushes would open two issues.
- So the `alert` of `ci.yml` has a group for each ref, held by `tools/maps`, with
  `queue: max`: without it GitHub drops a red that waits
  (`actions-group-concurrency.md` of `github/docs`).
- The other workflows run one at a time.

## Open points

- Not yet seen on GitHub: an `alert` of Renovate, Settings, monadOS Release Token or
  Labels; two red pushes in a row on the group of CI; an issue that closes by itself; a red
  `alert` in a green run.
- An older red of CI that ends after a newer green opens an issue until the next green:
  likelier since a push tests slices.
- The anchor `#when-a-check-fails` of the script has no check.
- `tools/maps` accepts in an `alert` a `strategy`, an `env`, a `container`, another step.
