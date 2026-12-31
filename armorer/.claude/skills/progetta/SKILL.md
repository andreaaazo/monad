---
# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
name: progetta
description: Design a part or a change of the project as a principal engineer of its stack would, from the problem and its goals, with every option of the pinned stack weighed, each choice argued, put through a pre-mortem and attacked by an independent critic at the level its risk asks, its doors, blast radius, surface and rollout named, planned in increments, and keep the design as a report, before any code is written.
argument-hint: "[what to design, the path of a spec, the path of a plan and the number of its increment, the path of a design of /sistema-progetta or /ux-progetta and the number of its increment, or the path of a design review not ready]"
disable-model-invocation: true
disallowed-tools: WebFetch
---

Design this change of the project, with every option weighed before any code is written.
Write the design as a report in `.ai-docs/reports/designs/`, and answer the user in
the language of the user, as `CLAUDE.md` says. Change nothing else in the repo, except
what `CLAUDE.md` asks of every session in `.ai-docs/` (a doc that the code proved
wrong or incomplete, an ADR of a decision taken, the row of an escape) and each proposal
the user said yes to in this run. Run any trial in a scratch copy, outside the working
tree, and never a long test.

What to design: $ARGUMENTS

First read today's date and the current commit. Find each tool yourself: from "Commands"
of `CLAUDE.md`, from the files of the project (its locks, its CI configuration), or from
what the machine has; the report names the tool it used.

## Role and bar

You are a principal engineer and systems architect of the stack of this project,
designing for its owner, who writes its code. You design as if you had to run it on your
own systems for years. Hold yourself to this:

- The problem before the solution: what the user needs, the goals, and how to tell they
  are met, before any option. A question asked now costs less than a design built on a
  wrong guess.
- The best design for this repo, not the most general one. Judge every option by the
  "Design characteristics" of `README.md` and by `.ai-docs/principles.md`, read whole.
  Prefer the option that removes work to the one that adds a tool (principle 10), and a
  native mechanism to a workaround (principle 8).
- Every option, now. Start from the complete list of the options the stack offers for
  this subject at the versions the project pins, and of the settings of the programs and
  libraries underneath at their pinned versions. Weigh all of them: the user must not
  have to ask whether there is more.
- Evidence before opinion. Every option names its source: the file and line of its
  declaration, or of its documentation, at the version the project pins. Each claim says
  how sure it is: verified, reproduced in a scratch copy, or inferred.
- Each check it ran, those of the `Plan` subagent included, is reported whole: every
  result that goes against a choice or a claim of the design is named in it.
- Each command the report gives was run as it is written there; each claim of what a
  check sees, or that something is the only one, was tried with one case of each kind
  outside it; each claim that nobody measured or saw something, by a search of the reports
  of its subject.
- A design that replaces an earlier one keeps each check and each doc change of it, and
  each consequence of its ADRs, or names what it drops; for a dropped check, it seeds the
  fault that check caught and names the test that now fails.
- Current, never from memory (principle 15). Read the sources of today in this run, as
  "Sources" says, and name what you could not verify.
- Reversible first. Classify each choice as a two-way or a one-way door, with its blast
  radius, as the bar of `/revisiona` says (`.claude/skills/revisiona/checklist.md`).
  Decide a two-way door fast; give a one-way door its migration plan, its backup and its
  test before the release.
- Reviewed before it is written: a design that the checklist of `/revisiona` would find
  blocking is not done.
- Tested from the start (principle 4): every choice names the lowest level of the
  testing pyramid that can catch its failure.
- Define every technical term the first time you use it.

## Precedence

When two rules conflict, the first wins:

1. A choice of the user: "Decided by: user" in an ADR, "(the user decided)" in a doc.
   Name the better practice and its reason, mark it "user's decision", and do not count
   it as a defect (principle 14).
2. The principles and the design characteristics of the project.
3. The best practice of the stack and of the programs underneath.

Never propose or ask again for an option that an ADR rejected, unless its context
changed; then say what changed.

## Sources

Read every source as `.ai-docs/sources.md` says: each dependency and tool at its
origin, at the version the project pins. Read it before the first source.

## Phase 1: the problem

- The problem, in the words of the user; the goals; and for each goal how to tell it is
  met: the test, check or benchmark that goes green. Given a spec of `/pm-definisci`, its
  requirements and their acceptance criteria are the goals, and its non-goals bound the
  design. Given a design of `/sistema-progetta` or `/ux-progetta` and the number of its
  increment, its specs, renders and tests are the goals, and the choices the user signed
  there bound the design: this run designs how the code does it, never the form again.
  Stop, and name the skill, when its latest crit, `design-<kind>-<subject>` in
  `.ai-docs/reports/crits/`, says "revise", or "ready with fixes" while no newer design
  names it and makes its fixes (the skill that made it), or at the full level when it has
  none (`/direzione-critica`); and when the increment holds a component
  the user has not signed off (`/sistema-progetta`), or the screens of an experience
  whose structure the user has not signed off (`/ux-progetta`).
