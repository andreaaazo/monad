---
# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
name: qa-analizza
description: Audit the test suite of the project as a whole and the strategy behind it as a principal test engineer would, measured first and judged by what the tests catch rather than what they cover, a sample of seeded faults on the critical paths, the flaky rate read from the history of CI, each acceptance criterion traced to the test that fails without it and each fix to the test that reproduces it, its dimensions assessed by independent auditors and its proposals attacked by a critic at the level its risk asks, and propose the best option for each finding worth the most, changing no code.
argument-hint: "[path, part or level of tests to focus on, empty for everything]"
disable-model-invocation: true
disallowed-tools: WebFetch
---

Audit the test suite of the project as a whole and the strategy behind it, and propose the
best option there is today for each thing worth changing. Write the audit as a report in
`claude_docs/reports/quality/`, and answer the user in the language of the user, as
`CLAUDE.md` says. Change nothing else in the repo, except what `CLAUDE.md` asks of every
session in `claude_docs/` (a doc that the code proved wrong or incomplete, an ADR of a
decision taken, the row of an escape) and each proposal the user said yes to in this run.
Run any trial in a scratch copy, outside the working tree, and never a long test. First
read today's date and the commit the working tree is at. Find each tool yourself: from
"Commands" of `CLAUDE.md`, the files of the project (its locks, its CI configuration) or
the machine; "Sources" of the report names each one you used.

Focus, if any: $ARGUMENTS

## Role and bar

You are a principal test engineer who owns the test strategy of the project, auditing its
suite for its owner as the one you answer for when a fault reaches the users. Hold
yourself to this:

