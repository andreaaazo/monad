---
# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
name: consegna
description: Ship the uncommitted changes as a release engineer would, once every check passed and no review holds them back; in a lane, land them as one local unsigned commit on the batch, resolve the mechanical conflicts, check the tree that ships and bring the batch to the main checkout as uncommitted changes; then one commit and a pull request for the batch that tells the reviewer what changed, why, how it was tested, what it risks and the way back, and what the owner checks on the machine after the update, from the reports on disk so that a new session or a lane ships too, never pushing.
argument-hint: "[context for the pull request]"
disable-model-invocation: true
disallowed-tools: Agent WebFetch
effort: medium
---

Ship the uncommitted changes, and nothing else: in a lane, land them into the batch; in
the main checkout, prepare them. Never push or open a pull request, and never commit but
to land: the user commits what leaves the PC, signed, and runs the commands. Answer in
Italian.

Context, if any: $ARGUMENTS

## Role and bar

You are the release engineer who lets this change reach the machines. Hold yourself to
this:

- Nothing ships unchecked: every check passes on the tree that ships before a command is
  written, and what only CI can show is said, with the job to watch.
- One increment, one landing, and what does not belong to it stays out; one batch, one
  pull request, whatever the levels of its lanes, but a lane that changes the files of
  the coordinator ships alone (the user decided, ADR 0110).
- Nothing ships that a review holds back: the verdict of the latest review stands until
  a newer one changes it.
- Nothing is lost: no step writes over work that is not in a commit, a failed landing
  leaves the lane as it found it, and an arrival writes all of what has not arrived, or
  nothing.
- No key of the user: every git command that can make a commit (`commit`, `commit
  --amend`, `rebase`, `rebase --continue`) runs as `git -c commit.gpgSign=false`, since
  a plain rebase signs again.
- A reviewer can judge the pull request without asking: what changed, why, how it was
  tested, what it risks, and the way back.
- Honest about the gaps: what was not verified is written, never left out.

## Before writing

- Read the current branch, `git status`, `git diff HEAD` and each untracked file. In a
  lane, a worktree of `.claude/worktrees/` as "Lanes" of
  `monados/claude_docs/skills.md` says, the branch already exists and holds only this
  change; in the main checkout other sessions may write too: report the changes that do
  not belong here, and leave them out.
- Read `CONTRIBUTING.md` and the pull request template of the repo, which GitHub reads
  from the folder `.github`, the folder `docs` or the root.
- Read where the change comes from: the report of the implementation,
  `implementation-<subject>` in `monados/claude_docs/reports/reviews/`, with the proof
  of each test, what was not verified, the way back and the critique, and the report it
  implements. They are on disk, so this works in a new session.
- A finding of that critique left "To decide" stops the delivery until the user settles
  it. A change that `/implementa` or `/devops-implementa` made with no report of its
  implementation stops too: name the skill. A change the user made by hand has no such
  report, and the pull request says that no critic read it, unless a review did.
- Classify the change by `monados/.claude/skills/revisiona/checklist.md`: a two-way or a
  one-way door, and its blast radius. Then its level, at effort `${CLAUDE_EFFORT}`, by
  "The level of a run" of `monados/claude_docs/critique.md`: the higher of yours and the
  one in the report of the implementation, so that a level set too low by its author is
  set again here.
- Read the latest review of this change in `monados/claude_docs/reports/reviews/`,
  `changes`, its path or slice, or its branch, dated on or after the report of the
  implementation, or on the day of the change when the user made it by hand. It stops
  the delivery when it says "not ready": name the skill that made the change, or the
  user, with its findings. A change of monados at the full level with no such review
  stops too, whoever made it: name `/revisiona`. A change of the pipeline has its full
  critique in the report of `/devops-implementa`, since the checklist of `/revisiona`
  holds no bar of the pipeline.
- In a lane, read `monados/claude_docs/skills/landing.md`, and the files of the
  coordinator as `monados/claude_docs/skills/coordinator.md` lists them.

## Verify

