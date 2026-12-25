<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0112. A trend holds when no value of its start mixes with those of its end

- Status: Accepted
- Date: 2026-12-24
- Area: `design`
- Decided by: user

## Context

- Its number was 0042 until 2026-12-24, when it met the default branch.
- ADR 0108 gave a trend the step and left open the rule by which it holds, and the number of values at each end. The analysis: `.ai-docs/reports/systems/2026-12-24-data-foundations-2.md`, "The trend".

## Drivers

1. The eye can check the rule on the drawing (ADR 0103).
2. One idea of "holds" for all the forms.
3. It does not call a small, steady change nothing.

## Options

| Option | Seen on the drawing | One idea | Small and steady |
| --- | --- | --- | --- |
| Status quo: no rule | no | no | not said |
| No value of the first ones passes a value of the last ones (chosen) | yes | yes, the half of the rule of a comparison that is about runs | holds: March, −9%, its ten years wholly apart |
| The same, and 10% at least | in part | the whole rule | March does not hold |
| A line fitted to all the values, with its interval | no: a line nobody measured | no | holds |

## Decision

- Chosen (the user decided). The step goes from the median of the first values to that of the last ones. The study states how many stand at each end, three at least, and the page writes it: ten for the 48 years of the ice. A least difference is asked only where the study sets one, and then the page writes it too.
- Only the series the claim speaks of are drawn, side by side on one scale.
- Why it wins: on drivers 1 and 3. It loses a little on 2, since a comparison also asks 10%; accepted, because a value far from ten others is not a run by chance.
- Details: `.ai-docs/topics/design/data.md`, "Direction"; its test: `.ai-docs/code/internal/result.md`, "How the verdict is held".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Also 10% | driver 3 | March: 15.94 to 14.50, no year of one end within the other | the values were few |
| A fitted line | drivers 1 and 2 | it draws what no year has | the claim were a rate |
| All series drawn | driver 1 | in the first round the two months of the claim stood 904 px apart on a phone | the claim spoke of all |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| What happens between the two ends is not judged | every value is drawn, and the words name the two ends | seen in `trend-1440-light.png` |
| The thin line passes over some values | it is drawn under them, and each stays whole | the check "the node covers no value"; the line under a mark is seen, not checked |

## Confirmation

- None in the project yet: the test of the rule on the four months of the ice, with the increment "The trend".

## Critique

- `.ai-docs/reports/crits/2026-12-24-design-systems-data-foundations-2.md`, 1, from critic B: the foot of a trend writes that rule as met without reading the verdict. Reproduced, accepted, its fix tried. The rule itself was computed again on the four months of the ice, and all hold.

## Consequences

- The series that the claim leaves out live in its words: June and December of the ice.
