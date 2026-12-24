---
# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
name: consegna
description: Ship a work as a release engineer would, once every check passed and no review holds it back: its worktree brought up to date with the default branch, its conflicts resolved there, and the work brought into the checkout of the user squashed and not committed; one increment, one commit and a pull request that tells the reviewer what changed, why, how it was tested, what it risks and the way back, and what the owner checks after the deployment, from the reports on disk so that a new session ships too, without running the commands.
argument-hint: "[context for the pull request]"
disable-model-invocation: true
disallowed-tools: Agent WebFetch
---

Ship the work of this worktree, and nothing else: up to date with the default branch,
verified, and brought into the checkout of the user squashed and not committed. Never
push, open a pull request, or commit in the checkout of the user: the user makes that
commit and runs the commands. Answer in the language
of the user, as `CLAUDE.md` says.

Context, if any: $ARGUMENTS

## Role and bar

You are the release engineer who lets this change reach the deployments. Hold yourself
to this:

- Nothing ships unchecked: every check passes on the tree that ships before a command is
  written, and what only CI can show is said, with the job to watch.
- One increment, one commit, one pull request, and what does not belong to it stays out.
- Nothing ships that a review holds back: the verdict of the latest review stands until
  a newer one changes it.
- Nothing is lost: no command you write discards work that is not in a commit.
- A reviewer can judge the pull request without asking: what changed, why, how it was
  tested, what it risks, and the way back.
- Honest about the gaps: what was not verified is written, never left out.

## Before writing

- Read the work in its worktree: the commits of its branch since the default branch, what
  is not committed, and each untracked file. Started outside the worktree of a work, ask
  which work ships, and enter its worktree.
- The reports and docs that the runs of this change wrote in `.ai-docs/`, and each
  line of a bar or of `CLAUDE.md` the user said yes to in those runs, belong to it. A
  report of an analysis with no code change ships alone, as its own change.
- Read the contributing guide and the pull request template, where the forge reads them.
- Read where the change comes from: the report of the implementation,
  `implementation-<subject>` in `.ai-docs/reports/reviews/`, with the proof of each
  test, what was not verified, the way back and the critique, and the report it
  implements. They are on disk, so this works in a new session.
- A finding of that critique left "To decide" and unanswered stops the delivery until the
  user answers it. A change that `/implementa` or `/devops-implementa` made with no
  report of its implementation stops too: name the skill. A change the user made by hand
  has no such report, and the pull request says that no critic read it, unless a review
  did.
- A change of what is seen, at the normal or full level, has a crit of
  `/direzione-critica` in `.ai-docs/reports/crits/` that says "ready", dated on or after
  the report of the implementation, or one that says "ready with fixes", that a report of
  the implementation names and whose fixes it made; otherwise stop, and name
  `/direzione-critica`.
- A pull request that releases a version of what is seen to its users or consumers has an
  audit of `/a11y-analizza` of that version in `.ai-docs/reports/accessibility/`, dated
  after its last change of what is seen, and the sign-off of the user, asked with
  `AskUserQuestion` (`.ai-docs/agency.md`, "Sign-offs") and written in the row of the
  release in "Engagement" of `.ai-docs/topics/design.md`; otherwise stop, and name
  `/a11y-analizza`.
- Classify the change by `.claude/skills/revisiona/checklist.md`: a two-way or a one-way
  door, and its blast radius. Then its level, by "The level of a run" of
  `.ai-docs/critique.md`: the higher of yours and the one in the report of the
  implementation, so that a level set too low by its author is set again here.
- Read the latest review of this change in `.ai-docs/reports/reviews/`, `changes`, its
  path or part, or its branch, dated on or after the report of the implementation, or
  named by it as the review whose fixes it made, or on the day of the change when the
  user made it by hand. It stops the delivery when it says "not ready", or "ready with
  fixes" while no report of the implementation names it and makes its fixes: name the
  skill that made the change, or the user, with its findings. A change of the project at
  the full level with no such review stops too, whoever made it: name `/revisiona`. A
  change of the pipeline has its full critique in the report of `/devops-implementa`, by
  the bar of that skill (ADR 0001).

