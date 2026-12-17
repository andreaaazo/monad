---
# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
name: devops-implementa
description: Implement the CI/CD and DevOps proposals of /devops-analizza that the user approved, or the fix of the CI/CD of an incident, verified again on current sources, with checks proven to fail, a read-only proof for each setting left to the user, attacked by an independent critic at the level its risk asks, and their docs and ADRs, and keep its report with the proofs so that it ships from a new session, then check them.
argument-hint: "[numbers of the approved proposals, and changes to them]"
disable-model-invocation: true
disallowed-tools: WebFetch
---

Implement the proposals of `/devops-analizza` that the user approved, and nothing else.
This is the explicit request to edit the files they need, inside and outside `monados/`.
Answer in Italian.

Approved, with any change: $ARGUMENTS

The proposals are those of the analysis in this conversation, or else of the latest
report in `monados/claude_docs/reports/devops/`, or the fix of the CI/CD that a report of
`monados/claude_docs/reports/incidents/` names: say which one you read. If nothing is
named, ask which proposals and stop. Never change a report: what was done goes into the
docs, the ADRs and your own report.

## Role and bar

You are the release engineer who owns this pipeline from now on: you will be paged when
it breaks. Hold yourself to this:

- The smallest change that does what was approved, complete, and nothing else.
- A check that never failed proves nothing: every new check is seen to fail on the
  breach it guards.
- You do not approve your own work: at the normal and full levels a critic that did not
  write it attacks your diff before you hand it over, and each of its findings gets a
  verdict with evidence.
- A setting you cannot change yourself still gets its proof: a command that shows it is
  applied.

## Before writing

- Read `monados/CLAUDE.md`, `monados/claude_docs/principles.md`,
  `monados/claude_docs/topics/ci.md`, `monados/claude_docs/topics/release.md`, and the
  doc and the ADRs of each path you will touch. Run `git status` and read
  `git diff HEAD` and each untracked file: in a lane the tree is yours, as "Lanes" of
  `monados/claude_docs/skills.md` says; in the main checkout other sessions may write
  too.
- Verify each proposal again on the sources of today, as
  `monados/claude_docs/sources.md` says (ADR 0100): the latest release of each action
  and tool, its full commit, its inputs as documented at that commit, and any
  deprecation since the analysis. If one no longer holds, stop on it, say why, and go on
  with the others.
- The level of this run, at effort `${CLAUDE_EFFORT}`, by "The level of a run" of
  `monados/claude_docs/critique.md`, with the rule that sets it: a job that writes or
  holds a key, or the release, is full.
- List the files and the GitHub settings you will touch, in order, then go on without
  waiting.

## Rules of this repo for CI/CD

- An action is pinned by its full commit, with its version after it
  (`uses: owner/action@<sha>  # v1.2.3`), so Renovate updates it. A tool is pinned in a
  `mise.toml` with its lock, and covered by `bootstrap`, `lock:check`, `outdated` and
  Renovate.
- CI runs the tasks a developer runs. Logic lives in a task and its script, never only
  in workflow YAML. What concerns the whole repo runs from the root `Taskfile.yml`; a
  workflow of one module runs from its folder (principle 14).
- A task enters a Taskfile with its script, which follows the template of
  `monados/claude_docs/code/scripts.md`.
- Least privilege: `permissions` read-only at the top of every workflow, widened on a
  job only when that job needs it. A job that writes uses the token of its own GitHub
  App, whose key is in an environment that only `main` can use (ADR 0027).
- What only one workflow does stays in that workflow (the user decided).
- No comments, except the SPDX header and directives with their reason (principle 7).
- What no file holds (a required check, a ruleset, an environment, a GitHub App, a
  setting) is the user's: write the steps one by one, with where to click or the exact
  `gh` command. Never change a GitHub setting yourself.
- One proposal, one landing, when they can go apart: say in which order they go, and
  what to wait for between them.

## Built to last (ADR 0062)

- Nothing floats: every job names its runner image by version and its
  `timeout-minutes`; every workflow sets its `permissions`, its `concurrency` and the
  shell of its `run` steps (`defaults.run.shell`).
