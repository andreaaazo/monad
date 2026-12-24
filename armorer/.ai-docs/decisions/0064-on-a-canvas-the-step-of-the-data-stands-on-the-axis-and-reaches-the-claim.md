<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0064. On a canvas the step of the data stands on the axis and reaches the claim

- Status: Accepted
- Date: 2026-12-24
- Area: `design`
- Decided by: user

## Context

- ADR 0063 ties the claim to the length its number names: a line, thick between the two measured levels. While its foundations were designed, two routes were chosen in other worktrees. The data language draws every run as a level line and a difference that holds as a step inside the drawing (its ADR 0034). The space language ends a claim on a seam, half a line from its text (its ADR 0036).
- The three do not fit on one cover, slide or A4 page. Both forms were drawn on the same content: `.ai-docs/reports/systems/2026-12-24-composition-of-media.md`, `tie-or-seam.png`.
- A canvas here is a slide, a cover or an A4 page: a page of a fixed size.

## Drivers

1. One piece, met alone, says what its number measures: the proposition of the brief (ADR 0062).
2. Limits, source and name keep their place: the whole claim or none (ADR 0062).
3. The difference is seen at once.
4. One meaning for one mark.

## Options

| Option | Number tied to its measure | Limits have a place | Difference seen | One mark, one meaning |
| --- | --- | --- | --- | --- |
| Status quo: the thick tie of the route, over columns | yes | yes | yes | no, the data language has no columns |
| The step on the axis | yes, one line | yes | yes, away from the runs | yes |
| The step in the drawing, the claim on the seam | no | no, the drawing takes the width | best, 65% wider | yes |

## Decision

- Chosen: the step on the axis (the user decided). The runs are drawn as the data language says; their step moves to the axis, thick, and a thin line joins it to the node at the claim. Where nothing holds there is no node and no thick part, and the thin line still reaches both levels.
- On a canvas a claim starts at the left edge, where its shape starts. It wins there on the seam of the space language, and on the place of the node of the data language. On a page of the web both stay as they are.
- Why it wins: on drivers 1 and 2. It loses on 3, since the runs have 1064 px and not 1752; accepted.
- Details: `.ai-docs/topics/design/composition.md`, "The route" and "Canvases".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 4 | the same length drawn in two ways | the data language kept columns |
| The step in the drawing | drivers 1 and 2 | nothing joins the number to the length; the limits and the name have no room | the claim and its limits stood somewhere else, as on a page |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| Two forms of one idea drift apart | the drawing gives its levels and its verdict as data, and what carries it draws the step | the data foundations, not merged yet, have taken that contract; still open, their component gives only the median |
| The step is read as a bar, not as the length of the number | the levels are named, with their values | `/direzione-critica`, on the renders |

## Confirmation

- `check.mjs` in the source of the report: the height of the step is the measure, and node and thick part go together; two faults put in for each. It becomes a test with the first component.

## Critique

- `.ai-docs/reports/crits/2026-12-24-design-systems-composition-of-media.md`, "revise". The strongest objection, findings 4 and 23, accepted: the line starts 117 to 772 px from the claim, and the rejected option was drawn without the limits that it can hold on a slide. The user chose again on a fair drawing and kept the axis: ADR 0067. Finding 11, accepted: the step joins means, and the data language medians. ADR 0070 answers it: a level is the statistic from which the claim is computed, and the piece names it.

## Consequences

- A chart is not drawn twice: the shape is one, and gives back its levels, where they start, its verdict and a text alternative.
- Runs sorted from the lowest no longer show pairs. The data foundations are asked for a form.

## Revisit when

- The data foundations change how a result that holds is drawn.
