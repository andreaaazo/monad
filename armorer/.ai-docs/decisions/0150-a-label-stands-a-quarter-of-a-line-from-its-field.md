<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0150. A label stands a quarter of a line from its field

- Status: Accepted. The user confirmed it, 2026-12-31 (ADR 0170)
- Date: 2026-12-26
- Area: `design`
- Decided by: the manager session, on the user's explicit delegation of 2026-12-26

## Context

- ADR 0083, decided by the user, gives four distances, and puts a label half a line, 14 px, from its field: `space.within`.
- 14 px is also the distance between two parts of one thing, so a label over its field is as far from it as from anything else near. The designs of 2026-12-26 drew it at 7 px, and used the same 7 px between a mark and its word and between a menu and its row. The first crit asked for a name of that value and decided `space.within-small` (its "Decisions", 5); no decision said that it changes ADR 0083 (finding 12 of the second).

## Drivers

1. What belongs together is seen before it is read, from the signed idea (ADR 0080).
2. A group is told from the next by at least twice its widest gap, from ADR 0081.
3. Few distances, from principle 10.

## Options

| Option | Seen together | Twice, to the next | Values |
| --- | --- | --- | --- |
| Status quo: half a line, 14 px | less: 14 px says "one thing", and not "one control" | yes: 28 for 14, exactly twice | four |
| A quarter of a line, 7 px, with a role of its own (chosen) | yes | yes: 28 for 7, four times | five |
| 7 px written by hand where it is needed | yes | yes | four, and a number no token holds |

## Decision

- Chosen: `space.within-small`, a quarter of the line of the medium, for **the parts of one control**: a label and its field, a mark and its word, a menu and the row it is about. `space.within` keeps the parts of one thing: a claim and its proof, a name and its value, an edge and the text it holds.
- It wins over ADR 0083 on the distance of a label and of a ring from its words, and on the number of the distances. Its other values, its names and the half line of a claim hold. **It changes a distance that the user decided:** the user looks at it again at the sign-off of the foundations, and until then can take it back.
- Why it wins: it meets the first two drivers with one rule more, "a quarter", from the same line. It loses on the third.
- Details: `.ai-docs/topics/design/space.md`, "The rules".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Half a line for a label too | driver 1 | a judgement: the two were not drawn side by side. The form at 7 px is `files-after-light-1440-add.png` of the design | people took a label for the end of the field over it |
| A number by hand | principle 12 | none needed | there were one place alone |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| Somebody uses it between two things, as a way to pack a page | its words say "of one control" | `audit.mjs` of the design reads the distance of a name from its value; no check reads the role in a product |
| At 7 px the mark and its word are one target, and the two targets of two choices touch | each is 44 px high | the audit fails on a target under 44 px |

## Confirmation

- None in code yet: a test holds that each distance is ¼, ½, 1, 2 or 4 lines of its medium.

## Critique

- `.ai-docs/reports/crits/2026-12-26-design-systems-space-and-shape-rules-2.md`, finding 12, which asked for this decision; `space.within-small` was questioned there again (B13a), and kept. Read again by the same critic on 2026-12-26: it holds, and it has to say that it changes a choice of the user. The manager session confirmed it on the same day.

## Consequences

- The words of `space.within` lose the label and the ring; whoever read them by the old words is wrong with no error. Nobody does yet (ADR 0011).

## Revisit when

- A distance is needed between two controls of one group, and neither 7 nor 14 px holds.
