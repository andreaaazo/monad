<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Alerts

How a red workflow reaches the owner, and how its issue closes: a part of
`claude_docs/topics/ci.md`.

## The job alert

- Each workflow that runs on `main` or a schedule has a job `alert`, for a green or red
  run, never one cancelled or skipped; `tools/maps` compares it whole, but its name, image
  and versions, and wants a `concurrency` of its workflow that cancels no push.
- A job past its `timeout-minutes` is red: its result is `cancelled`, while `failure()` and
  `cancelled()`, of the run, are false (seen in CI and in `xiaolai/vmark`).
- In CI it runs only on a push to `main` or a bot's pull request: a person sees their own red.
- GitHub notifies only who started a run, or last changed a schedule
  (`notifications-for-workflow-runs.md` of `github/docs`), so nobody for a bot.

## The issue

- The job runs `../scripts/ci/alert`: one issue with the label `red` for each workflow and
  branch or pull request, `<workflow> is red on <place>`, commented at each later red while open.
- Both name the jobs that failed, also one that turned nothing red (ADR 0058).
- The script lists the issues by label and author, so never one of a person;
  by REST, since `gh issue list` reads a late index.

## The merges it names

On a red gate of `main`, from the checks of the last 50 merges and their pull requests (ADR
0131):

- The merges the run covers: since the last green gate with `Speed judged`.
- For each other job, the merges since it last passed that changed it, the first one first:
  a pull request says it in the name of its job, `VM (slices) (true, boot)`.
- "Not known", with every merge named, when one says nothing (always for the ISO and the
  benchmarks), changes over 100 files, or what runs the test (`runs_the_tests`, by hand).
- A test passed only where it ran, never under `(false, …)`; also in the pull request, with
  the same tree.
- No merge changed it: each test that its log names, `<test>: failed` or a Go test of its
  build, is intermittent, but one `slice --room` refuses, told in its words. With none:
  build, runner or network.
- What GitHub hides, or shows after 60 seconds, is not known.

An intermittent test has one issue, `<test> is intermittent`, for every job: each red run
comments its date, link and why. Only the pull request of its cure closes it; a later
failure opens it again. No issue names a skill (the user decided; `test_alert.py`).

## How it closes

- A green run closes the issue of its workflow and place, and names itself there (ADR
  0115). Green is `success` for each job that `alert` needs: `Speed judged` too, skipped when
  a speed is not judged, or past the common limits (ADRs 0153, 0160).
- Not when the issue names a higher run id: an older commit can end green after a
  newer red. So a red names merges, never another run.
- Each run also closes the issues of pull requests no longer open.
- The pull request of the fix may close it first (the user decided); a later red opens a
  new issue.
- When GitHub refuses, `alert` is red and logs the command.
- In CI and monadOS `alert` has `continue-on-error`: an issue left open must not hold `stable`.

## The token

- The job writes with the `GITHUB_TOKEN`, `actions: read` and `issues: write`
  (`claude_docs/topics/ci.md`).
- In CI the job runs as the pull request defines it, and checks out `main` for its script.
  A pull request that changes the job is bound: one from a fork gets no write
  token (`forked-write-permission.md` of `github/docs`), and only the owner, `monad-deps`
  and `monad-bench` write another branch (`claude_docs/topics/ci/github.md`).

## Order

- In CI each push has its own concurrency group, so `alert` has one for each ref, with
  `queue: max`: without it two reds open two issues, or GitHub drops one waiting (`actions-group-concurrency.md` of `github/docs`).

## Open points

- Not yet seen on GitHub: a red that names its merges, whose token must read the checks of a
  pull request; two red pushes in a row; a red `alert` in a green run; one for a job
  past its time with no gate.
- CI and monadOS red on one test in the same second open two issues.
- Intermittent tests of pull requests are not counted: 5 of 11 since 24 December.
- The anchor `#when-a-check-fails` of the script has no check.
- An older red, ending after a newer green, opens an issue until the next.
- Two hanging installs read the same.
- `<name>: failed` in an error is taken for a test.
