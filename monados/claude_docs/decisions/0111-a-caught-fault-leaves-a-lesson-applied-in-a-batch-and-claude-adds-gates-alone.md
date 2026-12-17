<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0111. A fault a critic caught leaves a lesson in its report, applied in a batch by the lane that owns the skills, an escape is written by a session other than the one that erred, and Claude applies alone only an addition to a gate

- Status: Accepted
- Date: 2026-12-17
- Area: `claude_docs`
- Decided by: user

## Context

- On 2026-12-16 the critics of the skills caught about 41 faults that no user saw, and
  the user found one that passed them all; ADR 0103 said only that a miss goes into the
  bar of its skill "in the same turn", by the session that erred, and nothing of the
  faults a critic caught. Nothing summed the counts of the critiques either, so the rule
  of five runs of `claude_docs/critique.md` could not fire.
- The design, its options and its critique:
  `claude_docs/reports/designs/2026-12-16-self-improving-skills.md`, choices 4 and 5.
  The user answered its "To decide" 2 yes, as recommended, on 2026-12-17; this ADR comes
  with its increment 3, beside increments 1, 2 and 5, which add the measure, the shape of
  a report and the retrospective with no decision of their own.
- It changes one line of Q6 of ADR 0103, "a miss written into its bar in the same turn
  (the user decided)": the miss is still recorded in that turn, through the coordinator,
  but written by the lane that owns `.claude/skills/`, by a session other than the one
  that erred. It supersedes none, as ADR 0110
  did not: the template allows "Supersedes" only when an ADR is replaced, and 0103
  decides ten questions, which the lane `claude-docs` splits ("Revisit when" of 0103).

## Drivers

1. The system notices, from principle 11: a fault caught once must not come back unseen.
2. Measured, not assumed, from principle 18: what corrects a skill reads evidence the
   measured run cannot bend.
3. Essential only, from principle 10: a bar grows only where the class is new, since a
   longer bar is followed less.

The user's choices are constraints: `claude_docs/` is Claude's (ADR 0103), the user makes
every commit that leaves the PC, and a skill or a structure changes only when the user
asks (ADR 0103).

## Options

| Option | Notices | Measured | Essential |
| --- | --- | --- | --- |
| Status quo: an escape into the bar, in the same turn, by the session that erred | only the escapes, one a day against about 41 near misses (the design, section 2) | no count read | yes |
| A lesson for each near miss, its gravity read from the reply of the critic; open until a later implementation names it; applied in one batch by the owner lane on the user's yes; Claude alone adds only to a gate | the near misses too, listed by `--due` until closed | gravity from the reply kept whole; counts derived by `--metrics` | a line of a bar only where none covers the class |
| Every accepted finding written into the bar of its skill | yes | no | no: 76 lines in one day, past the 500 lines Claude Code advises for a `SKILL.md` (`skills.md`, "Add supporting files") within a week (inferred) |
| The retrospective classifies the near misses later | yes, late | a session other than the author writes the class | a model reads every report, 50 to 100 kB each (measured on four of 2026-12-16) |
| Automatic rewriting of a bar against its evaluation | yes | optimizes for 7 to 9 cases | runs on every change, a change of structure with no yes |

## Decision

- Chosen: the lesson for each near miss, by the ladder, applied in a batch, and the class
  of what Claude applies alone.
- Why it wins: it learns from the evidence that exists in volume, with the context of the
  run that made it; its gravity is the critic's, so the author cannot lower it to owe
  nothing, and a bar grows only by `bar:`, where no line covers the class. It loses on
  cost: a cell a row, a run of the owner lane per batch, and the checks, which grow with
  the measure, the shape and the hook from 1186 to 2064 lines, against about 250 in the
  design for all five increments (the report of the implementation says where they go);
  accepted because each part replaces a sum nobody made or a rule held by words.
- Details: `claude_docs/skills/learning.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | notices | about 41 near misses and one escape on 2026-12-16, none read for its class | the critics caught nothing |
| Every finding into the bar | essential | "longer files ... reduce adherence" (`memory.md` of Claude Code, the design) | a bar had no cost in adherence |
| The retrospective alone | notices, late, and no check | the runner-up of the design | the lessons of the authors proved wrong more often than right, which the critic of the retrospective samples |
| Automatic rewriting | measured | 7 cases for `/revisiona`, 9 for the coordinator | an evaluation held twenty cases a skill with a stable baseline (inferred) |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The author lowers the gravity to owe no lesson | the gravity is read from the reply of the critic, kept whole | T3 of the design, a planted critique whose reply says important, in the report of the implementation |
| The author writes `work:` to owe nothing | `--metrics` prints the share of each kind for each skill | T1, the counts of the first retrospective |
| A lesson is lost between the lanes | open in its report until a later implementation names it; `--due` lists it at each start of the coordinator | T1 and T3 |
| The bars grow past their limits | `bar:` only where no line covers the class; `claude_docs/checks` fails on a `SKILL.md` over 500 lines | a planted long `SKILL.md`, red, in the report of the implementation |
| A change shown as an addition weakens a gate | the critic of each diff, by "the fidelity of its docs"; a removed line of a bar shows in the diff | the critic; none by a check: a hope |

## Confirmation

- `claude_docs/checks` fails from 2026-12-18 on a grave accepted finding with no lesson,
  on a lesson of no known kind, on a row with no gravity in a reply, on a line Count
  whose findings are not the rows of its reply, but for a mutation trial, and on a
  `held:` that names no file; `--due` lists each open lesson. The class of what Claude
  applies alone has no check: the critic of each diff reads it.

## Critique

- `claude_docs/reports/reviews/2026-12-17-implementation-self-improving-skills.md`,
  "Independent critique", on the diff of increments 1 to 5. The strongest objection: the
  author could still owe no lesson for a grave finding by leaving its row out of the
  verdicts (finding 3), accepted; a grave row of a reply with no row in the verdicts is
  now a fault of `claude_docs/checks`. That this ADR changes a line of ADR 0103 and
  supersedes none (finding 7) went to the user, who kept it so on 2026-12-17, with a rule
  of "When to write what" of `claude_docs/README.md` for one line of a decision changed.
- `claude_docs/reports/reviews/2026-12-17-implementation-lane-self-improve-2.md`, on the
  line Count held to its reply: a mutation trial escapes it (finding 2), accepted, an
  open point of `claude_docs/skills/learning.md`.

## Consequences

- Each report at the normal and full levels writes one cell more a row; a batch of
  lessons is one run of the owner lane, on the user's yes.

## Revisit when

- The first retrospective of `claude_docs` reads the lessons of its period, and finds
  them wrong more often than right.
