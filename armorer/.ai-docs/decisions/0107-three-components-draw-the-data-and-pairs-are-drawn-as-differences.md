<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0107. Three components draw the data, the verdict is computed from it, and pairs are drawn as differences

- Status: Accepted
- Date: 2026-12-24
- Area: `design`
- Decided by: user

## Context

- Its number was 0037 until 2026-12-24, when it met the default branch.
- The brief asks for comparisons, repeated runs, change over time, and tables with them (ADR 0103). The composition of the canvases asked for two things: a drawing whose levels and verdict it can read, and a form for pairs.
- The interfaces are what products build against: a one-way door from 1.0.0.
- The analysis: `.ai-docs/reports/systems/2026-12-24-data-foundations.md`, "Components".

## Drivers

1. A claim cannot be stronger than its runs (ADR 0103).
2. New results need no new form, from principle 10.
3. One source: the drawing, its text and its verdict from the same data, from principle 9.

## Options

| Option | Claim bound to the runs | New results | One source |
| --- | --- | --- | --- |
| Status quo: each page draws its own | no | a new drawing each time | no |
| Comparison, trend and table; the verdict computed; the comparison gives its shape to a canvas (chosen) | yes | 17 states, all from data | yes |
| One component for each kind of result | yes | a new one each time | yes |
| The verdict typed by who writes | no: a result that fails can be set to hold | yes | no |

For the pairs: one line for each difference; two groups in the same order; no form for now.

## Decision

- Chosen: three components, signed one by one, and one line for each pair, the second less the first, sorted, over a zero that means "no difference" (the user decided).
- The comparison gives a canvas the drawing with no step, the two levels, the verdict with its reason, the statistic they come from (the median), the text of every value, and the words that had no room. It refuses by name what it cannot draw.
- Why it wins: on driver 1; the pairs reuse the same marks, so no component is added.
- Details: `.ai-docs/topics/design/data.md`, "Components".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| One component for each kind | driver 2 | the 17 states share one anatomy | two kinds shared no mark |
| The verdict typed | driver 1 | the crit of the composition built a node on a result that fails its rule | results had no rule |
| Two groups in the same order | driver 1 | the eye jumps between groups once for each pair, 30 times | there were three pairs |
| No form for pairs | driver 2 | sorted groups lose the pairs: 22 of 30 is not seen | no result had pairs |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A result has no room on a canvas | the drawing looks for a place, gives back height, then refuses | 93 drawings of 31 results: 89 with no fault, 4 refused |
| The composition's second round changes what it reads | the levels are data, with no step in the drawing | none yet: a hope |

## Confirmation

- The planned tests: the verdict around 10%, every published result on every medium, the accessibility tree of each component.

## Critique

- `.ai-docs/reports/crits/2026-12-24-design-systems-data-foundations.md`, "revise". The strongest objection, finding 2, accepted: with an even number of runs a real run is erased, and the median stands on its line. Finding 8, accepted: the interface cannot make the 17 states it was signed for. Both fixed, and the three signed again, by ADR 0110, which wins on the interfaces here.

## Consequences

- A product that has only medians cannot draw a comparison: it writes a sentence that says so.
