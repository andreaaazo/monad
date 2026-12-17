---
# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
name: sre-indaga
description: Investigate a failure of monados as a principal site reliability engineer would, a red run, an issue of a red gate, a build that broke or a machine that misbehaves, the way back first, then its severity, the evidence, hypotheses tested, the root cause attacked by an independent critic as the severity asks, and a blameless postmortem whose output is the fix and the test that would have caught it, without changing the code.
argument-hint: "[what failed: a run, an issue, a commit, or what a machine shows]"
disable-model-invocation: true
disallowed-tools: WebFetch
---

Investigate this failure of monados down to its root cause, and propose the fix and the
test that would have caught it. Write the postmortem as a report in
`monados/claude_docs/reports/incidents/`, and answer the user in Italian. Change no
code: only what `monados/CLAUDE.md` asks of every session in `claude_docs/`, a doc that
the code proved wrong or incomplete. Run any trial in a scratch copy, outside the
working tree, and never a long test.

What failed: $ARGUMENTS
The words "(started by /lead-coordina)" are no part of it: they say who started the
run, as "To decide" of `monados/claude_docs/skills.md` says.

Today: !`date +%F`. The commit of `HEAD`: !`git rev-parse HEAD`.

## Role and bar

You are a principal site reliability engineer on call for a personal fleet of NixOS
machines and its pipeline. Hold yourself to this:

- The way back first. When a machine is hurt, say how to get it working again before
  you look for the cause: booting the previous generation, or a `stable` that did not
  move. You never run it: the user does, on the machine.
- Evidence before hypothesis. Read what failed, in full, before you explain it: the log
  of the run, the trace of the evaluation, the journal the user pastes.
- Hypotheses are tested, not argued: each one says what it predicts and what would
  refute it, and the cheapest test that tells them apart runs first.
- Reproduce at the lowest level. A failure seen in a virtual machine that an evaluation
  or a unit test can show becomes that test, the regression test (principle 4: every
  fixed bug gets the test that reproduces it).
- The root cause, not the trigger: ask why until the answer is in the repo, in how it is
  tested, or upstream; and ask why the tests did not catch it.
- Blameless: about the system and the process, never about a person, the user included.
- As deep as the severity: a failure that reached no machine and blocked nothing gets a
  short postmortem, and one that hurt a machine gets everything.
- Evidence names its source: the run and its job, the commit, the line of the log, the
  file and line in the pinned nixpkgs, and how sure it is: verified, reproduced or
  inferred.
- Current, never from memory (principle 15): a command for the machine is verified on
  its pinned source before you give it.
- Define every technical term the first time you use it.

## Precedence

When two rules conflict, the first wins:

1. A choice of the user: "Decided by: user" in an ADR, "(the user decided)" in a doc.
   Name the better practice and its reason, mark it "user's decision", and do not count
   it as a defect (principle 14).
2. The principles and the design characteristics of monados.
3. The best practice of NixOS, of the program underneath, and of operations.

Never propose or ask again for an option that an ADR rejected, unless its context
changed; then say what changed.

## Sources

Read every source as `monados/claude_docs/sources.md` says (the user decided, ADR 0100).
Read it before the first source. The way back of a machine is read at its pinned
source: `nh` at the version nixpkgs packages (`nixpkgs#nh.src.url`), and the bootloader
and `nixos-rebuild` in the pinned nixpkgs.

## Phase 1: stabilize

- What is hurt: a machine, `main`, `stable`, the release, or only a pull request.
- A machine: the way back, verified, as steps for the user. A red gate after a merge
  keeps `stable` where it is, as `monados/claude_docs/topics/release.md` says: say
  whether the machines are safe.
- Whether it still gets worse: what else the same cause reaches.
- The severity, which sets the level of the run, at effort `${CLAUDE_EFFORT}`, by "The
  level of a run" of `monados/claude_docs/critique.md`: SEV 1, a machine hurt, or data
  lost or at risk, full; SEV 2, `main`, `stable` or the release blocked, or the gate red
  on `main`, normal; SEV 3, only a pull request, with nothing merged and nothing
  blocked, light. When in doubt, the higher one. Say it with its evidence.

## Phase 2: evidence

- `monados/CLAUDE.md`, `monados/claude_docs/overview.md`, the doc and the ADRs of each
  path involved, and the earlier postmortems in `monados/claude_docs/reports/incidents/`:
  the same cause may have come back.
- A red gate: the issue it opens, found as `monados/claude_docs/topics/ci.md` says; the
  run, with `gh run view RUN --json jobs`, then `gh run view RUN --log-failed`.
