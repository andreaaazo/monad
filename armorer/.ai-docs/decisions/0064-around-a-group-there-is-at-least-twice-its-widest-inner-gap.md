<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0064. Around a group there is at least twice its widest inner gap

- Status: Accepted
- Date: 2026-12-23
- Area: `design`
- Decided by: user

## Context

- WCAG 3, Editor's Draft of 9 December 2026, asks that "Meaningful blocks of content are programmatically determinable and visually presented with sufficient surrounding space" ("Blocks of content available (minimum)", a core requirement, in development), and gives no value for "sufficient". ADR 0031 and ADR 0062 gave values to the other requirements that touch text and targets, not to this one.
- The analysis: `.ai-docs/reports/briefs/2026-12-23-space-and-shape.md`, "Accessibility target".

## Drivers

1. Accessible by default (principle 21): a check can fail on the value.
2. Each claim with its source (principle 15).
3. The gap draws the form (ADR 0063): the group is seen before it is read.
4. The length of a page, on a phone and on A4.

## Options

| Option | A check can fail | Sourced | The group is seen | Length |
| --- | --- | --- | --- | --- |
| Status quo: no value | no | no | by chance | free |
| Twice (chosen) | yes | the law of proximity; 11 of 21 pages measured above a heading | the model predicts the rival grouping 0.001 times as often as the nearest, and about 0.02 when paragraphs are measured between their letters | 53 px between sections on a phone |
| One and a half times | yes | the same law | 0.04 between boxes, about 0.14 between letters | 40 px |
| Left to the routes | not yet | no | seen in the drawing | as drawn |

## Decision

- Chosen (the user decided): from a group to the nearest thing outside it there is at least twice the widest gap inside it, or a drawn line parts them.
- The terms of the brief that make it measurable: the directions of the two gaps may differ; the rule holds between a level and the one that holds it, and a view nests three levels at most; a gap is measured between boxes, the lines of a text, the drawn edge of a figure or of a control, not the larger area that answers a touch; with the reader's own spacing (ADR 0031) the gap around stays the wider one.
- Why it wins: it is the smallest whole number at which paragraphs, seen between their letters, are still told apart by more than one and a half times. It loses on length; accepted, since things are cut or joined before gaps are.
- Details: `.ai-docs/topics/design/space.md`, "Accessibility".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| No value | driver 1 | WCAG 3 leaves it open | WCAG 3 gave one |
| One and a half times | driver 3 | the box of a line holds white of its own: 1.5 between boxes is about 1.3 between letters, for Inter at 18 on 28 | gaps were measured between letters |
| Left to the routes | driver 1 | no crit could fail a route on it | the three routes showed that one number cannot hold |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The law comes from patterns of dots, not from blocks of text | the value is set above what it asks | criterion 2 of the brief: a critic marks the groups with the words covered |
| Nested groups double their gaps, and a phone runs out of height | three levels at most | the render of each route at 390 px and on A4 |
| WCAG 3 sets its own value | pinned by date; read again at each new draft | the next reading |

## Confirmation

- Each render of a route or a component is measured in the browser, group by group, from the list the route writes first. No script does it yet.

## Critique

- `.ai-docs/reports/briefs/2026-12-23-space-and-shape.md`, "Independent critique", findings 1, 2, 3 and 11, all accepted: the draft held on one axis only, had no limit of levels, cited 14 pages for a rule that 11 follow, and forgot the reader's own spacing.

## Consequences

- The pages of the type route miss it at their two claims, 27 px apart and 47 from their lines: the routes of space solve it. ADR 0032 stands: a claim beside its lines, as tall as they are.
- A quotation of several paragraphs in Literata, 38.8 px apart, asks 78 px around it.

## Revisit when

- A new draft of WCAG 3 gives a value, or the routes show that twice cannot hold on a phone.
