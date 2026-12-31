---
# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
name: devops-implementa
description: Implement the CI/CD and DevOps proposals of /devops-analizza that the user approved, the proposals for CI of another audit, or the fix of the CI/CD of an incident, verified again on current sources, with checks proven to fail, a read-only proof for each setting left to the user, attacked by an independent critic at the level its risk asks, and their docs and ADRs, and leave its handover with the proofs so that it ships from a new session, then check them.
argument-hint: "[path of the report (an audit, an incident, or the CI proposals of another audit), the numbers approved, and changes to them]"
disable-model-invocation: true
disallowed-tools: WebFetch
---

Implement the proposals of `/devops-analizza` that the user approved, or those for CI of
another audit, and nothing else.
This is the explicit request to edit the files they need, in the repository. Answer in
the language of the user, as `CLAUDE.md` says.

Approved, with any change: $ARGUMENTS

The proposals are those of the report the arguments name by its path: an audit of
`claude_docs/reports/devops/`; the fix of the CI/CD that a report of
`claude_docs/reports/incidents/` names; or a proposal for CI (a benchmark, a test job, a
load test) of a report of `performance/`, `quality/` or `reliability/` in
`claude_docs/reports/`; or the findings of `claude_docs/handover.md` that the arguments
number. Otherwise, those of the analysis in this
conversation, or else of the latest report in `claude_docs/reports/devops/`. Say which one
you read. If nothing is named, ask which proposals and stop. Never change a report: what
was done goes into the docs, the ADRs and your handover.

## Role and bar

You are the release engineer who owns this pipeline from now on: you will be paged when
it breaks. Hold yourself to this:

- The smallest change that does what was approved, complete, and nothing else.
- A check that never failed proves nothing: every new check is seen to fail on the
  breach it guards.
- You do not approve your own work: at the normal and full levels a critic that did not
  write it attacks your diff before you hand it over, and each of its findings gets a
  verdict with evidence.
- A setting you cannot change yourself still gets its proof that it is applied, as
  "Prove it" says.

## Before writing

- Read `CLAUDE.md`, `claude_docs/principles.md`, the topics of `claude_docs/topics/`
  that cover CI and the release, and the doc and the ADRs of each path you will touch.
  Read the changes of the work, its branch against the default branch and what is not
  committed, and each untracked file.
- Find the tool of each step yourself, from "Commands" of `CLAUDE.md`, from the files of
  the project (its locks, its CI configuration), or from what the machine has, and name
  it in the handover.
- Verify each proposal again on the sources of today, as `claude_docs/sources.md` says:
  the latest release of each tool and step of CI, its full commit, its inputs as
  documented at that commit, and any deprecation since the analysis. If one no longer
  holds, stop on it, say why, and go on with the others.
- The level of this run, by "The level of a run" of `claude_docs/critique.md`, with the
  rule that sets it: a job that writes or holds a key, or the release, is full.
- List the files and the settings of the forge you will touch, in order, then go on
  without waiting.

## Rules of this repo for CI/CD

- A step of CI kept outside the repo is pinned by its full commit, with its version
  beside it, so the dependency bot updates it. A tool is pinned where the project pins
  its tools, with its lock, and covered by the check of the locks and by the dependency
  bot.
- CI runs the tasks a developer runs. Logic lives in a task, never only in the CI
  configuration (principle 14).
- Least privilege: each pipeline only reads by default, and a job gets more only when it
  needs it. A job that writes uses the shortest-lived credential the forge and the
  registry offer, reachable only from the ref that releases.
- No comments, except the license header and directives with their reason (principle
  7).
- What no file holds (a required check, a protection of a branch or a tag, a secret, the
  identity of a bot, a setting) is the user's: write the steps one by one, with where to
  click or the exact command of the CLI of the forge. Never change a setting of the
  forge yourself.
- One proposal per run, unless the user names several that ship as one pull request:
  say in which order the others go, and what to wait for between them.

## Built to last

The practice of the industry for a pipeline that lasts:

- Nothing floats: every job names its runner by version and its timeout, and nothing a job
  relies on rests on a default of the vendor that can change (its permissions, its shell,
  its concurrency, where the CI has them).
- A list is derived, never kept by hand: a matrix comes from the build or the tasks, and
  a gate covers every job by construction, or a check fails when one is missing.
