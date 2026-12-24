<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0065. The measures of a canvas are seven tokens, with one value for each medium

- Status: Accepted
- Date: 2026-12-24
- Area: `design`
- Decided by: user

## Context

- The route of the composition (ADR 0063) left its measures to the foundations. The type gives its sizes for each medium through the modifier `medium`, and the space language counts gaps in blank lines and leaves its numbers to its own foundations.
- The report: `.ai-docs/reports/systems/2026-12-24-composition-of-media.md`.

## Drivers

1. Few decisions that make new pieces with no new rule (principle 10).
2. One source, read by all (principles 9 and 12).
3. The longest real claim and the longest line of proof fit whole (ADR 0062).
4. Names that last: from 1.0.0 they are a one-way door (principle 17, ADR 0011).

## Options

| Option | New pieces with no new rule | One source | What must fit, fits | Names that last |
| --- | --- | --- | --- | --- |
| Status quo: the numbers of the route, in its pages | no | no | no: 972 px do not hold "Not clear" | none |
| Seven tokens, the rest computed | yes: 15 pieces | yes | yes | seven, each a part |
| Every measure a token: axis, gutter, label, gaps too | yes | yes, but two can disagree | yes | about twelve |
| Every measure from the line of the medium | yes | yes | no: at 112 px of margin the claim does not fit, at 56 the text is 3% from the edge | few |

## Decision

- Chosen: seven tokens (the user decided): `layout.canvas.width`, `layout.canvas.height`, `layout.margin`, `layout.thing`, `mark.node`, `mark.ring` and `mark.tie`, in the contexts slide, cover and sheet of `medium`, and in no other.
- What follows is computed and never written: the gutter is three nodes, the axis is margin, thing and gutter, the thick part is four ties, and a gap is blank lines, by the space language.
- Why it wins: on drivers 1 to 3; a value that follows from another cannot disagree with it. The margins are not on the scale of blank lines; accepted, since nothing stands on the other side of an edge.
- Details: `.ai-docs/topics/design/composition.md`, "Canvases"; as built, `.ai-docs/code/tokens.md`, "The measures".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | drivers 1 to 3 | "Not clear" is 1022 px wide | never |
| Every measure a token | driver 2 | an axis written by hand could leave its column | a product had to move one alone |
| All from the line | driver 3 | the widths above | claims were shorter |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A real claim is wider than its column | the check refuses it, and the words move to the proof | a claim too long, refused by the check; a name too long, refused by the build |
| The cover has half a line where the space language asks for one | a whole line needs 600 px, and there are 518 | the space foundations read it |

## Confirmation

- The three files pass the official schema of DTCG 2025.10, and a wrong unit is refused. The sums become a unit test with the tokens, increment 1 of the plan.

## Critique

- `.ai-docs/reports/crits/2026-12-24-design-systems-composition-of-media.md`, "revise". The strongest objection, finding 15, accepted: the half line between the groups of a cover stands in the code and follows from none of the seven. Their names and values were not contested; seven pieces from real results needed no new measure. ADR 0072 answers it: the gap follows from the distances of the space language.

## Consequences

- The reader of the tokens must accept a token that exists in some contexts only.
- A new medium gives all seven values, and the sizes of the type.

## Revisit when

- The space foundations change the unit, or a piece needs a measure these do not give.
