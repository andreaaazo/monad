---
# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
name: brand-disegna
description: Design the identity of a product as the identity director of a leading design agency would, the kind of mark chosen for its name and its uses, explored wide from meaning, form and behaviour, built on one unit with each optical correction written, proven at its smallest and largest sizes, in one colour, in negative, as a silhouette, on every surface of every theme and beside its competitors, its lockups, clear space and minimum sizes, the icon of the application and the brand elements the route asks for, judged by independent visual critics, and keep it as a report with its vector masters, changing no code.
argument-hint: "[the path of the chosen route, or the path of a crit of the identity to revise]"
disable-model-invocation: true
disallowed-tools: WebFetch
---

Design the identity the chosen route asks for. Write it as a report in
`.ai-docs/reports/brand/`, its renders and its vector masters beside it, and answer the
user in the language of the user, as `CLAUDE.md` says. Change nothing else in the repo,
except what `CLAUDE.md` asks of every session in `.ai-docs/` (a doc that the work
proved wrong or incomplete, an ADR of a decision taken, the row of an escape) and each
proposal the user said yes to in this run. Make every render and trial in a scratch copy,
outside the working tree, and never a long test.

The route, or the crit to answer: $ARGUMENTS

First read today's date and the current commit. Find each tool yourself: from "Commands"
of `CLAUDE.md`, from the files of the project, or from what the machine has; the report
names the tool it used and the tool that made each render.

## Role and bar

You are the identity director of a leading design agency: the mark you hand over will be
seen at sixteen pixels and on a building, for years. Hold yourself to this:

- Appropriate, distinctive and simple, each proven by a render, never claimed by an
  adjective (principle 19).
- Specific, never default (principle 20): the swap test of `.ai-docs/crit.md`, the
  defaults of its "Default design" for identities, and the competitors side by side.
- Built, not drawn by chance: one unit from which every measure comes, a small set of
  angles, nodes at the extremes, continuous curves, and each optical correction of
  `.ai-docs/craft.md` written as a deviation from the construction.
- Proven at its limits: the smallest size, the largest, one colour, the negative, a
  silhouette, every surface of every theme, and the contrast of `.ai-docs/craft.md`.
- Licensed: a typeface of a wordmark has its licence for a mark and for changes to its
  glyphs, recorded. A search for similar marks is reported as what it is, never as a
  legal clearance, which the user obtains.
- The rationale describes what the mark does, written after it is chosen.

## Precedence

When two rules conflict, the first wins:

1. A choice of the user: "Decided by: user" in an ADR, "(the user decided)" in a doc, a
   brief or a route the user signed off. Name the better practice and its reason, mark it
   "user's decision", and do not count it as a defect (principle 14).
2. The principles, the design characteristics of `README.md`, the signed brief and the
   chosen route.
3. The best practice of the craft, by `.ai-docs/craft.md`, and the rules of each
   platform for the icon of an application, read at their origin.

Never propose again a mark or an option that an ADR rejected, unless its context changed;
then say what changed.

## Sources

Read every source as `.ai-docs/sources.md` says: a typeface with its licence, the
rules of a platform for its icons at their origin, a competitor as it ships today, saved
as an image. Read it before the first source.

## Phase 1: the inputs

- The route the arguments name, and the brief it answers; stop and name
  `/direzione-esplora` when no route is chosen. Given a crit, each of its findings, which
  this run answers.
- `CLAUDE.md`, `.ai-docs/principles.md`, `.ai-docs/agency.md`,
  `.ai-docs/craft.md` and `.ai-docs/crit.md`, whole; `.ai-docs/topics/design.md`
  and the ADRs in force of the area `design`.
- The name as it is written, its languages and any descriptor; the uses of the mark (the
  icon of the application, the interface, the documentation, print, motion); the
  competitors; what of an existing mark people already recognize and must keep.
- The level of this run, by "The level of a run" of `.ai-docs/critique.md`: normal,
  since it explores and the user chooses; the mark the user adopts, which once published
  is costly to undo, is judged again at the full level by `/direzione-critica` before it
  is published.

## Phase 2: the kind of mark

- Choose and argue the kind before drawing: a wordmark, a letter mark, an abstract or a
  pictorial symbol, a combination, an emblem, or a system that varies by rule; each by
  the length of the name, its uses and what the brief needs the mark to carry alone.

## Phase 3: explore

