<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# How the skills learn

A part of `.ai-docs/skills.md`: how the skills measure their work, how a fault caught
or missed corrects them, and what Claude changes alone (ADR 0001).

## The terms

- A *near miss*: a fault a critic caught, accepted, of gravity blocking or important in
  the reply of the critic, which no user saw.
- An *escape*: a fault that passed every gate of the skills and was found later, by the
  user, by CI, or in a deployment.
- A *lesson*: what a near miss changes beyond its work, in the column Lesson of the
  verdicts of its report, by the kinds of `.ai-docs/critique.md`.
- The *ladder* of controls, after the hierarchy of controls of safety engineering
  (NIOSH, not read): a line of a bar, words; a case of an evaluation, the fault seen when
  it comes back; a test, which fails on its class; the tool taken away, which
  `disallowed-tools` holds only for the turn that starts the skill. Each rung costs
  more and holds more.

## The measure

- Each report of a skill names its skill, `- Skill: /<name>`, and follows the numbered
  items of the "Report" of that skill, or of its mode (`.ai-docs/README.md`, "Reports").
- No tool sums the runs: the retrospective reads the lines `- Skill:`, `- Level:` and
  `- Count` of the reports, then the verdicts it needs. Nothing is stored, so nothing
  drifts (principle 9).
- Counts, not rates: a system that writes its own grade learns to grade well (Goodhart's
  law), and the runs are few. So it reads only what the measured run cannot bend after the
  fact: the reply of the critic kept whole, the history of the repository, and the escapes
  the user, CI or a deployment found. The verdicts are still the author's; a rejection
  needs counter-evidence and a round with the critic (`.ai-docs/critique.md`).
- The cost of a run is in its requests times its context, not in its output: each request
  reads the whole context from the cache, and writes what is new once; so each run holds
  fewer requests and less context: one increment a session, only the lines it needs.

## The lessons

- An accepted finding of gravity blocking or important owes a lesson, held by words: the
  retrospective looks for a row without one.
- `bar:` only when no line of the bar covers the class, and with the case that proves it,
  or why none can be seeded: a line that nothing proves is a test that never failed
  ("Why" of `.ai-docs/evals/README.md`). When a line covers it, the lesson is
  `held:` with that file in backticks: the skill did not follow its bar.
- A `held:` on a file that already holds a `held:` for the same class, in an earlier
  report, asks the next rung of the ladder, since words already failed there.
- `work:` is a fact of this work alone, of no class. The retrospective counts the share
  of each kind, so a skill that writes `work:` to owe nothing shows there.
- A `bar:`, and a `held:` that asks a rung, end in a proposal, by "The proposal".

## The proposal

Claude proposes every change that improves a skill or the rules of every session, and the
user chooses (ADR 0001). Nothing in a bar, in `CLAUDE.md` or in `AGENTS.md` changes
without that yes.

- Before the report of the run is written, or in the turn that heard of an escape, each
  proposal gives:
  - where it goes: the bar of the skill whose work held the fault, the one whose critic
    caught it or that let it pass (its `SKILL.md`, or the checklist of `/revisiona`);
    `CLAUDE.md` and `AGENTS.md` when every session must follow it; for `/revisiona` and
    `/direzione-critica`, a case of `.ai-docs/evals/` beside its line, or why none can be
    seeded;
  - the text, word for word, as it would be written there, the shortest that would have
    caught the fault;
  - the fault it would have caught, with its row in the report or its escape.
- It is asked with `AskUserQuestion`, beside the "To decide" of the run and before the
  report is written ("To decide" of `.ai-docs/skills.md`): add it, add it changed, or
  leave it out.
- On a yes, Claude writes it in that run, and the report names it in its "To decide"; on
  a no, the report keeps the proposal and the answer there, and the same class is
  proposed again only when it comes back, naming the earlier one.

## The escapes

- When the user shows a fault a skill let pass, the session that hears of it writes its
  row of "Escapes" of `.ai-docs/skills.md`, with the date, in the column of its
  detector, and proposes the line that would have caught it, by "The proposal".
- A fault of CI or of a deployment goes to `/sre-indaga`: once its root cause is known,
  its postmortem names the skill that let it pass, writes the row, and proposes.

## What Claude applies alone

A rule, not a judgment: every text change is reversible in version control, so
reversibility separates nothing, and an author cannot judge its own change safe. What
separates changes is whether their failure is silent and how far it reaches.

| Alone | Proposed, on the user's yes |
| --- | --- |
| a fact of `.ai-docs/`: the doc of a path, a topic, a report, the row of an escape | every change that improves a skill or the rules of every session: a line of a bar, a line of `CLAUDE.md` and `AGENTS.md`, a case of an evaluation, a rung of the ladder; removing or weakening any gate; a new skill; a structure; the levels; anything that raises the cost of each run; a choice of the user |

The review of the change holds it, by "the fidelity of its docs" (`.ai-docs/critique.md`,
"The brief"), and a line of a bar, of `CLAUDE.md` or of `AGENTS.md` shows in the diff.

## The retrospective

- `/staff-pianifica` plans the area `.ai-docs` from the measure, when the user asks:
  the lines of the reports, the escapes, the evaluations, and the results of CI on the
  default branch and on the pull requests, read through what the forge offers. Each of
  its proposals is a hypothesis for `/progetta`, then the user.

## Open points

- Only the review reads the reports: a grave finding left out of the verdicts, a count that
  differs from its reply, a lesson missing. The first retrospective samples the reports
  for them.
