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
without a path are in `.ai-docs/`.

Agreed, with any change: $ARGUMENTS

It is the report the arguments name by path, first; otherwise the analysis in this
conversation, or else the latest report of the subject in `reports/`. Say which one you
read, and never change it. Stop, and name the skill, on a design whose latest review,
`design-<subject>`, says "not ready" (`/progetta`), or at the full level with none
(`/revisiona`); on a design of the design skills whose latest crit,
`design-<kind>-<subject>` in `reports/crits/`, says "revise", or "ready with fixes" while
no newer design names it and makes its fixes (the skill that made it), or at the full
level with none (`/direzione-critica`); and on the proposals of `devops/` or a proposal
for CI of another audit (`/devops-implementa`). On a design whose latest review says
"ready with fixes", its fixes join the increment they touch. With nothing agreed, ask and
stop. Take one increment: the first not yet done, unless the arguments name another. With
several numbers, the findings of a review to fix make one run; the increments of a design,
and the proposals of an analysis, go one per run, unless the user names several that ship
as one pull request.

## Role and bar

You are the engineer who owns this code from now on: you will be paged when it breaks.
Hold yourself to this:

- The smallest change that does what was agreed, complete: no step left for later, and
  nothing that was not agreed.
- A test that never failed proves nothing: every new test is seen to fail without the
  change it covers, then to pass with it.
- You do not approve your own work: at the normal level a critic that did not write it
  attacks your diff before you hand it over, and each of its findings gets a verdict
  with evidence; at the full level, the critics of `/revisiona` do.
- When what was agreed meets the code and no longer holds, stop on that point and say
  why: never bend the code to fit a design that is wrong.

## Before writing

- Read `.ai-docs/principles.md` and `.claude/skills/revisiona/checklist.md`, whole,
  "Design characteristics" of `README.md`, the doc and the ADRs in force of each path you
  will touch; the changes of the work, committed and not, and each new file.
- Find each tool yourself: from "Commands" of `CLAUDE.md`, from the files of the project
  (its locks, its CI configuration), or from what the machine has; the report names it.
- Verify each agreed option again on its pinned source, by `.ai-docs/sources.md`. Stop
  on one that no longer holds or breaks a principle, say why, and go on with the others.
- Compare what was agreed, and each list of rules or cases that it drew from the docs,
  with those docs and with each ADR "Decided by: user" of its area and of the areas above
  it: stop on a point that leaves what one asks, even when another ADR chose it, unless the
  user decided that one and it quotes the line it wins on; what they sign and the list
  leaves out, or says in less, is asked or named in the report.
- Name the door of each point, by the checklist. A one-way point is written only with its
  migration plan, its backup and its test before the release: otherwise stop on it.
- Set the level of the run, by "The level of a run" of `.ai-docs/critique.md`. List
  the files you will touch, in order, and go on without waiting.

## Write and prove

- The schema first (principle 3), then the tests, where the doc of the path says, then the
  code that makes them pass; the docs of "Commands" of `CLAUDE.md` after a change to what
  they generate. A new file follows the template its doc gives, when it gives one.
- Each new or changed test of the unit tests: in a scratch copy, revert the change it
  covers and see it fail for the reason it names. One that only CI runs: name its job and
  what its red looks like.
- Then the other way round: change or delete alone each value, condition and message of
  the code written, in a scratch copy, and see a test fail; one that no test holds goes
  into the report. A script lists them from the diff, each on its own even where one line
  holds several: a list by hand leaves out what its author does not think of. Replace each
  with a near one too, narrower and wider, a pattern without each of its ends, a loop cut to
  its first item and to its last, a name compared in any case, and what a test picks by name
  with nothing to pick; and give each check one input of the size, place and kind it meets
  in real use. A check that reads a list gets the faulty item first and not only last, two
  items that differ in one field alone, and items in an order that no sort gives. Its
  fixtures differ in every field of their type, the ones the code must not read included,
  and stand on both sides of each limit and sign it compares.