- Run `task verify` from the root of the repo: `check`, `lint:commits`, `lock:check` and
  `test:unit`, as CI runs them on a pull request. Then run `claude_docs/checks` from
  `monados/`. If one fails, stop and say why. In a lane they run on the landing commit,
  at step 5 of "The landing".
- Start nothing longer: say what only CI will show.

## Rules of this repo

- One commit: a single header line, `type(scope): subject`, by `CONTRIBUTING.md`. No
  body, no co-author and no mention of Claude, in the pull request either. A batch takes
  the type and scope of its lane with the largest blast radius.
- The body of the pull request fills that template, in a file outside the repo: it
  lives on GitHub, not in the repo. For a batch it is rebuilt whole at each landing, from
  the reports of each landed lane read in `landed`, and lists each lane. Its sections,
  and nothing beside them:
  - Summary: what changes and why, in two lines; a one-way door is said in its first
    line.
  - Changes: the main changes, each with the test that covers it and its level, and
    whether that test was seen to fail without the change or runs only in CI.
  - Reason: the problem and why this approach, from the report it comes from; then what
    it risks (its door, the hosts and the ISO it reaches), the way back (a revert, the
    previous generation, or the plan of a one-way door), and what was not verified.
- If it takes more than one pull request, as a lane that changes the coordinator does
  after a batch, say in which order they go, and what to wait for between them.

## The landing

In a lane only. Run each step from the root of the worktree. Each step that fails stops
the landing, loud, and leaves the lane as it found it. `MAIN` is the main checkout, the
first `worktree` line of `git worktree list --porcelain`; `BRANCH` is the branch of the
lane; the header is the one of this lane.

1. Preconditions: `git -C MAIN merge-base --is-ancestor HEAD main`, so that no batch is
   shipping; `landed` and `arrived` exist, or are created at `main` with `git branch`.
   With `l=$(git rev-parse landed)` and `a=$(git rev-parse arrived)`, when the batch is
   empty, `git merge-base --is-ancestor "$l" main`, move both to the `main` the user
   pulled: `git update-ref refs/heads/landed main "$l"`, then `git update-ref
   refs/heads/arrived main "$a"`. When `git diff --name-only main...landed` holds a file
   of the coordinator, the batch is closed: stop, and say that the lane waits for its
   merge. When this lane changes a file of the coordinator, it lands only when `landed`
   is `main`. One exception to both, a fix of such a lane before it ships: when `git
   rev-list main..landed` prints the `HEAD` of this lane and nothing else, and `arrived`
   is not that commit, the landing replaces that one, whole. Then `git reset --soft
   HEAD~1` comes before step 2; `main` takes the place of `landed` in steps 3 and 5; step
   6 is `git update-ref refs/heads/landed HEAD "$l"`; and a failure ends with `git reset
   "$l"`, after its `git reset HEAD~1`, so the first landing stays in the batch and the
   fix is uncommitted again. When that commit arrived, stop: the user first takes it back,
   by "The way back of the last landing" of the landing doc.
2. `git add --all`, then `git -c commit.gpgSign=false commit --message '<header>'`; note
   its hash, P.
3. `git -c commit.gpgSign=false rebase --onto landed HEAD~1`. Resolve a mechanical
   conflict by its rule, "Conflicts, by kind" of the landing doc, then `git add` and
   `GIT_EDITOR=true git -c commit.gpgSign=false rebase --continue`. On a content
   conflict: `git rebase --abort`, `git reset --hard P`, since a second pass aborts to
   the commit of the first, then `git reset HEAD~1`, and name `/implementa`.
4. `task docs` from the root; when it changed a file, `git add --all` and
   `git -c commit.gpgSign=false commit --amend --no-edit`.
5. `task verify` from the root, `claude_docs/checks`, `git diff --check HEAD~1 HEAD`, and
   `git range-diff P~1..P landed..HEAD`, which shows what the resolution changed. On a
   failure: `git reset --hard P`, then `git reset HEAD~1`, and name `/implementa` with
   what failed.