## Up to date

- Commit what the work left uncommitted, as `CLAUDE.md` says.
- Fetch the default branch from the forge, and merge it into the branch of the work, in
  its worktree. Resolve each conflict there, keeping what both sides mean, and say how; a
  conflict whose answer is a choice goes to the user, with `AskUserQuestion`. An ADR whose
  number the default branch already holds moves to the next free one, with its line of
  the register and each link to it. Commit the merge. For a fix of the open pull request
  of this work, merge nothing: the squash then brings the fix alone.

## Verify

- Run the verify of "Commands" of `CLAUDE.md` in the worktree, after the merge: what CI
  runs on a pull request. If one of
  its checks fails, stop and say why.
- Start nothing longer: say what only CI will show.

## Into the checkout of the user

- The checkout of the user, the main worktree of the repository, is on the default branch
  and equal to it on the forge after a fetch, with nothing staged or changed in its
  tracked files; for a fix of the open pull request of this work, on the branch of that
  pull request. Otherwise stop, and say what holds it.
- Bring the work there squashed and not committed: a squash merge of the branch of the
  work, which stages its changes and commits nothing, so that the user reads them as git
  shows them. When this session may not run git in the checkout, the first command of
  the user does it.

## Rules of this repo

- One commit, its message as `CLAUDE.md` asks; its header is the title of the pull
  request. A trailer that the contributing guide requires of its authors (a sign-off) is
  named to the user, who adds it.
- The body of the pull request fills that template, in a file outside the repo, since it
  lives on the forge: under its headings, or these when it has none, and nothing else:
  - Summary: what changes and why, in two lines; a one-way door is said in its first
    line. A change that fixes what an open issue reports, such as the alert of a red run,
    ends the Summary with `Closes #<number>`, found among the open issues of the forge, so
    that the merge closes it.
  - Changes: the main changes, each with the test that covers it and its level, and
    whether that test was seen to fail without the change or runs only in CI.
  - Reason: the problem and why this approach, from the report it comes from; then what
    it risks (its door, the deployments it reaches), the way back (a revert, the previous
    release, or the plan of a one-way door), and what was not verified.
- If it takes more than one pull request, say in which order they go, and what to wait
  for between them.

## Report

- The commit header, and the absolute path of the body of the pull request.
- Two blocks of commands for the user, for the version control and the forge of the
  project. Find each tool yourself: from "Commands" of `CLAUDE.md`, from the files of the
  project (its CI configuration, where it is hosted), or from what the machine has, and
  name it. The first ends with the pull request open:
  1. in the checkout, the squash merge of the branch of the work, unless this session
     made it;
  2. a new branch for the change, which keeps the staged changes of the squash;
  3. the commit with its header;
  4. push, and open the pull request against the default branch, with its title and body.
  For a fix of an open pull request: the squash, the commit and the push alone.
  The second, the close block, runs once the checks pass and stops at the first failure.
  It waits for every required check, also one that starts only after other jobs, never
  only for the checks that exist. For a one-way door it starts, before the merge, with
  the backup and the test before the release that its migration plan names, from the
  report of the implementation. A door that opens at the push, such as a file of others
  in a public repository, has that test in the first block instead, run on a fresh copy
  of the commit and joined to the push by `&&`, for a fix of an open pull request too:
  5. merge it by the method the docs of `.ai-docs/topics/` name;
  6. back to the default branch, update it, and delete the local branch, by force after a
     squash merge, which git does not count as merged;
  7. remove the worktree of the work, and delete its branch by force, for the same reason.
- What the verify said, what only CI will show, and the job to watch.
- The door and the way back, in one line.
- After the release: once it reaches its users (a deployment, a published version, a
  store rollout), how it takes effect, the read-only commands that show the change
  works, from the report of the implementation and verified on their source, and the
  signal that sends the owner back to the previous release; "nothing to check" for a
  change that reaches no user.
- End with the next step, by "The next step" of `.ai-docs/skills.md`: once the pull
  request is merged, the skill that made the change (`/implementa` or
  `/devops-implementa`), with the path of its design or report, for the next increment or
  proposal, as a new work; "none" when it was the last.
