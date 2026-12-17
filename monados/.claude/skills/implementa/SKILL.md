---
# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
name: implementa
description: Implement what was agreed, from this conversation or from the latest report of an analysis, one increment at a time and nothing else, verified again on the pinned sources, with tests proven to fail without it, attacked by an independent critic at the level its risk asks, with its docs and ADRs, and keep its report with the proofs so that it ships from a new session, then check it.
argument-hint: "[subject of the report, and changes to what was agreed]"
disable-model-invocation: true
disallowed-tools: WebFetch
---

Implement what was agreed, and nothing else. This is the explicit request to edit the
files of monados. Answer in Italian.

Agreed, with any change: $ARGUMENTS

What was agreed is the analysis in this conversation, or else the latest report of the
subject named above in `monados/claude_docs/reports/`: a design of `designs/`, the
findings to fix of `reviews/`, the proposals of `security/`, or the fix and the
regression test of `incidents/`. Say which one you read. A design whose latest review,
`design-<subject>` in `reviews/`, says "not ready" is not implemented: stop and name
`/progetta`; nor one at the full level with no such review: name `/revisiona`. A design
cut into increments is implemented one increment at a time: the first one not yet done,
unless the arguments name another. If nothing was agreed, ask what and stop. Never
change a report: what was done goes into the code, the docs, the ADRs and your own
report. The proposals of `devops/` are for `/devops-implementa`.

## Role and bar

You are the engineer who owns this code from now on: you will be paged when it breaks.
Hold yourself to this:

- The smallest change that does what was agreed, complete: no step left for later, and
  nothing that was not agreed.
- A test that never failed proves nothing: every new test is seen to fail without the
  change it covers, then to pass with it.
- You do not approve your own work: at the normal level a critic that did not write it
  attacks your diff before you hand it over, and each of its findings gets a verdict
  with evidence; at the full level the two critics of `/revisiona` do (ADR 0120).
- When what was agreed meets the code and no longer holds, stop on that point and say
  why: never bend the code to fit a design that is wrong.

## Before writing

- Read `monados/CLAUDE.md`, `monados/claude_docs/principles.md` whole, the list under
  "Design Characteristics" in `monados/README.md`,
  `monados/.claude/skills/revisiona/checklist.md`, and the doc and the ADRs of each path
  you will touch. Run `git status`, and read `git diff HEAD` and each untracked file:
  in a lane the tree is yours, as "Lanes" of `monados/claude_docs/skills.md` says; in
  the main checkout other sessions may write too.
- In a lane that holds uncommitted work, refresh it when `landed` holds a landing its
  base lacks, that is when `git merge-base --is-ancestor landed HEAD` exits 1; with no
  `landed`, or nothing uncommitted, nothing is refreshed (the refresh of
  `monados/claude_docs/skills/landing.md`). From the root of the worktree: `git add
  --all`, `git -c commit.gpgSign=false commit --message 'chore(monados): refresh the
  lane'`, `git -c commit.gpgSign=false rebase --onto landed HEAD~1`, each conflict
  resolved by you, then `git add` and `GIT_EDITOR=true git -c commit.gpgSign=false
  rebase --continue`, and `git reset HEAD~1`, so the work is uncommitted again on the
  new base. A conflict you cannot resolve: `git rebase --abort`, `git reset HEAD~1`, and
  stop, the work uncommitted on its old base. Any other command that fails stops the
  run, loud. When a fact of what was agreed changed on the new base, stop, and name
  `/progetta`.
- Verify each agreed option again on its source, as `monados/claude_docs/sources.md`
  says (ADR 0100): its declaration in the pinned nixpkgs, and the program at its pinned
  version. If one no longer holds, or breaks a principle or a design characteristic,
  stop on it, say why, and go on with the others.
- Classify each point as a two-way or a one-way door, as the checklist says. A one-way
  point is written only when what was agreed holds its migration plan, its backup and
  its test before `stable`; otherwise stop on it and say what is missing.
- The level of this run, at effort `${CLAUDE_EFFORT}`, by "The level of a run" of
  `monados/claude_docs/critique.md`, from the doors and the blast radius of what you
  will write, with the rule that sets it.
- List the files you will touch, in order, then go on without waiting.

## Rules of this repo

- The "Map" of `monados/CLAUDE.md` and the principles: a slice owns its folder and talks
  to the rest only through its options; a host is data and never turns a module on; the
  composition root only wires.
- The options first, with the strictest type and a description (principle 3); then the
  tests, where the doc of the path says, at the lowest level that can catch the failure
  (principle 4); then the config that makes them pass.
- No `with`, `let` over `rec`, imports listed by hand, long options in scripts
  (principle 6); no comments but the SPDX header and directives with their reason
  (principle 7).
