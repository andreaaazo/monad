<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0071. A cover that is not clear says so on two rows

- Status: Superseded by 0073
- Date: 2026-12-24
- Area: `design`
- Decided by: user

## Context

- A result that does not hold has the claim "Not clear", at the size of any other (the brief of the data, the user decided). On a cover that size is 158 px, the words are 613 px wide, and the column has 366. No form of the first round held it.
- 27 of the 77 real results that compare two things are not clear. The report: `.ai-docs/reports/systems/2026-12-24-composition-of-media-2.md`.

## Drivers

1. A result that is not clear is not made smaller, nor hidden.
2. The data is seen on every cover with a result (ADR 0062).
3. No size the type does not have.

## Options

| Option | Its own size | The data is seen | Sizes |
| --- | --- | --- | --- |
| Status quo: no form | no cover at all | no | those signed |
| "Not clear" on two rows | yes | yes, in a drawing of 249 px and not 407 | those signed |
| An opening that asks the question | no: it asks and does not answer | no | those signed |
| The words smaller, on one row | no: 94 px beside 158 | yes | one more |

## Decision

- Chosen: two rows, "Not" over "clear", at 158 px (the user decided). The proof stands beside the first row, as always; there is no node and no line.
- Why it wins: on all three. Its cost is the height of the drawing, 158 px, told to the user as 110. 5 of the 27 real results that are not clear do not fit it, and go to a slide or an A4 page.
- Details: `.ai-docs/topics/design/composition.md`, "The route".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| An opening that asks | drivers 1 and 2 | drawn beside the chosen one, `unclear.png`, outside the repository | the result had no data to show |
| The words smaller | drivers 1 and 3 | the width above | the type gained the size |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| In the low drawing the values do not fit | a value with no free place stops the build | the 27 results tried: 22 drawn, 5 refused by name, `every-cover.png` of the report |

## Confirmation

- `check.mjs` in the source of the report: the words on one row, and at a smaller size, are two of its faults.

## Critique

- `.ai-docs/reports/crits/2026-12-24-design-systems-composition-of-media-2.md`, "ready with fixes". The strongest finding, the ninth: another decision of the same day gave these words one row at 112 px. The user chose that one: ADR 0073.

## Consequences

- The text audit counts "Not" and "clear" as two texts of the largest size: a known false alarm.

## Revisit when

- A cover has a wider column.