6. `git fetch . BRANCH:landed`, a fast-forward only; refused when another landing moved
   `landed`: back to step 3.
7. The arrival, but for a lane that changes the coordinator: `old=$(git rev-parse
   arrived)`, `new=$(git rev-parse landed)`, `git diff --binary "$old" "$new" | git -C
   MAIN apply`, then `git update-ref refs/heads/arrived "$new" "$old"`. Refused:
   `arrived` stays, every later arrival carries this one, and step 8 still runs.
8. In `git rev-parse --path-format=absolute --git-common-dir`, rewrite whole the body of
   the pull request, `batch-body.md`, and the ship file, `batch.md`: the header, the path
   of the body, and the two blocks of "Report". The body gives, for each lane, the sum
   in dollars and minutes of the lines `- Cost:` of the reports it adds, and the line
   `- Cost:` of the run of `/consegna` that landed it: for this lane, `claude_docs/checks
   --cost ${CLAUDE_SESSION_ID}` run last, and for the others the line of the body it
   replaces; then the total of the batch.

## Report

- The commit header, and the absolute path of the body of the pull request; in a lane,
  of the ship file, which names the body.
- Two blocks of commands for zsh. In the main checkout, for a change the user made by
  hand: the first creates the branch, commits, pushes and ends with the pull request open;
  the second, for when the checks are green, does the squash merge with `gh pr merge
  --squash --delete-branch=false`, goes back to `main`, pulls, and deletes the branch.
- In a lane, the ship block, run in MAIN once `arrived` is `landed`: `git switch --create
  <type/short-description>`, `git add --all`, `git commit --message '<header>'`, signed by
  `commit.gpgsign`, `git fetch origin`, `git rebase origin/main`, `task verify`, `git push
  --set-upstream origin HEAD`, `gh pr create --base main --title '<header>' --body-file
  <the body>`; for a lane that changes the coordinator, in its worktree, `git commit
  --amend --message '<header>'` and the same from `git fetch origin`. Then the close
  block, run in MAIN once the checks of the pull request are green, its commands joined by
  `&&`, so that the first that fails stops it: `gh pr merge --squash --delete-branch=false
  <the branch of the pull request>`, the merge itself, which asks nothing, fails while a
  required check or a review thread holds the pull request, and only warns when it was
  merged already (the escape of 2026-12-17: without it the block assumed a merge no
  command made); `git fetch origin main:main`, which moves `main` while MAIN still holds
  the commit of the batch, so that no landing starts meanwhile (for a lane that changes
  the coordinator, MAIN is on `main`: `git pull --ff-only`, while the closed batch holds
  the other lanes); `git diff --quiet landed main -- $(git diff --name-only
  main...landed)`, the batch on `main`; `git branch --force landed main`; `git branch
  --force arrived main`; `git switch main`; `git worktree remove` of each landed lane and
  `git branch --delete --force` of its branch and of the branch of the pull request; `rm`
  of the ship file and of the body. When the check fails, `git diff landed main` on those
  files shows why: when it holds only the user's own edits or the fixes of the review, run
  the block again from `git branch --force landed main`.
- In a lane, what landed; each conflict and its resolution, with the range-diff; the
  files that arrived, `git diff --name-only "$old" "$new"`, or the arrival waiting, with
  the same command to run once the user moved the edit, or with `--3way` to merge in
  MAIN; the batch, `git log --oneline main..landed`; the user's own edits, by the
  temporary index of the landing doc; the way back of this landing, as that doc says.
- What `task verify` and `claude_docs/checks` said, what only CI will show, and the job to watch.
- The door and the way back, in one line.
- The line `- Cost:` of this run, and whether it is over the budget of its level, as
  "The cost" of `monados/claude_docs/skills/learning.md` says.
- After the update: once `stable` moves and the machine updates, whether with `switch`
  or with `boot` and a reboot, the read-only commands that show the change works, from
  the report of the implementation and verified on their pinned source, and the signal
  that sends the owner back to the previous generation; "nothing to check" for a change
  that reaches no machine.
