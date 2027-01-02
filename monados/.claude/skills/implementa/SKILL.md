---
# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
name: implementa
description: Implement what was agreed, one increment at a time and nothing else, with tests proven to fail without it, its docs and ADRs, its independent critics and their fixes, and its handover.
argument-hint: "[path of the design or report, or the change itself; the numbers of its increments or findings; changes to what was agreed]"
disallowed-tools: WebFetch
---

Implement what was agreed, and nothing else. This is the explicit request to edit the
files of the project. Answer in the language of the user, as `CLAUDE.md` says. Docs
without a path are in `claude_docs/`.

Agreed, with any change: $ARGUMENTS

It is the report the arguments name by path, first, or the findings of
`claude_docs/handover.md`; otherwise the change the arguments ask for, the analysis in this
conversation, or else the latest report of the subject in `reports/`. Say which one you
read, and never change it. Stop, and name the skill:

- `/progetta`, on a one-way door, or in a critical part of `claude_docs/overview.md` where
  more than one solution is real, that no design, ADR or postmortem settles; and on a
  design with a "To decide" unanswered;
- `/devops-implementa`, on the proposals of `devops/`, or a proposal for CI of another
  audit.

A design with a review in `reports/reviews/`, written before ADR 0051, stops on "not ready"
(`/progetta`); the fixes of "ready with fixes" join the increment they touch. With nothing
agreed, ask and stop. Take one increment: the first not yet done, unless the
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
- A test with several of one kind gives each a value of its own: alike, they hide what one
  takes from another.
- A test of a fallback checks which one it falls back to, not only that one starts.
- Each check that stands before a step with no way back, as an erase or an enrollment,
  has a test for each state that must stop it, one it cannot read included.
- A step written for the owner that does by hand what the code does behind checks keeps
  each of those checks, or runs that code.
- A step the owner runs around the code, as a deploy, or a line they are told to type, runs
  for real in its test, from the state that shows it: a file edited in its place hides what
  that step waits for or fails on.
- A step that runs in a unit, or as another person, is tried with what that unit gives it
  (PATH, agent, sockets, what it may write), never with what the test has.
- A command checks all it may refuse before it changes anything: a refusal leaves the
  machine as it found it.
- A command that runs part of another keeps each step the other runs around that part, or
  its doc says why not.
- A step that a stamp or a cache key skips holds in that key every input of what it
  builds.
- A program that starts a helper, as an agent or a daemon, stops it at every exit,
  whatever it ran.
- A command the design gives is run once, with its flags, in a scratch copy, as the code
  will run it; one that needs real firmware or hardware is marked not verified.
- A program that ends with 0 is not yet the state that it was to bring: that state is read
  back before it is told as done.
- A step added after a program that rewrites files: know what that program removes or
  replaces before the step runs, and what starts when the step stops halfway.
- A unit, a slice or a mount that the change adds is also seen to go: in a machine, a
  switch with no restart to the version before, and back, with a session open.
- A file written for a program to read is tried in that program, as the code writes it, to
  the end of the path it serves: a menu until its entry starts.
- You do not approve your own work: critics that did not write it attack your diff before
  you hand it over, one at the normal level, two at the full; each finding gets a verdict
  with evidence, and you never dismiss a blocking or an important one alone.
- When what was agreed meets the code and no longer holds, stop on that point and say
  why: never bend the code to fit a design that is wrong.

## Before writing

- Read `claude_docs/principles.md` and `.claude/skills/revisiona/checklist.md`, whole,
  "Design characteristics" of `README.md`, the doc and the ADRs in force of each path you
  will touch; the changes of the work, committed and not, and each new file.
- Find each tool yourself: from "Commands" of `CLAUDE.md`, from the files of the project
  (its locks, its CI configuration), or from what the machine has; the handover names it.
- Verify each agreed option again on its pinned source, by `claude_docs/sources.md`. Stop
  on one that no longer holds or breaks a principle, say why, and go on with the others.
- Name the door of each point, by the checklist. A one-way point is written only with its
  migration plan, its backup and its test before the release: otherwise stop on it.
- Set the level of the run, by "The level of a run" of `claude_docs/critique.md`. List
  the files you will touch, in order, and go on without waiting.
