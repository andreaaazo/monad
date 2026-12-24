<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0070. On a canvas a claim names a difference that its drawing measures

- Status: Accepted
- Date: 2026-12-24
- Area: `design`
- Decided by: Claude, approved by user

## Context

- On a cover, a slide or an A4 page the thick part of the axis, the step, is as long as the claim says (ADRs 0063 and 0064). Nothing said which numbers a claim may hold, which value a level stands on, or who says that a result holds.
- The crit of the first round, `.ai-docs/reports/crits/2026-12-24-design-systems-composition-of-media.md`, found the three gaps: levels at the mean where the data language has the median (finding 11), a verdict typed by hand (12), and real results that fit no form (14). The design that answers it: `.ai-docs/reports/systems/2026-12-24-composition-of-media-2.md`.
- This ADR wins on the line of ADR 0064 that says "The runs are drawn as the data language says; their step moves to the axis", for the value of the levels.

## Drivers

1. One piece, met alone, says what its number measures (ADR 0062).
2. The number is true in the unit the drawing shows (principle 19).
3. The real results of Monad fit.

## Options

| Option | Says what it measures | True in the drawing | Real results fit |
| --- | --- | --- | --- |
| Status quo: any number of the result | no: "304 litres" is a level, and the step a difference | no | not tried |
| A difference: in percent while it rounds under 100%, from there in its unit | yes | yes | 219 drawings of 231 |
| Always percent | yes | no: "227% more" is longer than the first level | not counted; one would say "1,684% more" |
| How many times | yes | no: nothing on the drawing is 3.3 times long | not counted |

## Decision

- Chosen: a difference that the step measures, in percent while it rounds under 100%, and from there in its unit. A share of a whole and a change between two moments are differences too: from zero to the part, from the first level to the last.
- Each level stands on the statistic from which the claim is computed: a mean, a median, a sum. The data names it, and the piece says it.
- Whether the result holds is computed from the runs by the rule of its study, which stands in the data. The claim is "Not clear" when it does not.
- No figure and no word of comparison is typed by hand.
- Why it wins: on drivers 1 and 2. It loses to "3.3 times" on how fast it is understood; accepted, since the proof gives the two levels.
- Details: `.ai-docs/topics/design/composition.md`, "The route".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | drivers 1 and 2 | findings 11, 12 and 14 | never |
| Always percent | driver 2 | a read of 1,291 MiB/s against 395 | the step were not drawn |
| How many times | driver 2 | the same | the drawing showed a ratio |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| Two statistics side by side are compared | each piece names its own | the word comes from the data: `build.py` refuses a piece without it, and one that says a statistic none of its results has |
| The component of the data foundations gives only the median | the first pieces use real results, whose statistic is the median | none: it must take the statistic of the study |

## Confirmation

- `refuse.py` in the source of the report: the weeds said to hold, a level as a claim, a difference of 227%, a figure and a word typed by hand, all refused. `figures.py`: every figure read from the data. They become tests with the result.
- Since the third round, `.ai-docs/reports/systems/2026-12-24-composition-of-media-3.md`: the statistic left out, and "mean" said "median", are two of the faults, both caught.

## Critique

- `.ai-docs/reports/crits/2026-12-24-design-systems-composition-of-media-2.md`, "ready with fixes". The strongest finding, the first, accepted: a cover of a real result named a difference and left out the condition that makes it true. ADR 0075 answers it. Its finding 10: no check reads the name of the statistic, so the first risk above was not covered; the third round covers it.

## Consequences

- A result of three things, a yes or no, and one of a single run each have no piece: they go to a table.

## Revisit when

- A real claim is a ratio, or the data foundations change what holds.
