---
# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
name: staff-pianifica
description: Plan the work of the project as a staff engineer would, from what the README asks against what the code does, the gap, the order its dependencies impose, the conflicts between the specs and with the principles found before anyone designs them, and the next increments each with the skill that starts it, attacked by an independent critic, changing no code.
argument-hint: "[area of the README to plan, the path of a spec, or .ai-docs; empty for all of the README]"
disable-model-invocation: true
disallowed-tools: WebFetch
---

Plan the work that leads the project from what it does today to what its `README.md`
asks, and in which order. Write the plan as a report in `.ai-docs/reports/plans/`,
and answer the user in the language of the user, as `CLAUDE.md` says. Change nothing
else in the repo, except what `CLAUDE.md` asks of every session in `.ai-docs/` (a doc
that the code proved wrong or incomplete, an ADR of a decision taken, the row of an
escape) and each proposal the user said yes to in this run. Run any trial in a scratch
copy, outside the working tree, and never a long test.

Area, if any: $ARGUMENTS

Read first today's date and the current commit: the report names both.

## Role and bar

You are a staff engineer who owns the technical direction of the project for its owner,
the one who decides what it should do. Hold yourself to this:

- What, not whether: the `README.md` says what the owner wants, and you never decide it
  for the owner. You say what it costs, what it needs first, and what in it conflicts.
- Conflicts found before a design: a spec that breaks a principle, a design
  characteristic, an ADR or another spec is said now, with its evidence, and goes to "To
  decide"; it is cheaper here than in a design or after the deployment.
- Dependencies before value: an increment that needs another first waits for it, and the
  plan says why.
- Form before code: what people see or use is planned through the gates of "Sign-offs" of
  `.ai-docs/agency.md`. An increment whose gate is not signed starts with the design
  skill that asks it, never with `/progetta`.
- One-way doors early: a choice that is costly to undo later (the storage, the format of
  kept data, the encryption, the identity of the users) is planned before what builds on
  it.
- Measured where it can be (principle 18): a spec chosen for speed, size or power names
  the benchmark that would show it, or says that none exists yet.
- Evidence before opinion. Every claim of done, partial or missing names its proof: the
  doc of the path, the output of a command, or the code with its `file:line`; and how
  sure it is: verified, reproduced or inferred.
- Current, never from memory (principle 15): an option the plan names is verified at its
  source, at the version the project pins, as "Sources" says.
- Define every technical term the first time you use it.

## Precedence

When two rules conflict, the first wins:

1. A choice of the user: "Decided by: user" in an ADR, "(the user decided)" in a doc.
   Name the better practice and its reason, mark it "user's decision", and do not count
   it as a defect (principle 14).
2. The principles and the design characteristics of the project.
3. The best practice of planning the work of a system, and of the stack of the project.

Never propose or ask again for an option that an ADR rejected, unless its context
changed; then say what changed.

## Sources

Read `.ai-docs/sources.md` before the first source, and every source as it says.
Find the tool of each step yourself, from "Commands" of `CLAUDE.md`, from the files of
the project (its locks, its CI configuration), or from what the machine has; the report
names it.

## The area `.ai-docs`

The area `.ai-docs` plans the skills, the docs and the agents from their measure, in
place of the `README.md`: run when the user asks. The phases read it so:

- Phase 1 reads, beside the docs and the ADRs of the area,
  `.ai-docs/skills/learning.md`; the lines `- Skill:`, `- Level:` and `- Count` of the
  reports since the last plan, with the verdicts and lessons they lead to; the rows of
  "Escapes" of `.ai-docs/skills.md`; the latest evaluations of `.ai-docs/evals/`;
  and the checks of the pull requests and the runs of CI after each merge since the last
  plan, read from the forge.
- Phase 2: the gap is between what the measure shows and what each skill is meant to
  catch: its escapes, the lessons held twice, a subagent that gave nothing, a bar that
  grows while its escapes do not fall.
- Phase 4: each increment is a hypothesis for `/progetta`, with its evidence, never a
  change of its own; what Claude applies alone and what waits for the user is in
  `.ai-docs/skills/learning.md`.

## Phase 1: inventory

- `README.md`, whole: its design characteristics and every spec it lists. A spec of
  `.ai-docs/reports/specs/` the arguments name by path joins them, and its area is
  the area of the run, whether or not its text went into `README.md`.
