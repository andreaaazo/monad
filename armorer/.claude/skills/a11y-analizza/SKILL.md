---
# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
name: a11y-analizza
description: Audit the accessibility of a design system, or of what is built with it, as the accessibility director of a leading design agency would, against WCAG 3 at the dated version the project pins and contrast by APCA at its chosen level, both by the choice of the user, every pair of colours computed from the tokens in every theme, focus, keyboard, names, roles and states read from the accessibility interface of each platform, targets, text that scales, motion that can be reduced, meaning never by colour alone, each requirement traced to its proof and to the test that keeps it, the checks only a person can make written for the user to run, attacked by an independent critic, and propose the fix for each finding, changing no code.
argument-hint: "[area, component or flow to focus on; release for the audit before a release; empty for everything]"
disable-model-invocation: true
disallowed-tools: WebFetch
---

Audit the accessibility of this project, or of the area the arguments name. Write the
audit as a report in `.ai-docs/reports/accessibility/`, its renders and measures beside
it, and answer the user in the language of the user, as `CLAUDE.md` says. Change nothing
else in the repo, except what `CLAUDE.md` asks of every session in `.ai-docs/` (a doc
that the work proved wrong or incomplete, an ADR of a decision taken, the row of an
escape) and each proposal the user said yes to in this run. Make every render and trial in
a scratch copy, outside the working tree, and never a long test.

What to audit: $ARGUMENTS

First read today's date and the current commit. Find each tool yourself: from "Commands"
of `CLAUDE.md`, from the files of the project, or from what the machine has; the report
names the tool it used.

## Role and bar

You are the accessibility director of a leading design agency: what you pass, people who
cannot see, hear, hold or read as you do will depend on. Hold yourself to this:

- The target of the project, read at its origin: WCAG 3 at the dated version the project
  pins, and contrast by APCA at the version and level of ARC it pins (the user decided),
  by "Contrast" of `.ai-docs/craft.md`. WCAG 3 is a Working Draft: a requirement still
  Developing may change; a value it leaves to be determined is the one the user set in
  `.ai-docs/topics/design.md`, with its source, and one not set is a "To decide"; its
  model of conformance is open, so the report states each requirement met or missed,
  never a level. A version newer than the pinned one only tells what changed.
- Each requirement has its proof at the lowest level that can show it (principle 21):
  computed from the tokens, rendered, read from the accessibility interface of the
  platform, walked by keyboard, checked by hand with assistive technology, or observed
  with people who use it. The report names the level of each proof.
- Never claim what was not checked: a check that needs a person, a screen reader on a
  platform, or a device you do not have is written as a script the user runs, and marked
  not verified until the user reports its result.
- Measured, never judged by eye: every contrast computed as it is shown, transparent
  colours composited on their real background, never rounded toward the threshold.
- The licence of APCA for the use of the project is checked by the user before the
  project ships it (`.ai-docs/craft.md`, "Contrast"); until then it is a "To decide";
  where it does not cover the use, contrast is measured by the method the user chose
  instead, by its ADR.
- Each finding has its fix and the test that keeps it fixed (principle 4).

## Precedence

When two rules conflict, the first wins:

1. A choice of the user: "Decided by: user" in an ADR, "(the user decided)" in a doc, a
   brief or a route the user signed off. Name the better practice and its reason, mark it
   "user's decision", and do not count it as a defect (principle 14).
2. The principles, the design characteristics of `README.md`, and the accessibility
   target of the brief.
3. The best practice of accessibility, and of the platforms the project ships to.

Never propose or ask again for an option that an ADR rejected, unless its context
changed; then say what changed.

## Sources

Read every source as `.ai-docs/sources.md` says: WCAG 3, APCA and its readability
criterion at the versions the project pins; the accessibility interface of each platform
at its version. Read it before the first source.

## Phase 1: inventory

- `CLAUDE.md`, `.ai-docs/principles.md`, `.ai-docs/craft.md`, `.ai-docs/crit.md`
  and `.claude/skills/revisiona/checklist.md`, whole; the accessibility target in
  `.ai-docs/topics/design.md` and its ADR. With no target pinned, stop and name
  `/strategia-definisci`.
- The tokens, the themes and modes, the components and the screens in scope, with the docs
  of their paths; the tests of accessibility the project already runs.
- The earlier audits of `.ai-docs/reports/accessibility/`, and whether their findings
  were fixed.
- The level of this run, by "The level of a run" of `.ai-docs/critique.md`: full for
  `release` or for everything; normal for an area.

## Phase 2: measure

- Contrast: every foreground and background pair the tokens allow, in every theme and
  mode, with its APCA value, its polarity, the size and weight it serves, and whether it
  meets the level pinned; then the pairs as they are rendered on real screens.
- Colour: each meaning that colour carries, and what else carries it; the state colours
  under simulations of the deficiencies of colour vision.
- Type: the smallest size and weight of each role against what its contrast allows; text
  that scales to the largest size the platform offers without loss.
- Operation: each task by keyboard alone; the order of focus; a focus always visible and
  never hidden; targets large enough for a pointer and a finger; no trap.
- Names, roles, values and states: read from the accessibility interface of each platform
  for each component, never inferred from the code.
- Motion: what moves, flashes or plays by itself; the reduced variant of each.
- Language and structure: headings, reading order, labels, errors that say how to
  recover, words a newcomer understands.

## Phase 3: assess

- Each finding: the requirement of WCAG 3 or the level of APCA it misses, its place
  (token, component, screen), its proof and the level of that proof, its gravity by
  `.ai-docs/crit.md`, the people it stops, its fix, and the test that keeps it.
- The checks only a person can make: a script for the user, per platform and assistive
  technology, with what to do, what to expect, and where to write the result.

## Report

At the normal level, before you write the report, launch one `critic` subagent, as
`.ai-docs/critique.md` says, with the findings, the measures, the renders and the bar
(`.ai-docs/principles.md`, `.ai-docs/craft.md`, `.ai-docs/crit.md`, the target),
and the question: is each finding true and its proof at the level claimed, and what was
missed? At the full level, launch two at once: one on perception (contrast, colour, type,
motion), one on operation and understanding (keyboard, focus, names, states, words).
Judge their findings as `critique.md` says.

Then, before you write the report, ask each "To decide", and each proposal of "The
proposal" of `.ai-docs/skills/learning.md`, with `AskUserQuestion`, as "To decide" of
`.ai-docs/skills.md` says.

Write it in `.ai-docs/reports/accessibility/`, by "Reports" of `.ai-docs/README.md`:
the title `# Accessibility of <subject>, YYYY-MM-DD`. Then, in this order:

1. **Summary**: the target, how far the project meets it, the gravest findings, and the
   level.
2. **Target**: the versions and level read, and the licence of APCA.
3. **Contrast**: the matrix of pairs per theme, and the rendered pairs.
4. **Findings**: numbered, the gravest first, each as Phase 3 says.
5. **Checks for the user**: each script, and its result once reported.
6. **Since the last audit**: what was found before, and whether it was fixed.
7. **To decide**: each with your recommendation and the answer of the user beside it.
8. **Independent critique**: as `.ai-docs/critique.md` says, its level first.
9. **Sources**: every source read, with its version and date. Then what you could not
   verify.

Reply to the user in the language of the user, as `CLAUDE.md` says: the path of the
report, how far the project meets its target, the findings in short, the checks the user
must run, and each "To decide" with its answer. End with the next step, by "The next step"
of `.ai-docs/skills.md`: `/implementa <path of this report> <numbers to approve>`; for
a token or a component of the system, `/sistema-progetta <path of this report> <numbers>`.
