<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Alerts

How a red workflow reaches the owner. A part of `claude_docs/topics/ci.md`.

## The job alert

- Every workflow that runs on `main` or on a schedule ends with a job `alert`: after the
  gate in `ci.yml` and `monados.yml`, after every other job in monadOS Release, monadOS
  Release Token, Renovate and Settings. It runs when a job it needs failed and the run was
  not cancelled; in CI only on a push to `main` or on a pull request whose author is a bot
  (`user.type == 'Bot'`). A person sees the red of their own pull request.
- Why: GitHub notifies only who started a run, or who created a schedule or last changed
  or enabled it, as that user's settings ask (`notifications-for-workflow-runs.md` of
  `github/docs` at `25d85ce313f1`, read on 2026-12-16): nobody, for a run that a bot
  started. Before it, a pull request of Renovate stayed red for 19 hours with nobody told,
  and a monadOS red after a merge of a bot stops `stable` without a sound, security fixes
  included.
- Rejected: a push notification (ntfy, email) through an action of others, which needs a
  secret and a third party, and ntfy on the homelab does not exist yet; the step inside
  the gate job, which would check out and set up at every run; the `gh` of the runner,
  which moves with the image, not with a lock.

## The issue

- The job runs `../scripts/ci/alert`: one issue with the label `red` for each workflow and
  branch or pull request, titled `<workflow> is red on <place>`, opened at the first red
  and commented at each one after, while it is open. The issue links to "When a Check
  Fails" of `../CONTRIBUTING.md`, which has a row for each job.
- The pull request of the fix closes it, with `Closes #<number>` in its body (the user
  decided): GitHub closes a linked issue when the pull request is merged into the default
  branch (`linking-a-pull-request-to-an-issue.md` of `github/docs` at `ec65af578012`, read
  on 2026-12-19). With no such line the owner closes it, since the script never does. A
  red after that opens a new issue, because the script looks only among the open ones.
- The script uses the `gh` pinned in the root `mise.toml`, so Renovate relocks the root
  too (`claude_docs/topics/ci/renovate.md`). The label `red` must exist on GitHub, or the
  job fails and says so; `../.github/settings.json` records it.
- The setup runs with `modules: false` and `nix: false`, so a tool of a module that cannot
  be installed, the red it may report, does not stop it too.
- Seen on GitHub: issue #102, "CI is red on pull request #79", opened on 2026-12-17 by the
  `alert` of CI on the pull request of `monad-deps`, with 3 comments by 2026-12-18; #124,
  "monadOS Release is red on main", 14 seconds after its job failed, and #125, "monadOS is
  red on main", both on 2026-12-19.

## The token

- The job writes with the `GITHUB_TOKEN` and `issues: write`, one of the three exceptions
  to one App for each job that writes (`claude_docs/topics/ci.md`): an environment that
  only `main` may use is out of reach of a pull request.
- On a pull request GitHub runs the workflow of its merge commit, "in the context of the
  merge commit" (`events-that-trigger-workflows.md` of `github/docs` at `dc428f9a2c66`,
  read on 2026-12-16), so in CI the job `alert`, as the pull request defines it, and the
  actions it pins run with that token. It checks out `main` first, so a pull request that
  leaves the job as it is runs none of its own scripts with the token: the setup and
  `../scripts/ci/alert` are those of `main`.
- That checkout, and the `if` that runs the job on a pull request only for a bot, bound no
  one else: both are part of the file that the pull request can change. Two things bound
  who reaches the token. A pull request from a fork gets no write token, whatever the job
  asks ("typically you can't grant write access", `forked-write-permission.md` of
  `github/docs` at `dc428f9a2c66`; its exception is for the forks of a private
  repository, and this one is public). And only the owner, `monad-deps` and `monad-bench`
  write a branch other than `main` and `stable`, by the ruleset `side-branches`
  (`claude_docs/topics/ci/github.md`).

## Order

- In CI a push runs in a concurrency group of its own commit, so two red pushes would run
  their alerts at once, and `../scripts/ci/alert` lists the open issues before it opens
  one, with no lock: two issues for one red. So the `alert` of `ci.yml` has a group of its
  own, `${{ github.workflow }}-alert-${{ github.ref }}`, the workflow and the ref that the
  title of the issue names, with `cancel-in-progress: false` and `queue: max`. Without
  `queue`, GitHub keeps one job waiting in a group and cancels an older one that waits,
  which would drop a red; with `max`, up to 100 wait in line
  (`actions-group-concurrency.md` of `github/docs` at `dc428f9a2c66`, read on
  2026-12-16). A group that also named `github.run_id` would be new at each run, and
  serialize nothing. `tools/maps` fails when that group is gone, cancels, does not queue,
  or is anything else.
- The other workflows run one at a time already, by the group of the whole workflow;
  Labels with `queue: max`, so that no run of a burst of merges is dropped
  (`claude_docs/topics/ci.md`, "Labels").
- The gate of each workflow needs every job of it but `alert`, which needs the gate; a
  workflow without a gate has its `alert` need every other job. `tools/maps` checks both.
- While Renovate stays red, its issue gets a comment at each run
  (`claude_docs/topics/ci/renovate.md`).

## Open points

- Not yet seen on GitHub: an `alert` of Renovate, Settings, monadOS Release Token or
  Labels, nor two red pushes in a row on the group of the `alert` of CI.
- The link of each issue to the table of failures has no check: the anchor
  `#when-a-check-fails` of `../scripts/ci/alert`, changed or dropped, breaks it in
  silence; a renamed heading fails `tools/maps`, whose rule of the rows reads it.
