<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The evaluations

How Claude measures what `/revisiona` and its critics find, on faults seeded where the
answer is known. The counts of a critique say how often a critic is right, never what it
missed: this says what each reader missed (principle 18). The decision is ADR 0098.

The routes of the coordinator have their own test, in `lead-coordina/`, whose README
says how it runs; this file holds nothing of its cases.

## Why

- A line added to the bar of a skill, with nothing that proves the skill now finds that
  fault, is a test that never failed (principle 4).
- The critics exist because the author judges in its own context; whether the reviewer
  alone finds what its critics find has no other measure.

## What is here

| File | What it holds |
| --- | --- |
| `revisiona/seeded.patch` | one change that seeds every fault, as `git diff` writes it, after a header of text that `git apply` skips |
| `revisiona/expected.md` | the answers: the fault each hunk seeds, its section of the checklist or its principle, its gravity, whether the tasks find it, and what was verified |

- The commit the patch applies to: `19916448e16f5be2d4a5f736c0fc0001f534c942`. A patch on
  a fixed commit never rots as the code moves.
- This file says nothing of the faults, their number, or which of them the tasks find:
  the reviewer reads it before the review, and each fact here would be a hint.

## A run

The user starts it when the bar of `/revisiona` changes (its skill, its checklist, the
critic, `claude_docs/critique.md`) or when a case is added: `/revisiona eval` runs at the
full level, with both critics, and `/revisiona eval normal` at the normal one, with one
critic and the whole checklist. The findings the reviewer writes before any reply of a
critic give the light level. A baseline is one run of each, on the same bar.

1. In the scratchpad, clone the repo and check out the commit above, then
   `git apply` the patch there. Never in the working tree, which other sessions share.
2. Review the diff of the clone as any other change. The tasks run there through their
   scripts, `bash scripts/test/unit` and `bash scripts/flake/check` of the clone, since
   a clone in the scratchpad has no trusted config of mise.
3. The critics get the diff of the clone and their bar, never this folder.
4. Only once the findings are written, open `revisiona/expected.md`, and add the section
   "Eval" of the report: for each seeded fault, whether the reviewer, each critic, or
   the tasks found it; the recall of each; and each other finding, judged real or false.
   A finding matches a fault when it names its change and what breaks; a gravity one
   step away from the expected one is said, and is no miss.

The report is `claude_docs/reports/reviews/YYYY-MM-DD-eval.md`, or `-eval-normal.md`,
compared with the one of the same level before it. A level that misses a fault the
level above it finds, or critics that find nothing the reviewer misses, are what ADR
0098 names to revisit it.

## A new case

- A fault that `/revisiona` or its critics missed, and the user found, becomes a case
  when it can be seeded on the commit above: a hunk added to the patch, and its row in
  `expected.md`, in the same turn as the line it adds to the bar (ADR 0098).
- A fault that needs code the commit does not have moves the corpus to a newer commit:
  every hunk is applied again there, checked with `git apply --check`, and the tasks
  run again to say which of them they find, in `expected.md`.
- A case is worth adding when the tasks do not find it: what the tasks find, a reader
  finds by running them.

## Open points

- The reviewer, and a critic that searches the repo, could read `expected.md` before
  their findings: only words prevent it, and the report says when the reviewer opened
  it. The first run is in the "Open points" of `claude_docs/skills.md`.
