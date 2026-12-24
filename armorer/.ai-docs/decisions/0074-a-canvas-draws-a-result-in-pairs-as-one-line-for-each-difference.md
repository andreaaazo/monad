<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0074. A canvas draws a result in pairs as one line for each difference

- Status: Accepted
- Date: 2026-12-24
- Area: `design`
- Decided by: user

## Context

- The garden is measured in 12 pairs of beds. The composition drew it as two groups, and said "Worse in 10 of the 12 pairs" where nobody could see it. The data language had chosen one line for each difference (the user decided, in its own worktree). `.ai-docs/reports/crits/2026-12-24-design-systems-composition-of-media-2.md`, finding 8.

## Drivers

1. What the words claim is seen in the drawing (ADR 0062).
2. The number and the thick length are the same measure (ADR 0070).
3. The two values are seen.

## Options

| Option | The claim is seen | Same measure | Two values |
| --- | --- | --- | --- |
| Status quo: two groups, with a written exception | not the pairs | yes | in the drawing |
| One line for each pair (chosen) | yes: ten lines over the zero, two under | yes, from zero | in the words alone |

## Decision

- Chosen: one line for each pair, the second less the first, from the lowest, over a zero that means "no difference" (the user decided). The thick part goes from zero to the statistic of the differences. A claim in percent has each pair in percent.
- The claim, its interval and the thick part come from one statistic.
- Why it wins: on driver 1; equal on 2. It loses on 3; accepted, since the proof gives both values.
- Details: `.ai-docs/topics/design/composition.md`, "The route".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 1 | `pairs-now-and-tried.png` of the crit | no result were in pairs |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The mean of the differences in percent is not the difference of the means: 36.4 and 36.5 here | one statistic for claim, interval and drawing | `build.py` refuses a claim or an interval that is not of the differences, and `figures.py` counts them again |
| On a cover the value repeats the claim | none: accepted for now | seen in the trial of `cover-worse` |

## Confirmation

- In the source of the third round, `.ai-docs/reports/systems/2026-12-24-composition-of-media-3.md`: the garden is drawn so on every medium, and `refuse.py` puts in a result in pairs drawn as two groups, which the build refuses. It becomes a test with the result.

## Critique

- `.ai-docs/reports/crits/2026-12-24-design-systems-composition-of-media-2.md`, finding 8, the one it answers. No critic has read this decision: the crit of what is built sees it.

## Consequences

- The pieces of the garden change: the result on slide, cover and A4. Results of two groups with no pairs keep their form.

## Revisit when

- A result in pairs needs its two values seen.