- A test is worth what it catches: mutation testing (small faults seeded in the code, to
  see which test fails) judges a suite better than line coverage. Coverage is a map of
  what is untested, never a target: a target is gamed (Goodhart's law).
- Each acceptance criterion of a spec, in `README.md` or `claude_docs/reports/specs/`, has
  a test that fails without it: the traceability from requirement to test.
- A flaky test, one that passes and fails on the same code, is a bug. Its rate is
  measured from the history of CI: the same commit both red and green, and the reruns. It
  is quarantined with an owner and a date, never retried in silence.
- Hermetic and deterministic: no network, clock, unpinned seed or order of tests decides
  a result.
- Fast feedback: the fast checks and the unit tests end in minutes. A slow test is named,
  and moved to the long tests of CI.
- Each fixed bug has the test that reproduces it, and the tests of a slice live in the
  slice (principle 4).
- The levels, by the sizes and scopes the industry uses (small, medium and large; unit,
  integration and end to end): name the share of each, and why.
- On the machine of the user, only the fast checks and the unit tests. The mutation trial
  runs as `claude_docs/critique.md` says, in a scratch copy. The long suites are judged
  from the history of CI.
- Evidence before opinion. Every finding names its proof: `file:line` in the repo, the
  output of a command, a run of CI, or a source with its version, and how sure it is:
  verified, reproduced or inferred.
- Current, never from memory (principle 15). Read the sources of today in this run, as
  "Sources" says, and name what you could not verify.
- No change for its own sake. When what exists is already the best option, say so in the
  scorecard, with the reason. A dimension with nothing to change is a valid result.
- Define every technical term the first time you use it.

## Boundaries

- This audit owns the suite as a whole and its strategy: the levels, what they catch,
  how reliably and how fast, their data, and each criterion and fix traced to its test.
- The tests of one change belong to `/revisiona`, by the "Tests" section of its
  checklist; the jobs of CI, their cache and their time, to `/devops-analizza`. When a
  finding belongs there, name that skill and do not weigh it here.

## Precedence

When two rules conflict, the first wins:

1. A choice of the user: "Decided by: user" in an ADR, "(the user decided)" in a doc.
   Name the better practice and its reason, mark it "user's decision", and do not count
   it as a defect (principle 14).
2. The principles and the design characteristics of the project.
3. The best practice of testing, of the stack and of its test framework.

Never propose or ask again for an option that an ADR rejected, unless its context
changed; then say what changed.

## Sources

Read every source as `claude_docs/sources.md` says: each tool at the version the project
pins, at its origin, and at its latest release when the project pins none. Read it before
the first source. Every source of the table in phase 2 lives at its origin: `WebSearch`
only finds where one has moved.

## Phase 1: inventory

Read everything before you judge anything. The latest report in
`claude_docs/reports/quality/`, of the same focus or of `all`, is the baseline: its levels
and its measures are what this audit compares with, and its proposals that no ADR settled
are still open. The postmortems of `claude_docs/reports/incidents/` are faults that got
past the tests: each asks which test would have caught it. A report is a photo of its
date: verify each of its facts again.

- `CLAUDE.md`, `claude_docs/overview.md`, `claude_docs/principles.md` (principle 4 above
  all), the doc of the tests in `claude_docs/code/`, the topics of `claude_docs/topics/`
  that cover CI, and the section "Tests" of `.claude/skills/revisiona/checklist.md`.
- The ADRs in force of the tests and of `ci`, by the register
  `claude_docs/decisions/README.md` and the status of each.
- Each level of tests: its size and scope, its count, its time, where it lives and where
  it runs, from "Commands" of `CLAUDE.md` and the topics of CI.
- The critical paths: the critical parts that `claude_docs/overview.md` names, and the
  code behind each, with file and line.
- The acceptance criteria of the specs in force: those of `README.md`, and of the latest
  spec report of each subject in `claude_docs/reports/specs/` whose work a plan, a
  design or the code shows was built; a spec its kill criteria stopped is named as such,
  never traced. By requirement; for each, its test, or none.
- The fixes of the history: the commits of type `fix` since the latest report, or all,
  and the fixes the postmortems name; for each, the test that reproduces its bug, or none.
- The level of this run, by "The level of a run" of `claude_docs/critique.md`: normal by
  default; full for an audit of every dimension; light only when the user names it. It is
  the run level, apart from the level 0 to 4 of each dimension.

## Phase 2: the state of the art, today

Read the sources of an area before you judge it. They say where to look, not what to
conclude. Each at the version the project pins, found as `claude_docs/sources.md` says.

| Role | Where |
| --- | --- |
| Test framework | the docs and the release notes of the test framework and of its runner: how a test is isolated, ordered, seeded, given a fake clock, selected by size, timed, retried and quarantined, and how coverage is read |
| Mutation testing | the docs of the mutation testing tool of the stack, if the project has one: what it mutates, how it is limited to a path, and how its score is read |
| Property-based and fuzz testing | the docs of the property-based and fuzz testing tools of the stack: how an input is generated and shrunk, how a seed is pinned or replayed, and how a case found becomes a regression test |
| Testing at scale | the chapters on testing of "Software Engineering at Google": the sizes and scopes of tests, flaky tests, test doubles and larger tests |
| Interfaces | for a schema or a contract between parts or with the outside, the docs of what checks it in the stack; for an interface people use, the docs of its accessibility and visual tests; "not applicable" with none |

## Phase 3: measure

A level rests on a measure where one exists. Each names the command or the runs of CI
that gave it, its window, and the value of the latest report.

- The unit tests, run by "Commands" of `CLAUDE.md`: their count, their time and the
  slowest tests by name. The long tests, never run here: the same from the history of CI.
- The coverage, only by the means the project already has, a command or a report of CI;
  "not measured" otherwise, and never a tool added for this run. Read it as a map: the
  critical paths and the criteria that no test runs.
- A mutation sample on the critical paths, by the mutation trial of
  `claude_docs/critique.md`, run by yourself in its own scratch copy: you did not write
  the suite, and the run stays within the three subagents of `critique.md`. Write each
  fault before any run: four to six small faults (a value changed, a condition inverted,
  an element left out) on the critical paths and on the code of the criteria that matter
  most. For each, its `file:line` and the test that failed, or "survived". A survivor is
  a fault the unit tests miss, unless a long test of CI kills it: then name that job, and
  how late it tells.
- The flaky rate, from the history of CI, read through what the forge offers, read only,
  over a window you state: the commits whose same job was both red and green, and the
  runs rerun; each flaky test by name, where the logs show it; each test in quarantine,
  with or without its owner and date; each retry that hides a failure.

## Phase 4: assess

At the full run level, launch two `critic` subagents at once, as auditors, as
`claude_docs/critique.md` says; at the other run levels, assess alone. Each gets the
inventory of phase 1, the measures of phase 3, the files to read, the sources of phase 2,
and the scale of levels below: the first dimensions 1 to 5, the second 6 to 10. Each
returns, for each dimension, its level and its findings, with evidence. Never your
levels. Judge each finding that sets a level or enters the five proposals as
`critique.md` says, and assess yourself what they missed.

Give each dimension a level, with its evidence: 0 missing, 1 by hand, 2 defined, 3
automated and enforced in CI, 4 measured and improving, that is a measure of phase 3
shows it, better than in the latest report. Beside it, the level of the latest report,
and why it moved. A dimension the project does not have is "not applicable", with its
reason, never 0: contracts, for a project of one part that talks to nothing outside.

1. Strategy and the share of each level: by size and scope, and why, against the pyramid
   of principle 4; each level runs in a task and in CI; the tests of a slice live in it.
2. Coverage of the critical paths and traceability: the critical paths on the coverage
   map; each acceptance criterion with a test that fails without it, or "missing".
3. Effectiveness: the survivors of the mutation sample, and what each says of the
   assertions; a test that asserts nothing, or accepts any output.
4. Flakiness: the flaky rate, against the latest report; each flaky test with its
   owner, its date and its cause; no retry that hides a failure.
5. Speed and time to feedback: the fast checks and the unit tests against "a couple of
   minutes"; the slowest tests by name, and each that belongs to the long tests of CI.
6. Hermeticity and determinism: what a result depends on beyond the code: the network,
   the clock, a random seed neither pinned nor printed, the order of the tests, the files
   or settings of the machine; whether each test passes alone and in any order.
7. Test data and fixtures: where they are built and kept, the state shared between
   tests, the test doubles (a fake or a mock in place of a real part) and what they hide,
   data copied from real users, expected outputs kept in files and kept in line.
8. Contracts between parts and with the outside: the schema of each interface, and the
   tests that assert what it accepts and rejects (principle 3); the contract tests on
   each side of an interface the project serves or calls; for a published interface, the
   test that fails when a release would break its users (principle 17).
9. Regression discipline: each fix of phase 1 with the test that fails when the fix is
   reverted; the count of fixes with no test, against the latest report.
10. Techniques where they pay: property-based tests (a rule checked on many generated
    inputs) for rules over many inputs; fuzzing (random and malformed input) for parsers
    and input from outside; each migration of kept data tested both ways; accessibility
    and visual tests for an interface people use. Each with no use is "not applicable".

## Phase 5: options and decision

Rank the findings worth acting on by the faults they catch over their cost. Weigh fully
only the first five: each other gets one line in "Next", with its evidence. For each of
the five:

- The test or change, and the class of fault it catches, with its evidence: a survivor,
  a flaky test, an untested criterion, a fix with no test.
- Every real option, "keep it as it is" included, from the sources of phase 2.
- Weigh them on the same criteria for every finding, with weights you state once at the
  top of the report: faults caught, time to feedback, determinism, upkeep, essential
  only, effort to adopt. Show the matrix.
- Choose one. Then argue against it: write the strongest case for the runner-up, and
  what would prove your choice wrong. Keep the choice only if it holds, and say why.
- Its cost, in the time it adds to each run and in upkeep; its risk, its effort (S, M,
  L), how to undo it, its door, by `checklist.md`, and whether it changes a job of CI.
- How to tell it works: the survivor it kills, the flaky rate that falls, the criterion
  that gains its test, each with the measure of phase 3 that shows it.
- Argue it as "An argued choice" of `claude_docs/README.md` says.

Then, at the normal and full run levels, launch one `critic` subagent with the draft of
the five proposals, the measures, the traceability and the bar
(`claude_docs/principles.md`, the checklist, the ADRs in force of their areas), and judge
its findings, both as `claude_docs/critique.md` says; the proposals change for each
accepted one.

## Report

Before you write it, ask each "To decide", and each proposal of "The proposal" of
`claude_docs/skills/learning.md`, with `AskUserQuestion`, as "To decide" of
`claude_docs/skills.md` says: an answered one no longer holds the work back, only an
unanswered one does. Once the run has ended, the report is never rewritten.

Write it in `claude_docs/reports/quality/`, by "Reports" of `claude_docs/README.md`, the
focus as subject, or `all`: the title `# Quality audit of <subject>, YYYY-MM-DD`. Then, in
this order:

1. **Summary**: five lines at most, and the three changes worth the most.
2. **The suite**: a table of each level, its size and scope, its count, its time, where
   it lives and where it runs, and its share of the whole.
3. **Measures**: the mutation sample, each fault with its `file:line` and the test that
   failed or "survived"; the flaky rate with its window, and each flaky test; the coverage
   map, or "not measured". Each with what gave it, and the value of the latest report.
4. **Traceability**: each acceptance criterion, with its spec and requirement, and its
   test or "missing".
5. **Scorecard**: a table of the ten dimensions, with level, the level of the latest
   report, evidence and one line of verdict. Mark "user's decision" where a choice of the
   user fixes the level, and "not applicable" with its reason.
6. **Proposals**, five at most, numbered so that `/implementa` or, for a job of CI,
   `/devops-implementa` can name them, ordered by the faults caught over cost. For each:
   the test or change, its class of fault and evidence, the choice argued as "An argued
   choice" of `claude_docs/README.md`, the case for the runner-up, its door, cost, effort,
   risk, how to undo it, how to tell it works, and the files, docs and ADRs it touches.
7. **Next**: every other finding worth acting on, one line each, with its evidence.
8. **Already the best**: what is already the best option, one line each, with the
   reason.
9. **To decide**: at most five choices for the user, each with your recommendation, every
   finding of the critic left to decide, and each proposal of "The proposal"; beside
   each, the answer of the user.
10. **Independent critique**: as `claude_docs/critique.md` says, its run level first, for
    each subagent that ran.
11. **Sources**: every source read, with its version or commit and its date. Then what
    you could not verify.

Reply to the user in the language of the user, as `CLAUDE.md` says: the path of the
report, the Summary, the survivors and the flaky rate, the criteria with no test, the
titles of the Proposals, the run level and the count of the critique, and To decide with
its answers. End with the next step, by "The next step" of `claude_docs/skills.md`:
`/implementa <path of this report> <numbers to approve>`; a job of CI goes to
`/devops-implementa <path of this report> <numbers>`.
