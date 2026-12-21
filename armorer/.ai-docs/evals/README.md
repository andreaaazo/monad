<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The evaluations

How Claude measures what `/revisiona`, `/direzione-critica` and their critics find, on
faults seeded where the answer is known. The counts of a critique say how often a critic
is right, never what it missed: this says what each reader missed (principle 18).

## Why

- A line added to the bar of a skill, with nothing that proves the skill now finds that
  fault, is a test that never failed (principle 4).
- The critics exist because the author judges in its own context; whether the reviewer
  alone finds what its critics find has no other measure.
- A crit rests on what a reader sees in a render, and a render is shrunk before it is
  seen (`.ai-docs/craft.md`, "Renders"): only a fault of known size and place says
  what the crit sees and what it does not.

## What a case holds

| File | What it holds |
| --- | --- |
| `revisiona/seeded.patch` | one change that seeds every fault, as a patch the version control of the project applies, after a header of text it skips |
| `revisiona/expected.md` | the answers: the fault each hunk seeds, its section of the checklist or its principle, its gravity, whether the fast checks and the unit tests find it, and what was verified |
| `direzione-critica/seeded.patch` | one change that seeds every fault of what is seen, in the same shape |
| `direzione-critica/expected.md` | the answers: the fault each hunk seeds, the render and the place that show it, its row of a rubric of `.ai-docs/crit.md` or its principle, its gravity and kind, whether the fast checks and the unit tests find it, and what was verified |

- The commit each patch applies to: written here with its first case, as its full hash. A
  patch on a fixed commit never rots as the code moves.
- This file says nothing of the faults, their number, or which of them the fast checks and
  the unit tests find: the reviewer reads it before the review, and each fact here would
  be a hint.

## A run

The user starts it when the bar of `/revisiona` changes (its skill, its checklist, the
critic, `.ai-docs/critique.md`) or when a case is added: `/revisiona eval` runs at the
full level, with both critics, and `/revisiona eval normal` at the normal one, with one
critic and the whole checklist. The findings the reviewer writes before any reply of a
critic give the light level. A baseline is one run of each, on the same bar.

1. In a scratch copy outside the working tree, check out the commit above, then apply the
   patch there. Never in the working tree, which other sessions share.
2. Review the diff of the clone as any other change, with the fast checks and the unit
   tests of "Commands" of `CLAUDE.md` and `AGENTS.md` run there.
3. The critics get the diff of the clone and their bar, never this folder.
4. Only once the findings are written, open `revisiona/expected.md`, and add the section
   "Eval" of the report: for each seeded fault, whether the reviewer, each critic, or
   the checks found it; the recall of each; and each other finding, judged real or false.
   A finding matches a fault when it names its change and what breaks; a gravity one
   step away from the expected one is said, and is no miss.

The report is `.ai-docs/reports/reviews/YYYY-MM-DD-eval.md`, or `-eval-normal.md`,
compared with the one of the same level before it. A level that misses a fault the level
above it finds, or critics that find nothing the reviewer misses, are a reason to revisit
the levels of `.ai-docs/critique.md`.

## A run of the crit

The user starts it when the bar of the crit changes (`/direzione-critica`,
`.ai-docs/crit.md`, `.ai-docs/craft.md`, the visual critic, the sections "Design
system" and "What is seen" of the checklist) or when a case is added:
`/direzione-critica eval` runs at the full level, with both critics, and
`/direzione-critica eval normal` at the normal one, with the visual critic alone. The
findings the director writes before any reply of a critic give the light level.

1. In a scratch copy outside the working tree, check out the commit of its case, above,
   then apply `direzione-critica/seeded.patch` there.
2. Run the renders of "Commands" of `CLAUDE.md` and `AGENTS.md` there, on the commit and
   on the change, then hold the crit of what is built as of any other change, with the
   fast checks and the unit tests run there.
3. The critics get the renders of the clone and their bar, never this folder.
4. Only once the findings are written, open `direzione-critica/expected.md`, and add the
   section "Eval" of the report: for each seeded fault, whether the director, each
   critic, or the checks found it; the recall of each; and each other finding, judged
   real or false. A finding matches a fault when it names its render and place and what
   is wrong there.

The report is `.ai-docs/reports/crits/YYYY-MM-DD-eval.md`, or `-eval-normal.md`,
compared with the one of the same level before it. A fault that no reader saw at the size
of use, and that one saw in a tile at 1:1, says where a crit must look in tiles. Where
the renders of "Commands" read "none", the crit is not measured: a capture by hand cannot
be made again on a seeded change.

## A new case

- The first case: a handful of faults of the kinds the checklist names, seeded in one
  patch on a commit of the project, each with its row in `expected.md`; at least one the
  checks do not find.
- The first case of the crit: a handful of faults of the kinds `.ai-docs/crit.md`
  names (a pair of colours under the target, a value outside the tokens, a state not
  designed, a near alignment, a default, the longest content cut, a focus hidden), each
  with its row in `expected.md`; at least one the checks do not find, and at least one
  that shows only at 1:1.
- A fault that `/revisiona`, `/direzione-critica` or their critics missed, and the user or
  CI found, becomes a case when it can be seeded on the commit above: a hunk added to the
  patch, and its row in `expected.md`, proposed with the line of the bar and added on the
  user's yes.
- A fault that needs code the commit does not have moves the corpus to a newer commit:
  every hunk is applied again there, checked to apply cleanly, and the checks run again to
  say which of them they find, in `expected.md`.
- A case is worth adding when the checks do not find it: what the checks find, a reader
  finds by running them.

## Open points

- No case yet: until the first one, the recall of `/revisiona` and of
  `/direzione-critica` is not measured.
- The reviewer, and a critic that searches the repo, could read `expected.md` before
  their findings: only words prevent it, and the report says when the reviewer opened it.
