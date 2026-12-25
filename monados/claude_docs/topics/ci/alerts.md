<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Alerts

How a red workflow reaches the owner. A part of `claude_docs/topics/ci.md`.

## The job alert

- Each workflow that runs on `main` or a schedule has a job `alert`, for when one it
  needs failed and the run was not cancelled; `tools/maps` compares its `if`.
- In CI it runs only on a push to `main` or on a pull request whose author is a bot
  (`user.type == 'Bot'`): a person sees the red of their own pull request.
- Why: GitHub notifies only who started a run, or who created or last changed a schedule
  (`notifications-for-workflow-runs.md` of `github/docs`), so nobody for a run of a bot,
  and a red after its merge would stop `stable` unseen.
- Rejected: a push notification through an action of others, which needs a secret and a
  third party; the step inside the gate job, which would set up at every run; the `gh` of
  the runner, which moves with the image.

## The issue

- The job runs `../scripts/ci/alert`: one issue with the label `red` for each workflow and
  branch or pull request, titled `<workflow> is red on <place>`, opened at the first red
  and commented at each one after, while it is open.
- The issue and each comment name the jobs that failed, also the gate and a Propose the
  result that turned nothing red, or say that GitHub listed none (ADR 0058).
- The issue links to "When a Check Fails" of `../CONTRIBUTING.md`, a row for each job.
- The pull request of the fix closes it, with `Closes #<number>` in its body (the user
  decided), since GitHub closes a linked issue at the merge into the default branch
  (`linking-a-pull-request-to-an-issue.md` of `github/docs`).
- With no such line the owner closes it: the script never does, and looks only among the
  open issues, so a red after that opens a new one.
- The script uses the `gh` pinned in the root `mise.toml`, so Renovate relocks the root
  too (`claude_docs/topics/ci/renovate.md`).
- The label `red` must exist on GitHub, or the job fails and says so;
  `../.github/settings.json` records it.
- The setup runs with `modules: false` and `nix: false`, so a tool of a module that cannot
  be installed, the red it may report, does not stop it too.

## The token

- The job writes with the `GITHUB_TOKEN`, `actions: read` and `issues: write`, compared by
  `tools/maps`, one of two exceptions to one App for each job that writes
  (`claude_docs/topics/ci.md`): an environment that only `main` may use is out of reach of
  a pull request.
- On a pull request GitHub runs the workflow of its merge commit
  (`events-that-trigger-workflows.md` of `github/docs`), so in CI the job `alert`, as the
  pull request defines it, runs with that token.
- It checks out `main` first, so a pull request that leaves the job as it is runs the
  setup and `../scripts/ci/alert` of `main`, none of its own scripts.
- That checkout, and the `if` that runs the job only for a bot, bound no one: the pull
  request can change both. Two things bound who reaches the token.
- A pull request from a fork gets no write token, whatever the job asks
  (`forked-write-permission.md` of `github/docs`; this repository is public).
- Only the owner, `monad-deps` and `monad-bench` write a branch other than `main` and
  `stable`, by the ruleset `side-branches` (`claude_docs/topics/ci/github.md`).

## Order

- In CI each push has a concurrency group of its own, and `../scripts/ci/alert` lists the
  open issues before it opens one, with no lock: two red pushes would open two issues.
- So the `alert` of `ci.yml` has a group of its own,
  `${{ github.workflow }}-alert-${{ github.ref }}`, with `cancel-in-progress: false` and
  `queue: max`; `tools/maps` fails when it is anything else.
- Without `queue`, GitHub cancels an older job that waits in a group, which would drop a
  red; with `max`, up to 100 wait in line (`actions-group-concurrency.md` of
  `github/docs`). A group that named `github.run_id` would serialize nothing.
- The other workflows run one at a time already, by the group of the whole workflow;
  Labels and Renovate with `queue: max`, so that no run of a burst of merges is dropped
  (`claude_docs/topics/ci.md`, "Labels").
- The gate of each workflow needs every job of it but `alert`, which needs the gate; a
  workflow without a gate has its `alert` need every other job. `tools/maps` checks both.

## Open points

- Not yet seen on GitHub: an `alert` of Renovate, Settings, monadOS Release Token or
  Labels, nor two red pushes in a row on the group of the `alert` of CI.
- The link of each issue to the table of failures has no check: the anchor
  `#when-a-check-fails` of `../scripts/ci/alert`, changed or dropped, breaks it in
  silence; a renamed heading fails `tools/maps`.