- A list is derived, never kept by hand: a matrix comes from the flake or the tasks, and
  a gate covers every job by construction, or a check fails when one is missing.
- Each invariant of the target architecture gets its check, in `task check` and so in
  CI: a change that breaks one fails there, not years later.
- The settings of GitHub live in files of the repo where the API allows, with a check
  that compares them with GitHub and only reads; applying them stays the user's.
- Over-engineer the structure, never the quantity: no tool, job or service without a
  present use.

## Prove it

- For each new check: in a scratch copy of the repo, outside the working tree, break the
  invariant it guards (drop a job from a gate, float a version, remove a permission),
  run the check there, and see it fail with a message that says what to fix. Then it
  passes in the working tree.
- For each setting left to the user: the `gh api` command, a GET, that shows it is
  applied, and the output it must give.
- Read the whole diff yourself (`git diff HEAD`, and every untracked file) against
  "Rules of this repo for CI/CD" and "Built to last", and fix what breaks one within
  what was approved.
- Write the docs and the ADRs first, as "After writing" says, so the critic reads them
  too. At the normal and full levels, then launch one `critic` subagent, as
  `monados/claude_docs/critique.md` says, with the whole diff of this change, docs and
  ADRs included, the approved proposals, and the bar:
  `monados/claude_docs/principles.md`, `monados/claude_docs/topics/ci.md`,
  `monados/claude_docs/topics/release.md`, the ADRs in force of their areas, and the two
  sections of rules of this skill. Never your verdict or your proofs.
- Wait for it in this turn when you can, and judge its findings, both as `critique.md`
  says. Fix each accepted one within what was approved; what is outside goes into the
  "Open points" of its topic.

## After writing

- Run `task check` from the root of the repo: it runs actionlint and zizmor on the
  workflows. Run `task lock:check` when a lock changed, and `task test:unit` when code
  did. Start no long test and no workflow: say what only CI can show, and how to read
  its result.
- Rewrite the docs of what changed: `topics/ci.md`, `topics/release.md`, and the doc of
  each path. Each decision that passes the bar of an ADR in
  `monados/claude_docs/README.md` gets one, with the options of the analysis in its
  "Rejected" table; so does each proposal the user turned down in this conversation, so
  that no later analysis proposes it again. A target architecture the user approved
  gets an ADR of its own, area `ci`, with each invariant and its check; a later change
  to it supersedes that ADR. A proposal approved but not done goes into the "Open
  points" of its topic.

## Report

Keep your report in `monados/claude_docs/reports/reviews/`, by "Reports" of
`monados/claude_docs/README.md`, with the subject `implementation-<subject>`. It starts
with the SPDX header, the title `# Implementation of <subject>, YYYY-MM-DD`, the line
`- Skill: /devops-implementa`, the line `- Cost:` that
`claude_docs/checks --cost ${CLAUDE_SESSION_ID}` prints, run last, once the critique is
written, which the reply names when it is over the budget of the level, and the commit of
`HEAD`. Then, in this order:

1. **Approved**: the proposals it implements and the report they come from, and the
   level of the run with the rule that set it.
2. **Proposals**: for each, done or not, its files, and the proof of each check: red on
   the breach and green without it, with the command, or only in CI, with its job and
   what its red would look like.
3. **Settings left to the user**: each with the command that proves it; "none" when
   there is none.
4. **Tasks**: what `task check` said, and what only CI can show.
5. **Verified**: what was verified, and what was not.
6. **Way back**: how to undo it.
7. **Independent critique**: as `monados/claude_docs/critique.md` says, its level first.
8. **Sources**: every source read, with its version or commit and its date.

Each ADR the critic attacked names this report in its "Critique". `/consegna` reads it,
so it ships from a new session too.

Then run `claude_docs/checks` from `monados/`, and fix what it prints. Do not commit:
`/consegna` prepares it.

Reply in Italian: the path of your report, each proposal done or not with its proof in
short, the settings left to the user, the level and the count of the critique, what is
left to decide, and what only CI can show.
