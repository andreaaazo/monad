<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Alerts

In line with: e07aa6a

How a red workflow reaches the owner. A part of `claude_docs/topics/ci.md`.

## The job `alert`

- Every workflow that runs on `main` or on a schedule ends with a job `alert` (ADR 0070,
  and I8 of ADR 0101): after the gate in `ci.yml` and `monados.yml`, after every other job
  in monadOS Release, Renovate and Settings. It runs when a job it needs failed and the
  run was not cancelled; in CI only on a push to `main` or on a pull request whose author
  is a bot (`user.type == 'Bot'`). A person sees the red of their own pull request. GitHub
  notifies only who started a run, or who created a schedule or last changed or enabled
  it, as that user's settings ask (`notifications-for-workflow-runs.md` of `github/docs`
  at `25d85ce313f1`): nobody, for a run that a bot started.
- It runs the root `scripts/ci/alert`, set up with `modules: false` so that a tool of a
  module that cannot be installed does not stop it: one issue with the label `red` for
  each workflow and branch or pull request, opened at the first red and commented at each
  one after, while it is open. The issue links to "When a Check Fails" of
  `CONTRIBUTING.md`, which has a row for each job. The owner closes it once the workflow
  is green; nothing closes it by itself.
- The job writes with the `GITHUB_TOKEN` and `issues: write`, the one exception to ADR
  0027 with the job ISO of monadOS (see `claude_docs/topics/release.md`): an environment
  that only `main` may use is out of reach of a pull request. On a pull request GitHub
  runs the workflow of its merge commit, "in the context of the merge commit"
  (`events-that-trigger-workflows.md` of `github/docs` at `dc428f9a2c66`, the event
  `pull_request_target`), so in CI the job `alert`, as the pull request defines it, and
  the actions it pins run with that token. It checks out `main` first, so a pull request
  that leaves the job as it is runs none of its own scripts with the token: the setup
  action and the root `scripts/ci/alert` are those of `main`. That checkout, and the
  `if` that runs the job on a pull request only for a bot, bound no one else: both are
  part of the file that the pull request can change. Two things bound who reaches the
  token. A pull request from a fork gets no write token, whatever the job asks
  ("typically you can't grant write access", `forked-write-permission.md` of
  `github/docs` at `dc428f9a2c66`; its exception is for the forks of a private
  repository, and this one is public in `.github/settings.json`). And only the owner,
  `monad-deps` and `monad-bench` write a branch other than `main` and `stable`, by the
  ruleset `side-branches` (ADR 0105).
- In CI a push runs in a concurrency group of its own commit, so two red pushes would run
  their alerts at once, and the root `scripts/ci/alert` lists the open issues before it
  opens one, with no lock: two issues for one red. So the job `alert` of `ci.yml` has a
  group of its own, for the workflow and the ref, with `cancel-in-progress: false` and
  `queue: max`: without `queue`, GitHub keeps one job waiting in a group and cancels an
  older one that waits, which would drop a red; with `max`, up to 100 wait in line
  (`actions-group-concurrency.md` of `github/docs` at `dc428f9a2c66`), as the jobs that
  propose a benchmark do. actionlint 1.7.12 does not know `queue` yet, so its
  configuration leaves the key out for `ci.yml` too. The other workflows run one at a
  time already, by the group of the whole workflow. `tools/maps` fails when that group
  is gone, cancels, does not queue, or is anything but
  `${{ github.workflow }}-alert-${{ github.ref }}`, the workflow and the ref that the
  title of the issue names: a group that also named `github.run_id` would be new at
  each run, and serialize nothing.
- The gate of each workflow needs every job of it but `alert`, which needs the gate; a
  workflow without a gate has its `alert` need every other job. `tools/maps` checks both
  (ADR 0101).
- Renovate runs every hour, so while it stays red its issue gets a comment every hour.
- Tried with a `gh` and a `mise` that only print their arguments: the title, the comment
  on an open issue, and the new issue. Not tried on GitHub.

## Open points

- Not yet seen on GitHub: an `alert` of monadOS Release, Renovate or Settings, nor two
  red pushes in a row with the group of the `alert` of CI.
- The link of each `alert` to the table of failures (I8 of ADR 0101) has no check: the
  anchor `#when-a-check-fails` of the root `scripts/ci/alert`, changed or dropped, breaks
  it silently; a renamed heading fails `tools/maps`, whose rule of the rows reads it.