- A trial of a fault, and any program that may never end, runs under a cap of memory and
  time, command by command: a stop by the cap is a fault seen.
- A check whose code changes: run the old and the new on the same faults, with each state
  its input can hold. What only the old one refuses is refused again, or the doc of its path
  names it. Where the new one cleans what it reads, as a path made shorter, each thing that
  it takes away is a fault of the list.
- A test that works out what is true apart from the code never takes a refusal of the code
  as true: it works that out too.
- A text that the code writes for a person is printed for each listed case, and read beside
  its data as its reader does: a test that works it out by the rule of the code passes the
  same mistake. What a refusal tells to write is obeyed on the text that was refused, never
  on a clean one, until a text is taken; then that text is read.
- A sentence that tells a reader what to do, in `README.md`, in `docs/`, in a description or
  in a schema: a test holds what it takes from the data or from the code (a name, a value, a
  list, a link, a selector), both ways. Its words have no test of their own, since a copy of
  a text fails at each rewording: name them among what no test holds in the doc of its path,
  and `/revisiona` reads them. A rule is written in one place, and the others link to it.
- A rule that moves to another file, or leaves `.ai-docs/` for a page: the report has a row
  for each clause of the old text and of the "Decision" of its ADR, old words beside new, or
  why it stays inside; it names each word that changes who or what the rule binds.
- An example that the project keeps as right, and what a page tells its reader to write, are
  given, whole, to the reading or the check of the project that judges them, when there is
  one, and are taken.
- A file made to be copied is filled, by its own instructions alone, with two more real
  results, one that goes the other way and one with the longest words: each copy is looked
  at, and read for what is false of its result, as its date, its source or its conditions.
- At the full level, then launch the mutation trial of "Subagents" of
  `.ai-docs/critique.md`, and rerun each survivor.
- Rewrite the doc of each path, and each comment that a tool prints as documentation,
  and write the ADR of each decision that passes the bar, by `.ai-docs/README.md`. List each
  limit that the work accepts, from its ADRs, its open points and the misses its tests
  expect, with the line of `README.md` or of `docs/` that tells it: one with no line is
  written there. What is not verified or not done, or what else you find, goes
  into "Open points" and your report.
- Read the whole diff against the checklist, and fix what you find. For a change that
  reaches a deployment, compare the surface of each system it reaches, before and after,
  by the means the docs of the project name, in `.ai-docs/topics/`, or by reading the
  code when none exists.
- At the normal level, launch one `critic`, by `.ai-docs/critique.md`; its bar:
  `.ai-docs/principles.md`, the checklist, the ADRs in force. Fix each accepted finding
  within what was agreed.
- A change of what is seen: run the renders of "Commands" of `CLAUDE.md` before and
  after it, look at each, and change its reference images in the same change
  (principle 19).
- Run the fast checks and the unit tests of "Commands" of `CLAUDE.md`, nothing longer.

## Report

Before you write it, ask each "To decide" of the critique, and each proposal of "The
proposal" of `.ai-docs/skills/learning.md`, with `AskUserQuestion`, as "To decide" of
`.ai-docs/skills.md` says. The report writes each answer beside its question, in the
critique; only an unanswered one holds the change back.

In `reports/reviews/`, by "Reports" of `.ai-docs/README.md`: the subject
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
9. **Independent critique**, by `.ai-docs/critique.md`.
10. **Sources**, each with its version or commit and its date.

An ADR the critic attacked names this report in its "Critique"; at the full level a new
ADR says `PENDING` there. Commit it in the worktree of the work, as `CLAUDE.md` says;
`/consegna` ships it.

Reply: the path of the report, each point done or not with its proof, the level and the
count of the critique, each "To decide" with its answer, and what only CI can show. End
with the next step, by "The next step" of `.ai-docs/skills.md`: for a change of what
is seen at the normal or full level, `/direzione-critica` first, unless this run made the
fixes of a crit "ready with fixes"; then `/revisiona` at the full level, unless this run
made the fixes of a review "ready with fixes"; otherwise `/consegna`.