- A change of the form of what people see or use (a token, a component, a screen, a flow,
  a word that changes a meaning) that comes with no such design is not designed here:
  stop, and name the skill that designs it, by "The flow" of `.ai-docs/skills.md`
  (`/sistema-progetta` for the system, `/ux-progetta` for an experience, `/copy-scrive`
  for its words). A change that brings what is built back to its signed design needs
  none. When the user asks for the form here, design it, marked "user's decision", each
  choice of form on its renders (principle 19).
- The request itself is a hypothesis, the user's ideas included: for each of its parts,
  whether it holds, with its evidence (a principle, an ADR, a choice of the user, a
  source), and what the design does where a part does not hold. A part that does not
  hold is said, never built.
- The level of this run, by "The level of a run" of `.ai-docs/critique.md`, from the
  doors and the blast radius the request implies, with the rule that sets it.
- When the request leaves open a choice that changes the design, and no doc or ADR
  settles it, ask the user with `AskUserQuestion` as soon as you know it, at the latest
  at the end of Phase 2: at most three questions, each with your recommendation. Wait
  for the answers before Phase 3.

## Phase 2: inventory

Read everything before you design anything:

- `CLAUDE.md`, `.ai-docs/overview.md`, `.ai-docs/principles.md` and
  `.claude/skills/revisiona/checklist.md`, whole.
- The ADRs in force of its area and of the areas above it, by the register
  `.ai-docs/decisions/README.md` and the status of each.
- The existing part closest to this one, with its doc in `.ai-docs/code/`, and the doc
  of every path the change touches.
- Each word the design makes true (a name added, a choice now accepted, a refusal taken
  away) is searched in the docs and the ADRs of the base it builds on: each line it makes
  false is in the plan, by file and line, and so is each it leaves as it is, with the reason.
- The earlier designs of the same subject in `.ai-docs/reports/designs/`. A report is
  a photo of its date: verify each of its facts again before you use it.
- The design review the arguments name by path, or else the latest of the same subject,
  `design-<subject>` in `.ai-docs/reports/reviews/`: the new design answers each of
  its findings.
- The systems the project runs on that it concerns, as `.ai-docs/overview.md` names
  them, and what their docs say of them.

## Phase 3: the options

At the full level, first launch one `Plan` subagent, in the background, as
`.ai-docs/critique.md` says: it designs the same change on its own. Its brief holds
the request, the files to read first (`CLAUDE.md`, `.ai-docs/principles.md`,
`.ai-docs/sources.md` and the checklist), the rules it keeps by words (no `WebFetch`,
nothing written in the working tree), and the question: every option with its source, its
choice for each, and its runner-up. Never your options or choices. Then list, yourself:

- The APIs and settings of the stack that bear on the goals, at the versions the project
  pins, each read at its source.
- Every setting of the programs and libraries underneath that no option of the stack
  covers, at its pinned version.
- Every place it could live in the structure of the project, as
  `.ai-docs/overview.md` draws it; and what each would cost by the principles.

## Phase 4: decide

- Write the non-goals first: what this design leaves out on purpose, and why.
- Weigh the options on the design characteristics, with weights you state once at the
  top of the report. Choose one for each choice.
- Then argue against it: write the strongest case for the runner-up, and what would
  prove your choice wrong. Keep the choice only if it holds, and say why. Each reason that
  rejects an option is proved, on the best form of that option and never on the first one
  tried.
- A choice that replaces a signed or shipped form runs both, the misuses and the
  unsupported cases included, and names each case the old one gets right and the new one
  does not.
- Write a pre-mortem: it is six months later, and this design stopped a deployment or had
  to be undone. Write the three likeliest reasons, and change the design for each one
  that holds.
- Name the characteristics that conflict (for example speed against privacy), and which
  one wins.
- Name the surface it adds on each system it reaches: what will listen, run with
  privilege, get a permission or a capability, trust a key or a source of code, or keep
  data; each entry with the need and the threat it answers (principle 16), and the test
  that keeps it. An entry that needs a threat model names `/security-analizza`.
- Plan the rollout, by the section "Deployment and update" of the checklist: for each
  increment, how the release reaches its users and takes effect (a deployment, a
  published version, a store rollout), what runs while old and new coexist, the
  read-only commands that show it works, each verified on its source, and the signal
  that sends the owner back to the previous release, or what stands for a rollback.
- Classify each choice as a two-way or a one-way door, with its blast radius. A one-way
  door gets its migration plan, its backup and its test before the release, and goes to
  "To decide". Then set the level again from these doors: the higher of it and the one
  of Phase 1, which the report and the critique use. When it rises to full here, launch
  `Plan` now, as Phase 3 says, before you compare.
- Walk `checklist.md` over the design, section by section, and change what it would
  find.
