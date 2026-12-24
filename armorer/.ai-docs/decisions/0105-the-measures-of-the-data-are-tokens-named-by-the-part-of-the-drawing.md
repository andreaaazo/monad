<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0105. The measures of the data are tokens named by the part of the drawing, and the step has its own colour

- Status: Accepted
- Date: 2026-12-24
- Area: `design`
- Decided by: user

## Context

- Its number was 0035 until 2026-12-24, when it met the default branch.
- The route draws runs as level lines (ADR 0104) with thicknesses set by hand for each medium. Products need them as tokens, and from 1.0.0 a name changes only through a deprecated alias (ADR 0011): a one-way door.
- On a canvas the composition draws the step, and on a page the drawing does, so both need one colour for it.
- The analysis: `.ai-docs/reports/systems/2026-12-24-data-foundations.md`, "Tokens".

## Drivers

1. One name for one thing, from principle 9: the line of a run is the same in a chart and in a table.
2. The name says the role, from ADR 0009: never a size, a hue or a product.
3. As few names as the work needs, from principle 10.

## Options

| Option | One name for one thing | Says the role | Few names |
| --- | --- | --- | --- |
| Status quo: numbers in each drawing | no name at all | no | none |
| `data.<part>.<measure>` (chosen) | yes | yes, the part of the drawing | nine |
| `chart.*` and `table.*` | no: a run has two names | in part: the kind of chart | more |
| All computed from the text | yes | no name to read | none, but each product repeats the sums |

For the colour of the step: `color.text.primary`, the status quo, against a role of its own, `color.data.step`, with the same value.

## Decision

- Chosen: `data.run`, `data.run-small`, `data.step`, `data.scale`, `data.plot`, `data.row` and `data.group`, with one value for each medium of the type; and `color.data.step` (the user decided).
- Why it wins: on drivers 1 and 2. It loses on 3 to the computed values, accepted: a slide made outside the browser reads the number and does no sum. The step does not change when the colour of the words does.
- `color.data.step` draws the step from one level to another where the difference holds, the short one that stops at what the rule asks, and on a page the line of a level that no run holds. Its words name no other role: with "the ink of the text", those of the first round, they would be false as soon as that ink changed (the session `manager-sessioni-claude`, on the user's delegation).
- On the page the step stays at least Lc 14 stronger than its runs, as data in `tokens/constraints.json`: just under the smallest signed distance, 14.5 in light, as every gap there (ADR 0024). It was seen at 14.5, where the two read apart, and at 0, where the step melts into its runs; nothing in between was looked at (the same session, on the user's delegation).
- Slide and cover hold `run`, `run-small` and `scale` only: the composition of the canvases gives the rest.
- Details: `.ai-docs/topics/design/data.md`, "System".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 1 | six thicknesses in the route, each by hand | only one page ever drew data |
| `chart.*` and `table.*` | driver 1 | the run of a row and of a chart are one mark | tables stopped drawing their runs |
| All computed | driver 2 | the cover breaks the law of thirds, 8 px and not 12 | every medium read the same style sheet |
| `color.text.primary` for the step | driver 2 | a mark would follow a decision made for words | the system needed the fewest names |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The step comes so near to its runs that it melts into them | the least gap of Lc 14, which comes with the colour, with its test in every view | tried on a copy: a step at a lightness of 0.22 is refused, one at 0.20 passes |
| The numbers leave the text when the type changes | they are fractions of it | the planned test that computes them from the text |
| A set that exists in some media only is refused by the reader | the tokens of the type bring it | none yet: a hope |

## Confirmation

- The tests of the increments "The colour of the step" and "The measures": the signed colours, in the data and in the browser; contrast; the gap between the step and its runs; official schemas; fractions of the text.

## Critique

- `.ai-docs/reports/crits/2026-12-24-design-systems-data-foundations.md`, "revise". The strongest objection, finding 18, accepted: the measures of a page reach a slide and a cover, since the resolver joins sets and never takes a name away. Fixed in the second round: those tokens name their media, by ADR 0113, which wins on the line above about slide and cover.
- `.ai-docs/reports/reviews/2026-12-24-design-data-step-role.md`, "ready with fixes", on the two lines on `color.data.step` that came after that crit, its words and its distance from the runs. The strongest objection, finding 2, accepted: the design had turned down a least gap as a number nobody measured, while the first round had drawn both ends of it. Fixed: the gap is Lc 14.

## Consequences

- The measures wait for a style sheet that takes a token that is no colour, and for the media that `medium` does not have yet (ADR 0053). The reader takes a `dimension` already. The colour of the step waits for neither: `.ai-docs/reports/designs/2026-12-24-data-step-role.md`.