- An increment that would pass 1000 changed lines, tests included and generated files left
  out, is cut before it is written: ship its first part, and write the rest in
  the handover, as the argument of the next `/implementa`.

## Write and prove

- The schema first (principle 3), then the tests, where the doc of the path says, then the
  code that makes them pass; the docs of "Commands" of `CLAUDE.md` after a change to what
  they generate. A new file follows the template its doc gives, when it gives one.
- Each new or changed test of the unit tests: in a scratch copy, revert the change it
  covers and see it fail for the reason it names. One that only CI runs: name its job and
  what its red looks like.
- Each line of code the change adds or edits is undone alone in a scratch copy: a test
  fails for each, or the handover names the line.
- A value taken out of a fixture: each test that uses the fixture is seen to fail again on
  the fault it guards, tied to what replaces that value.
- The pieces of a new or changed test in a virtual machine, each under two minutes, are its
  own functions, in its order, each from the images and the console the one before left; the
  handover names each function that no piece ran, and each stand-in: CI is not where its own
  mistakes are found.
- A new test in a virtual machine that waits for a screen, a key or a power cut is run ten
  times before it is handed over; any other, twice: here when the user gave this machine for
  it, else the handover names the runs left to CI.
- A package that leaves the closure of a system is searched among the inputs of what a
  machine builds from the ISO, before the change ships: a tool may be there by luck.
- Each test that only CI runs, and that runs code the change edits or reads what it moves,
  lists or prints, is found by a search and named in the handover; that part of it runs
  here first, in such pieces.
- What an ADR says a kernel does, as a refusal that changes nothing, is tried in each
  state a machine can bring it.
- What a trial shows of a tool is searched in every script and test that uses it, for each
  kind of device, and written in the doc they share.
- Limits set by past runs are computed for every case, each one left out named with its
  reason, and tried on each group left out in turn before they judge one that set none.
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
- Then launch the critics, in the background, by `claude_docs/critique.md`: at the normal
  level one `critic` with the whole checklist; at the full level two at once, each with one
  half, as its table "The two halves" says. Their bar: `claude_docs/principles.md`, their
  sections with the "Scale of gravity", the ADRs in force. A run that only makes the fixes
  of `/revisiona` launches one, on the diff that fixes a blocking finding, or none.
- Judge their findings, and fix within what was agreed each accepted one, blocking or
  important; a minor one only when it takes a line or two, else it goes into the handover.
- Run the fast checks and the unit tests of "Commands" of `CLAUDE.md`, nothing longer. A part
  of them run alone, as the tests of one slice with no linter and none that reads the whole
  tree, proves only itself: the handover names what it left out.
- A Go program of a slice is built, not only tested; the whole `flake:check` runs on the tip.

## Handover

Before you write it, ask each "To decide" of the critique, and each proposal of "The
proposal" of `claude_docs/skills/learning.md`, with `AskUserQuestion`, as "To decide" of
`claude_docs/skills.md` says; only an unanswered one holds the change back.

Commit the work in its worktree, as `CLAUDE.md` says, then write `claude_docs/handover.md`,
by "The handover" of `claude_docs/README.md`, keeping what still holds of the one before;
no report goes into the repo (ADR 0051):

1. **Agreed**: the design or the request, its increment, and the level with its rule.
2. **Points**: each done or not, its door, the proof of each test; each entry that changed
   on the surface of a system, with its need, threat and test; the rest of an
   increment that was cut.
3. **Critique**: its level, its count, one line for each blocking or important finding, the
   minor ones left, each "To decide" with its answer; at the full level, each mutant that
   survived and what kills it now.
4. **Rollout**: how the release reaches its users and takes effect, the checks the owner
   runs after it, verified on their source, and the signal to roll back.
5. **Checks**: what the fast checks and the unit tests said, what only CI can show, and
   what was not verified.
6. **Way back**.

An ADR the critics attacked holds their strongest objection in its "Critique".

Reply: each point done or not with its proof, the level and the count of the critique,
what its findings changed, each "To decide" with its answer, and what only CI can show. End
with the next step, by "The next step" of `claude_docs/skills.md`: `/consegna`.
