<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0104. The data language draws runs as level lines, and a difference that holds as a step between the two medians

- Status: Accepted
- Date: 2026-12-24
- Area: `design`
- Decided by: user

## Context

- Its number was 0034 until 2026-12-24, when it met the default branch.
- The signed brief (ADR 0103) asked three routes for charts and tables, explored apart and judged by a visual critic: `.ai-docs/reports/directions/2026-12-24-data-language.md`. The three share the colours (ADR 0018), the faces (ADR 0029) and the type (ADRs 0031 and 0032), on the same words and numbers.

## Drivers

1. The proposition of the brief: the reader can check the claim with their own eyes.
2. Its idea: every run drawn, and a mark only on what holds.
3. Specific, from principle 20: known as Monad with its name covered.
4. One form on every medium, from a chart to a row of a table, and the cost to build it, from principle 10.

Constraints of the user: a comparison from zero, values or a grid and never neither, a loss and "not clear" as loud as a win.

## Options

| Option | Check by eye | What says "it holds" | Known as Monad | One form everywhere |
| --- | --- | --- | --- | --- |
| Status quo: no route | bars of medians in the signed specimen, tables in text | words | no | no |
| A · Runs that agree draw one line; a difference that holds is a step (chosen) | height over a drawn zero, each value on its line | a step between the medians, the size of the claim | yes, the most (critic) | yes, every run in every medium |
| B · Nothing counts until the whole result passes the line | place against two limits, each value beside its circle | the runs fill together | no: any honest laboratory (critic) | yes; the longest table, 2351 px |
| C · Every run is written where it falls | the left edge of each figure | a node or a disc beside the figure | yes, by its figures | the table places one run of three; the shortest, 1462 px |

## Decision

- Chosen: A (the user decided on 2026-12-24).
- Why it wins: its idea is seen in the drawing, it keeps one form on every medium with every run in it, and it comes from the lines of the artwork. First in the ranking of the lead, who explored B, and of the visual critic. It loses to B on one thing, accepted: it does not draw why runs that stand apart may still be "not clear".
- Details: `.ai-docs/topics/design/data.md`, "Direction".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | drivers 1 and 2 | a bar of a median hides its runs | never |
| B | driver 3 | with its name covered, a dot plot with a band of tolerance | most results of Monad stood apart by less than their rule asks |
| C | drivers 1 and 4 | its table draws one run of three, and the page must say to read the left edge | readers came to copy values more than to judge a difference |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| Sorted runs read as growth in time | each page says the order in words; only a trend carries dates | criterion 1 of the brief, a critic with an empty context |
| Runs apart by less than 10% look like a result | the claim says "Not clear" and its lines say why; `/sistema-progetta` looks for a drawn answer | criterion 1, on case 4 |
| A small step is lost in a row of a table | the difference is written in the same row | a render of the A4 at its size, in grey |
| Many runs shrink to dots | another form past about 26 runs, designed with the foundations | its render at 320 px |

## Confirmation

- None automated yet: no component exists. `check.mjs` in the source of the report counts the runs of a page against its data and measures each mark from the drawn zero: it becomes the test of the component.

## Critique

- `.ai-docs/reports/directions/2026-12-24-data-language.md`, "Independent critique": 20 findings, all accepted. The critic ranked A, C, B before the corrections, and did not see the corrected routes.

## Consequences

- The step joins the medians, so its height is the claim: +227% and −34% are drawn at their size, up or down with the same weight.
- The verdict of each result, whether it holds and by which rule, is data the drawing reads, never a choice of who draws.
- The bars of the signed specimen of the colours are drawn again with the data foundations.

## Revisit when

- A cold reader takes sorted runs for time, or case 4 for a result, in the first crit of the foundations.
- Monad publishes results with more than 26 runs, or compares more than two systems.
