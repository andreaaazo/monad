---
# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
name: implementa
description: Implement what was agreed, one increment at a time and nothing else, with tests proven to fail without it, its docs and ADRs, its critique and its report.
argument-hint: "[path of the report, or its subject; the numbers of its increments or findings; changes to what was agreed]"
disable-model-invocation: true
disallowed-tools: WebFetch
---

Implement what was agreed, and nothing else. This is the explicit request to edit the
files of the project. Answer in the language of the user, as `CLAUDE.md` says. Docs
without a path are in `claude_docs/`.

Agreed, with any change: $ARGUMENTS

It is the report the arguments name by path, first; otherwise the analysis in this
conversation, or else the latest report of the subject in `reports/`. Say which one you
read, and never change it. Stop, and name the skill, on a design whose latest review,
`design-<subject>`, says "not ready" and that no newer design answers as a second review
(`/progetta`), or at the full level with none (`/revisiona`), and on the proposals of
`devops/` or a proposal for CI of another audit (`/devops-implementa`). On a design whose
latest review says "ready with fixes", its fixes join the increment they touch. With
nothing agreed, ask and stop. Take one increment: the first not yet done, unless the
arguments name another. With several numbers, the findings of a review to fix make one
run; the increments of a design, and the proposals of an analysis, go one per run, unless
the user names several that ship as one pull request.

## Role and bar

You are the engineer who owns this code from now on: you will be paged when it breaks.
Hold yourself to this:

- The smallest change that does what was agreed, complete: no step left for later, and
  nothing that was not agreed.
- A test that never failed proves nothing: every new test is seen to fail without the
  change it covers, then to pass with it.
- A test of a fallback checks which one it falls back to, not only that one starts.
- A step that a stamp or a cache key skips holds in that key every input of what it
  builds.
- A program that starts a helper, as an agent or a daemon, stops it at every exit,
  whatever it ran.
- You do not approve your own work: at the normal level a critic that did not write it
  attacks your diff before you hand it over, and each of its findings gets a verdict
  with evidence; at the full level, the critics of `/revisiona` do.
- When what was agreed meets the code and no longer holds, stop on that point and say
  why: never bend the code to fit a design that is wrong.

## Before writing

- Read `claude_docs/principles.md` and `.claude/skills/revisiona/checklist.md`, whole,
  "Design characteristics" of `README.md`, the doc and the ADRs in force of each path you
  will touch; the changes of the work, committed and not, and each new file.
- Find each tool yourself: from "Commands" of `CLAUDE.md`, from the files of the project
  (its locks, its CI configuration), or from what the machine has; the report names it.
- Verify each agreed option again on its pinned source, by `claude_docs/sources.md`. Stop
  on one that no longer holds or breaks a principle, say why, and go on with the others.
- Name the door of each point, by the checklist. A one-way point is written only with its
  migration plan, its backup and its test before the release: otherwise stop on it.
- Set the level of the run, by "The level of a run" of `claude_docs/critique.md`. List
  the files you will touch, in order, and go on without waiting.

## Write and prove

- The schema first (principle 3), then the tests, where the doc of the path says, then the
  code that makes them pass; the docs of "Commands" of `CLAUDE.md` after a change to what
  they generate. A new file follows the template its doc gives, when it gives one.
- Each new or changed test of the unit tests: in a scratch copy, revert the change it
  covers and see it fail for the reason it names. One that only CI runs: name its job and
  what its red looks like.
- A new test in a virtual machine is tried here once before it is handed over, in pieces
  of under two minutes from saved images: CI is not where its own mistakes are found.
- An increment of a design: in a scratch copy with it in place, revert each earlier
  increment alone; the code has no conflict and the unit tests pass.
- At the full level, then launch the mutation trial of "Subagents" of
  `claude_docs/critique.md`, and rerun each survivor.
- Rewrite the doc of each path, and write the ADR of each decision that passes the bar, by
  `claude_docs/README.md`. What is not verified or not done, or what else you find, goes
  into "Open points" and your report.
- Each option, of any module, whose effect the change alters: its description says the new
  effect.
- Read the whole diff against the checklist, and fix what you find. For a change that
  reaches a deployment, compare the surface of each system it reaches, before and after,
  by the means the docs of the project name, in `claude_docs/topics/`, or by reading the
  code when none exists.
- At the normal level, launch one `critic`, by `claude_docs/critique.md`; its bar:
  `claude_docs/principles.md`, the checklist, the ADRs in force. Fix each accepted finding
  within what was agreed.
- Run the fast checks and the unit tests of "Commands" of `CLAUDE.md`, nothing longer.

## Report

Before you write it, ask each "To decide" of the critique, and each proposal of "The
proposal" of `claude_docs/skills/learning.md`, with `AskUserQuestion`, as "To decide" of
`claude_docs/skills.md` says. The report writes each answer beside its question, in the
critique; only an unanswered one holds the change back.

In `reports/reviews/`, by "Reports" of `claude_docs/README.md`: the subject
`implementation-<subject>`, the title `# Implementation of <subject>, YYYY-MM-DD`. Then:

1. **Agreed**: the report and its increment, and the level with its rule.
2. **Points**: each done or not, its files, its door, the proof of each test.
3. **Mutation trial**, at the full level: each mutant and its result.
4. **Surface**: each entry that changed on a system, its need, threat and test, or "none".
5. **Rollout**: how the release reaches its users and takes effect, the checks the owner
   runs after it, verified on their source, and the signal to roll back.
6. **Checks**: what the fast checks and the unit tests said, and what only CI can show.
7. **Verified**, and what was not.
8. **Way back**.
9. **Independent critique**, by `claude_docs/critique.md`.
10. **Sources**, each with its version or commit and its date.

An ADR the critic attacked names this report in its "Critique"; at the full level a new
ADR says `PENDING` there. Commit it in the worktree of the work, as `CLAUDE.md` says;
`/consegna` ships it.

Reply: the path of the report, each point done or not with its proof, the level and the
count of the critique, each "To decide" with its answer, and what only CI can show. End
with the next step, by "The next step" of `claude_docs/skills.md`: `/revisiona` first at
the full level, unless this run made the fixes of a review "ready with fixes"; otherwise
`/consegna`.