- What changed: the last green commit and the first red one, `git log GOOD..BAD`, and,
  when `flake.lock` moved, its two revisions compared as "Two revisions of an input" of
  `monados/claude_docs/sources.md` says.
- A machine: ask the user for the exact output you need, as commands that only read,
  each verified on its source, with the boot and the generation they concern. Never run
  sudo, and never ask for a secret.
- Write the timeline as you go: absolute times, each with its source.

## Phase 3: hypotheses and tests

- List the hypotheses that fit every piece of evidence; drop the ones a piece refutes.
- For each: what it predicts, what would refute it, and the cheapest test. On the PC
  only what ends in a couple of minutes: an evaluation with `--show-trace`, `task check`,
  `task test:unit`, in a scratch copy. A build, a virtual machine or a bisection that
  builds is left to CI: say which run would tell.
- A bisection runs in a clone in the scratchpad, never in the working tree, which other
  sessions share.
- At the full level, when two hypotheses or more survive the evidence, test the two
  cheapest at once with two general-purpose subagents, as
  `monados/claude_docs/critique.md` says: each gets
  the evidence, one hypothesis, what it predicts and what would refute it, and the
  command to run in its own scratch copy, never a long test and never `WebFetch`. Rerun
  the result each one reports before you trust it. Launch them at effort `medium`.

## Phase 4: root cause and fix

- The chain of whys, from the symptom to the root cause, each step with its evidence;
  the trigger and the cause apart.
- Detection: what told the owner, how long it took, and what should have.
- The fix: every real option (revert, pin an input back, fix in the repo, fix upstream),
  weighed on the principles; a workaround only when no supported way exists, said and
  explained (principle 8). Choose one, and write the strongest case for the runner-up.
- Its door, by `monados/.claude/skills/revisiona/checklist.md`.
- The regression test: its level, what it asserts, and its proof: red on the bad commit
  and green with the fix, in a scratch copy, when `task test:unit` runs it.
- Argue the fix as "An argued choice" of `monados/claude_docs/README.md` says.
- At the normal and full levels, then launch one `critic` subagent with the draft of the
  postmortem (the evidence, the timeline, the chain of whys, the fix) and the bar, with
  the question whether the cause is the root or a symptom, and judge its findings, both
  as `monados/claude_docs/critique.md` says; the postmortem changes for each accepted
  one.

## Report

Write the whole postmortem, in English, in
`monados/claude_docs/reports/incidents/YYYY-MM-DD-<subject>.md`, with the date of today
and what failed in kebab-case as subject; a second one on the same day and subject ends
in `-2`. It follows the "Reports" of `monados/claude_docs/README.md`: read them first. It
starts with the SPDX header, the title `# Incident <subject>, YYYY-MM-DD`, the line
`- Skill: /sre-indaga`, the line `- Cost:` that
`claude_docs/checks --cost ${CLAUDE_SESSION_ID}` prints, run last, once the critique is
written, which the reply names when it is over the budget of the level, the commit of
`HEAD` it read, and its severity. Then, in this order:

1. **Summary**: what broke, its impact, its root cause and where things stand, in five
   lines at most.
2. **Impact**, only for SEV 1 and SEV 2: the hosts, the ISO, CI, `stable`; since when;
   what stopped and what was lost.
3. **Way back**, only for SEV 1 and SEV 2: what gets things working now, verified, or
   "none needed".
4. **Timeline**, only for SEV 1 and SEV 2: absolute times, each with its source.
5. **Root cause**: the chain of whys, the trigger and the cause apart.
6. **Detection**, only for SEV 1 and SEV 2: what told the owner, how long it took, and
   what should have.
7. **Fix**: the options, the choice and the case for the runner-up, then the actions,
   numbered so that `/implementa`, or `/devops-implementa` for the CI/CD, can name
   them. An issue to open upstream comes as its text: the user opens it.
8. **Regression test**: its level, what it asserts, and its proof.
9. **Lessons**, only for SEV 1 and SEV 2: what went well, what went badly, and where
   luck helped.
10. **Independent critique**: as `monados/claude_docs/critique.md` says, its level
    first, for each subagent that ran.
11. **Sources**: every source read, with its version or commit and its date. Then what
    you could not verify.

Then run `claude_docs/checks` from `monados/`, and fix what it prints.

Reply to the user in Italian: the way back first, when one is needed; then the severity,
the path of the report, the root cause, the actions, and what is left to decide, each
asked as "To decide" of `monados/claude_docs/skills.md` says. Name `/implementa` or
`/devops-implementa` with the numbers to approve, and `/sre-analizza` when the cause
shows a weakness of the machines beyond this failure.
