<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0083. The distances are four roles counted in lines, named by what they say, and a claim stands half a line from its proof

- Status: Accepted
- Date: 2026-12-24
- Area: `design`
- Decided by: user

## Context

The route of space and shape (ADR 0082) left to the foundations the values, their names, the place of the seam, and what the line adds against a step of 4 px. The crit of the type asked for 42 px between a claim and its proof, where the route has half a line. The analysis: `.ai-docs/reports/systems/2026-12-24-space-and-shape-foundations.md`.

## Drivers

1. Groups hold in every medium (ADR 0081).
2. One rule for each medium, from principle 10: fewer values to choose and to keep.
3. Names that stay true, from principle 17: from 1.0.0 a rename is a one-way door.

Constraints: the unit is the line of the medium (ADR 0082); one density, no shadow (ADR 0080); targets of 44 px (ADR 0079); side margins at least the size of the text (ADR 0031).

## Options

Between a claim and its proof, with one line between two results:

| Option | Groups hold | Values off the set |
| --- | --- | --- |
| Status quo: not set | not known | not known |
| 14 px, the node at the end of the proof (chosen) | yes, by the audit | 0 |
| 28 px, the node at the end | no: 28 inside, 28 to the next, on 4 groups | 0 |
| 42 px, the node in the gap | no: 42 inside, 28 to the next, on 4 groups | 2 |

For the names:

| Option | True once a value changes | Says when to use it |
| --- | --- | --- |
| Status quo: no names | — | no |
| By role: within, next, group, part (chosen) | yes | yes |
| By number of lines: half, one, two, four | no | no |

## Decision

- Chosen (the user decided): `space.within`, `space.next`, `space.group` and `space.part`, of ½, 1, 2 and 4 lines of the text of the medium; 14 px between a claim and its proof in a window, with the node at the end of the proof; and the foundations as signed, with the seam from 896 px and the page centred over 1440.
- Why it wins: it is the only gap of the three that keeps a result nearer to its proof than to the next result, and the only names that survive a change of value. It loses on the node, quieter at the end of a proof than alone in the gap; accepted.
- Details: `.ai-docs/topics/design/space.md`, "The tokens".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| 28 px | driver 1 | `source/trials/rejected.txt` of the report | two results stood two lines apart |
| 42 px, finding 6 of the crit of the type | drivers 1 and 2 | the same file | every distance around it grew with it |
| Names by number of lines | driver 3 | the medium already changes the values, and a later version may change the numbers | the four numbers could never change |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The line shows almost nothing against a step of 4 px in a window | it is kept for its one rule in five media, and the report says so | `choice-unit.png` |
| The node reads as a bullet of the proof | it closes the text, and never stands before a word | the crit of these foundations |
| Someone needs a fifth distance | the audit refuses it, and a need goes through the contribution | 11 planted faults, 11 caught |

## Confirmation

- None in the project yet: the tokens are not built. Once they are, a unit test that each distance is ½, 1, 2 or 4 lines of its medium, and the audit of the groups in CI.

## Critique

- `.ai-docs/reports/crits/2026-12-24-design-systems-space-and-shape-foundations.md`, verdict "revise". The strongest finding against this decision, B1, accepted: two results in Product stand 20 px apart with 14 inside, under the twice of ADR 0081, and the audit said "ok" since nobody had listed them. The four distances, their names and the half line hold; the audit does not refuse a fifth distance as "Risks" says, since it exempts 8 px by a formula (B5).

## Consequences

- The type foundations take 14 px in place of what their crit asked.
- On one site the seam falls in two places: 390 px in Product and 598 in Evidence, in a window of 1440.

## Revisit when

- A product asks, with a real case, for a second density.