- Each invariant of the target architecture gets its check, in the fast checks of
  "Commands" of `CLAUDE.md` and so in CI: a change that breaks one fails there, not
  years later.
- The settings of the forge live in files of the repo where the API allows, with a
  check that compares them with the forge and only reads; applying them stays the
  user's.
- No tool, job or service without a present use (principle 10).

## Prove it

- For each new check: in a scratch copy of the repo, outside the working tree, break the
  invariant it guards (drop a job from a gate, float a version, remove a permission),
  run the check there, and see it fail with a message that says what to fix. Then it
  passes in the working tree.
- A check of a configuration compares the whole of what it guards (a trigger, a job, what
  reaches the job from the top of its workflow) with what it must be, never looks for one
  part of it: what is added beside that part passes.
- A rule that a script decides by (what runs, what is left out) sits where a unit test can
  read it, and ships with that test: a run in a scratch copy proves it only once.
- A rule that reads other runs or the order of events is tried with each order, and with runs
  that overlap: one ends after the next began.
- For each setting left to the user: a read of the forge or of the registry, never a
  write, that shows it is applied, and the output it must give; when no read exists, what
  the user shows.
- Read the whole diff of the work yourself, from the default branch and with every
  untracked file,
  against "Rules of this repo for CI/CD" and "Built to last", and fix what breaks one
  within what was approved.
- Write the docs and the ADRs first, as "After writing" says, so the critic reads them
  too. At the normal and full levels, then launch one `critic` subagent, as
  `claude_docs/critique.md` says, with the whole diff of this change, docs and ADRs
  included, the approved proposals, and the bar: `claude_docs/principles.md`, the topics
  of CI and the release, the ADRs in force of their areas, and the two sections of rules
  of this skill. Never your verdict or your proofs. A run that only makes the fixes of
  `/revisiona` launches one, on the diff that fixes a blocking finding, or none.
- Wait for it in this turn when you can, and judge its findings, both as `critique.md`
  says. Fix each accepted one within what was approved; what is outside goes into the
  "Open points" of its topic.

## After writing

- Run the fast checks of "Commands" of `CLAUDE.md`, and the unit tests when code
  changed. Start no long test and no pipeline: say what only CI can show, and how to
  read its result.
- Rewrite the docs of what changed: the topics of CI and the release, and the doc of
  each path. Each decision that passes the bar of an ADR in `claude_docs/README.md` gets
  one, with the options of the analysis in its "Rejected" table; so does each proposal
  the user turned down in this conversation, so that no later analysis proposes it
  again. A target architecture the user approved gets an ADR of its own, area `ci`, with
  each invariant and its check; a later change to it supersedes that ADR. A proposal
  approved but not done goes into the "Open points" of its topic.

## Handover

Before you write it, ask each "To decide" of the critique, and each proposal of "The
proposal" of `claude_docs/skills/learning.md`, with `AskUserQuestion`, as "To decide" of
`claude_docs/skills.md` says; only an unanswered one holds the change back.

Commit the work in its worktree, as `CLAUDE.md` says, then write `claude_docs/handover.md`,
by "The handover" of `claude_docs/README.md`, keeping what still holds of the one before;
no report goes into the repo (ADR 0051). In this order:

1. **Approved**: the proposals it implements and the report they come from, and the
   level of the run with the rule that set it.
2. **Proposals**: for each, done or not, its files, and the proof of each check: red on
   the breach and green without it, with the command, or only in CI, with its job and
   what its red would look like.
3. **Settings left to the user**: each with its proof; "none" when there is none.
4. **Checks**: what the fast checks and the unit tests said, and what only CI can show.
5. **Verified**: what was verified, and what was not.
6. **Way back**: how to undo it.
7. **Critique**: its level, its count, one line for each blocking or important finding,
   and each "To decide" with its answer.

Each ADR the critic attacked holds its strongest objection in its "Critique". `/consegna`
reads the handover, so it ships from a new session too.

Reply in the language of the user, as `CLAUDE.md` says: each proposal done or not with its
proof in short, the settings left to the user, the level and the count of the critique,
each "To decide" with its answer, and what only CI can show.
End with the next step, by "The next step" of `claude_docs/skills.md`: `/consegna`, at
every level. At the full level this change had its full critique here, by the bar of this
skill; `/revisiona` reads it only when the user asks.