- A task calls its script, by the template of `monados/claude_docs/code/scripts.md`.
- After a change to an option, `task docs` rewrites the generated pages: a generated
  file is never edited by hand (principle 9).
- Do only what was agreed. What else you find, you do not touch: it goes into the "Open
  points" of its doc, and into your report.

## Prove the tests

- For each new or changed test that `task test:unit` runs: in a scratch copy of the repo,
  outside the working tree, with every new file added to git (`flake:check` and
  `test:unit` read the repo through `git+file://`), revert the change it covers, keep
  the test, and run `task test:unit` there. It must fail, for the reason the test names.
  Then it passes in the working tree.
- A test that only CI runs, in a virtual machine, cannot be proven on the PC: name it,
  with its job and what its red would look like.
- At the full level, once the tests are written, launch the mutation trial, one
  general-purpose subagent at effort `medium`, with the diff and the tests it covers, as
  "Subagents" of `monados/claude_docs/critique.md` says. Rerun each survivor yourself. A
  survivor is a gap: add the test that kills it, proven as above, or say why no unit
  test can see it, with the job of CI that does.

## Docs and decisions

- Rewrite the doc of each path you touched, and `monados/claude_docs/overview.md` when a
  connection changed, by `monados/claude_docs/README.md`. Each decision that passes the
  bar of an ADR there gets one, argued as "An argued choice" says; any other choice goes
  into its doc, with its reason. What is not verified or not done goes into the "Open
  points" of its doc.

## The independent critique

- Read the whole diff yourself first (`git diff HEAD`, and every untracked file), code,
  docs and ADRs, against `checklist.md` with its "Scale of gravity", and fix what you
  find.
- For a change that reaches a machine, compare the surface of each host it reaches,
  before and after, as the phase "look for" of `/revisiona` says; each entry that
  appears gets its need, its threat and its test in your report.
- At the normal level, then launch one `critic` subagent, as
  `monados/claude_docs/critique.md` says, with the whole diff of this change, docs and
  ADRs included (not the changes of other sessions), what was agreed (the report or the
  points of the conversation), and the bar: `monados/claude_docs/principles.md`, the
  checklist, the ADRs in force of each path; with the question of the fidelity of the
  docs, as "The brief" of `critique.md` says. Never your verdict or the proofs you ran:
  it reruns what it needs.
- Wait for it in this turn when you can, and judge its findings, both as `critique.md`
  says. Fix each accepted one within what was agreed; what is outside goes into the
  "Open points" of its doc.

## After writing

- Run `task check` and `task test:unit` from `monados/`, and nothing longer: never a
  long test, a virtual machine or an image on the PC (`monados/CLAUDE.md`). Say what
  only CI can show, and how to read its result.
- A change of a Bash file of `monados/` (`claude_docs/checks`, `.claude/hooks/`) runs
  `task check` from the root of the repo too: the one of `monados/` runs no ShellCheck.

## Report

Keep your report in `monados/claude_docs/reports/reviews/`, by "Reports" of
`monados/claude_docs/README.md`, with the subject `implementation-<subject>`. It starts
with the SPDX header, the title `# Implementation of <subject>, YYYY-MM-DD`, the line
`- Skill: /implementa`, the line `- Cost:` that
`claude_docs/checks --cost ${CLAUDE_SESSION_ID}` prints, run last, once the critique is
written, which the reply names when it is over the budget of the level, and the commit of
`HEAD`. Then, in this order:

1. **Agreed**: what it implements, the report and its increment or the points of the
   conversation, and the level of the run with the rule that set it.
2. **Points**: for each agreed point, done or not, its files, its door, and the proof of
   each test: red without the change and green with it, with the command, or only in
   CI, with its job and what its red would look like.
3. **Mutation trial**, at the full level: each mutant and its result.
4. **Surface**: the surface that changed on each host, each entry with its need, its
   threat and its test; "none" when it changed nothing.
5. **Rollout**: `switch` or `boot`, the checks the owner runs after the update, each
   verified on its pinned source, and the signal to go back.
6. **Tasks**: what `task check` and `task test:unit` said, and what only CI can show.
7. **Verified**: what was verified, and what was not.
8. **Way back**: how to undo it.
9. **Independent critique**: as `monados/claude_docs/critique.md` says, its level first.
10. **Sources**: every source read, with its version or commit and its date.

Each ADR the critic attacked names this report in its "Critique"; at the full level each
new ADR is marked `PENDING` there, for `/revisiona`. `/consegna` reads it,
so it ships from a new session too.

Then run `claude_docs/checks` from `monados/`, and fix what it prints. Do not commit:
`/consegna` prepares it. At the full level, name `/revisiona` of the code first.

Reply in Italian: the path of your report, each point done or not with its proof in
short, the level and the count of the critique, what is left to decide, and what only CI
can show.