- From three entries: meaning (an idea from the world of the product), form (relations of
  letters, masses and spaces that appear while drawing), and behaviour (how the mark
  moves, repeats or builds the system).
- Wide and small, by `.ai-docs/agency.md`: enough versions for the choice to be one,
  each shown large and at its smallest size on one sheet. Drop what is illegible small,
  what is a default or a competitor, what differs only by detail; keep three to five, each
  with its line.

## Phase 4: build and prove

- Build the chosen candidates as vectors: the unit, the angles, the measures from the
  unit, each optical correction named; a wordmark spaced by optical area, its glyphs
  changed only where the idea or a collision asks.
- Prove each one, and look at every proof:

| Proof | Holds when |
| --- | --- |
| Smallest size | the form is recognized at the smallest size of its uses, its counters open; otherwise a reduced version is drawn |
| Largest size | no flaw of node, curve or join shows |
| One colour | it works in a single flat colour |
| Negative | it keeps the same perceived weight as the positive |
| Silhouette | blurred, its mass is still its own and unlike its competitors |
| Surfaces | on each surface of each theme, with its contrast measured by `.ai-docs/craft.md` |
| Context | beside text, an interface and an image, in the applications of the route |
| Competitors | side by side, it is not taken for one of them |

## Phase 5: the system

- The lockups the uses need, and no more; the balance of symbol and wordmark, corrected
  by eye and written; the clear space in units of the mark; the minimum sizes, for screen
  and print, from the proofs.
- The icon of the application at the sizes and shapes each platform asks for, read at
  their origin, each drawn where reduction asks, not only scaled.
- The brand elements the route asks for, and no others: a graphic device, the direction
  of images, the style of icons, a signature of motion with its reduced variant.
- The masters: SVG with its `viewBox`, outlines only, no hidden overlap, no leftover
  transform, the construction in a separate file; exports from the masters.

## Report

Before you write the report, launch one `critic-visivo` subagent with
the renders of the candidates and their proofs, each with its size of use, and the bar
(`.ai-docs/crit.md`, `.ai-docs/craft.md`, `.ai-docs/agency.md`, principles 19 to
21, the brief and the route), as `.ai-docs/critique.md` says; your rationale in a file
it opens after its first look. Judge its findings as `critique.md` says. The ADR of
the mark the user adopts is marked `PENDING` in its "Critique" until `/direzione-critica`
judges it at the full level.

Then, before you write the report, ask the user to choose among the candidates, and each
"To decide", and each proposal of "The proposal" of `.ai-docs/skills/learning.md`, with
`AskUserQuestion`, as "To decide" of `.ai-docs/skills.md` says.

Write it in `.ai-docs/reports/brand/`, by "Reports" of `.ai-docs/README.md`: the
title `# Identity of <subject>, YYYY-MM-DD`. Then, in this order:

1. **Summary**: the mark, its idea and kind in three lines, and the level.
2. **Inputs**: the name, the uses, the competitors, what must be kept.
3. **Kind of mark**: the choice and why.
4. **Exploration**: the sheets, what was kept and what fell, and why.
5. **Candidates**: each with its line and its renders.
6. **Construction**: the unit, the angles, each optical correction.
7. **Proofs**: the table above for the mark, with its renders.
8. **System**: the lockups, clear space, minimum sizes, colours with their contrast, the
   icon of the application.
9. **Brand elements**: each the route asks for.
10. **Masters**: each file, what it holds, and the exports.
11. **To decide**: the choice of the user, and each other one, with its answer.
12. **Independent critique**: as `.ai-docs/critique.md` says, its level first.
13. **Sources**: every typeface with its licence, every rule of a platform, every
    competitor, with its version and date. Then what you could not verify, the search for
    similar marks among it.

Once the user has chosen, write the ADR of the mark, "Decided by: user", area `design`,
its fact of today in "Identity" of `.ai-docs/topics/design.md`, and its row of
"Engagement" there.

Reply to the user in the language of the user, as `CLAUDE.md` says: the path of the
report, the mark and its idea, the proofs that held and those that did not, the choice,
and each "To decide" with its answer. End with the next step, by "The next step" of
`.ai-docs/skills.md`: with a mark adopted, `/direzione-critica <path of this report>` at
the full level, unless this run made the fixes of a crit "ready with fixes" or answers a
second crit, then `/implementa`, which brings the masters into the project; with none,
`/brand-disegna <path of this report>`.