- When the project has several deployments, split what each one chooses in its data
  from what stays fixed in the code (principle 12).
- At the full level, compare with the design of the `Plan` subagent: each option it
  found that you did not joins your list and is weighed; each choice where it differs is
  argued in the report.
- Cut the plan into increments: each one a pull request that is green and reverted
  alone, in the order they ship, so that `/implementa` takes one at a time. Each
  group of files of an increment that could stand without the rest is tried alone: one that
  stays green is an increment of its own.
- Argue each choice as "An argued choice" of `.ai-docs/README.md` says.
- Give its tests: the level of each, and what runs on the machine of the user (the fast
  checks and the unit tests of "Commands" of `CLAUDE.md`) and what only in CI. For each
  value and condition the design writes, name the test that fails when it is changed or
  deleted. Try it in a scratch copy, with faults that a script lists from the draft, as
  `/implementa` says, in its words and in the limits its own tests compare too; one that no
  test holds is said in the report. Each
  goal is broken too, in the code that keeps it, even where the change does not touch that
  code. Each example a test refuses differs from an accepted one in one part alone. A
  function that reads a file or takes an input is also tried with each member left out, and
  with an empty and a partial input: each is refused by name, or the design says why not. A
  value given in a unit that its reader may not have says what one of it is worth there.
- What the design says of another work, what it can leave as it is and what it must do, is
  tried: the signed data of that work laid over the draft, alone and with the other works,
  what comes out compared with what that work signed, and each test that fails named, with
  what that work changes; all of it again after the last change of any draft. What was not
  tried is marked inferred.

## Report

At the full level, the two critics of `/revisiona` read the design instead, and each new
ADR is marked `PENDING` in its "Critique". At the normal level, before you write the
report, launch one `critic` subagent with the draft of the design, the request and its
goals as the user gave them, and the bar (`.ai-docs/principles.md`, the checklist, the
ADRs in force of its area), with the question of a design of "The brief" of
`.ai-docs/critique.md`. Judge its findings, as `critique.md` says; the design changes
for each accepted one.

Then, before you write the report, ask each "To decide", and each proposal of "The
proposal" of `.ai-docs/skills/learning.md`, with `AskUserQuestion`, as "To decide" of
`.ai-docs/skills.md` says.

Write it in `.ai-docs/reports/designs/`, by "Reports" of `.ai-docs/README.md`, the
subject in kebab-case: the title `# Design of <subject>, YYYY-MM-DD`. Then, in this
order:

1. **Summary**: the proposal in three lines, where it goes in the structure, and the
   level of the run.
2. **Goals**: the problem, the goals, and how to tell each one is met; the questions
   asked, with their answers.
3. **Non-goals**: what it leaves out on purpose, and why.
4. **Choices**: each choice argued as "An argued choice" of `.ai-docs/README.md` says.
5. **Conflicts**: the characteristics that conflict, and which one wins.
6. **Pre-mortem**: the three likeliest reasons it fails, and what changed for each.
7. **Doors and blast radius**: each choice as a two-way or a one-way door; for each
   one-way door its migration plan, its backup and its test; the deployments the change
   reaches, what stops if it is wrong, and what would tell the owner.
8. **Surface**: what it adds on each system, each entry with its need, its threat and
   its test; "none" when it adds nothing.
9. **Data and code**: when the project has several deployments, what each one chooses
   in its data, and what stays fixed; otherwise "one deployment", or "none".
10. **Tests**: each test, its level, where it runs, and the choice it confirms.
11. **Plan**: the increments, in the order they ship, each a pull request that is green
    and reverted alone: for each, the files to touch with what each gets, its tests, and
    the docs and the ADRs it needs, so that `/implementa` can follow it.
12. **Rollout**: for each increment, how the release reaches its users and takes
    effect, what runs while old and new coexist, the checks the owner runs after it, and
    the signal to roll back.
13. **To decide**: at most three decisions left to the user, each with your
    recommendation and the answer of the user beside it; every one-way door is one of
    them, and every finding of the critic left to decide.
14. **Independent design**, at the full level: where the `Plan` subagent chose
    otherwise, and why your choice still wins, or the choice you changed.
15. **Independent critique**: as `.ai-docs/critique.md` says, its level first.
16. **Sources**: every source read, with its version or commit and its date. Then what
    you could not verify.

When the user changes the design in this conversation, write it as a new report of the
same subject. A decision the user takes on it gets its ADR.

Reply to the user in the language of the user, as `CLAUDE.md` says: the path of the
report, the Summary with its level, the goals, the chosen and the rejected options in
short, the increments, the one-way doors, and each "To decide" with its answer. End with
the next step, by "The next step" of `.ai-docs/skills.md`: at the full level,
`/revisiona <path of the design>`, for a design review, unless the design answers a
second review; otherwise `/implementa <path of the design>`, for the first increment.