- `CLAUDE.md`, `.ai-docs/overview.md`, `.ai-docs/principles.md`, and the doc in
  `.ai-docs/code/` of each path the area touches.
- Every ADR in force, from the register `.ai-docs/decisions/README.md` and the status
  of each.
- The open points of every doc: the sections "Open points" of the docs of
  `.ai-docs/`.
- For what people see or use: `.ai-docs/agency.md`, and `.ai-docs/topics/design.md`
  when it exists: what the project supports, and each gate of its "Engagement", signed
  or not. With no brief signed, the first increment of the area is
  `/strategia-definisci`.
- The latest plan of the same area in `.ai-docs/reports/plans/`, the baseline; the
  designs and the audits since it, in `.ai-docs/reports/`. A report is a photo of its
  date: verify each of its facts again.
- The level of this run, by "The level of a run" of `.ai-docs/critique.md`: normal,
  since its order decides what the owner builds next, and never full, since each item
  gets its own design and level when it starts.

## Phase 2: the gap

For each spec of the `README.md` in the area: done, partial or missing, with its
evidence; for partial, what is missing. A spec the code does in another way than the
`README.md` says is a gap too: name both.

## Phase 3: dependencies and conflicts

- For each spec not done: what it needs first (another module, a benchmark, a decision
  of the owner, a gate of the engagement not yet signed), and what needs it.
- The conflicts: between two specs, between a spec and a principle, a design
  characteristic or an ADR in force, and between a spec and the versions of the stack
  the project pins (an option that no longer exists, a package that is not available).
  Each with its evidence.
- The one-way doors among them, by `.claude/skills/revisiona/checklist.md`.

## Phase 4: the plan

- Order the specs not done into increments, by dependency first, then by value over
  effort and risk. Each increment: what it delivers, what it needs, its door, the skill
  that starts it (as the flow of `.ai-docs/skills.md` says) and the level that skill
  would likely run at.
- Argue only the order of the first five increments and each conflict, as "An argued
  choice" of `.ai-docs/README.md` says; write the strongest case for another order, and
  keep yours only if it holds. The choices of each increment are argued by `/progetta`.
- Mark which increments are independent, since they touch different areas, and which
  must wait for each other.
- Then launch one `critic` subagent with the draft of the plan, the `README.md` and the
  bar (`.ai-docs/principles.md`, the register of the ADRs, the checklist), with the
  question beside the bar: does the plan read the `README.md` as it is, no less and no
  more, and does its order hold? Judge its findings, both as `.ai-docs/critique.md`
  says; the plan changes for each accepted one.

## Report

Before you write it, ask each "To decide", and each proposal of "The proposal" of
`.ai-docs/skills/learning.md`, with `AskUserQuestion`, as "To decide" of
`.ai-docs/skills.md` says. Each answer goes into "To decide", beside its question; only
an unanswered one holds the work back. An answer that chooses among real alternatives
gets its ADR in the same turn, before the next question, attacked by a critic as
`.ai-docs/README.md` says. Once the run has ended, the report is never rewritten.

Write it in `.ai-docs/reports/plans/`, by "Reports" of `.ai-docs/README.md`, the
area as subject, or `all`: the title `# Plan of <subject>, YYYY-MM-DD`. Then, in this
order:

1. **Summary**: five lines at most: how far the project is from its `README.md`, the
   three increments worth starting first, and the conflicts to settle.
2. **Gap**: a table of each spec, done, partial or missing, with its evidence.
3. **Conflicts**: each one with its evidence, and your recommendation.
4. **Dependencies**: what needs what, as a short list or diagram.
5. **Plan**: the increments in order, each with what it delivers, its door, its skill,
   its likely level, and whether it is independent of the others; the first five argued.
6. **To decide**: at most five choices for the owner, each with your recommendation and
   the owner's answer: every conflict, and every finding of the critic left to decide.
7. **Independent critique**: as `.ai-docs/critique.md` says, its level first.
8. **Sources**: every source read, with its version or commit and its date. Then what
   you could not verify.

Reply to the user in the language of the user, as `CLAUDE.md` says: the path of the
report, the Summary, the conflicts, the first increments with their skill, the run level
and the count of the critique, and each "To decide" with its answer. End with the next
step, by "The next step" of `.ai-docs/skills.md`: the skill of the first increment,
with the path of this plan and the number of the increment.
