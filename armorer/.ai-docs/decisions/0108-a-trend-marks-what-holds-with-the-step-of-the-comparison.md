<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0108. A trend marks what holds with the step of the comparison

- Status: Accepted
- Date: 2026-12-24
- Area: `design`
- Decided by: user

## Context

- Its number was 0038 until 2026-12-24, when it met the default branch.
- ADR 0104 draws a difference that holds as a step, and its details left a trend with a grid alone. The crit of the foundations found that nothing in a trend points at its claim, and that the claim on the sea ice was false: it read the first and the last of 48 years. `.ai-docs/reports/crits/2026-12-24-design-systems-data-foundations.md`, findings 1 and 5.
- This ADR wins on the part of ADR 0104 that keeps the step to a comparison.

## Drivers

1. Every run drawn, and a mark on what holds: the idea of the brief (ADR 0103).
2. Known as Monad with its name covered (principle 20).
3. Few marks.

## Options

| Option | The claim is seen | Known as Monad | Marks |
| --- | --- | --- | --- |
| Status quo: grid and values, a right title | no, the reader looks for the fall | no, any dash plot (critic) | fewest |
| The step, from the median of the first values to that of the last (chosen) | yes, in both months at once | yes, the mark of the comparison | one line more for each series |

## Decision

- Chosen: the step (the user decided), on the series the claim names and on no other. It joins two medians, each of a stated number of values at the two ends, and the page writes that rule. At most one node in a view.
- Why it wins: on drivers 1 and 2. It loses on 3; accepted.
- The claim of a trend is computed from all its values, with its statistic said.
- The rule by which a trend holds, open here, is in ADR 0112. The 10% of a comparison does not fit: March fell by 9.0% with its first and last ten years wholly apart.
- Details: `.ai-docs/topics/design/data.md`, "Direction".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Grid and a right title | drivers 1 and 2 | `trend-1440-light.png` of the design beside `trend-step-tried-1440.png` of the crit | a trend had nothing to claim |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The thin line covers values | it is drawn under the runs | none yet: in the trial it passes over some |
| Two ends hide what happened between them | every value stays drawn, and the statistic is written | none yet: the second crit |

## Confirmation

- `check.js` in the source of `.ai-docs/reports/systems/2026-12-24-data-foundations-2.md`: a step off its two medians, and a claim its values do not give, are two of its faults, both caught. They become tests with the trend.

## Critique

- `.ai-docs/reports/crits/2026-12-24-design-systems-data-foundations.md`, A8: the trend "has only half of the idea". The fix is critic A's own.
- `.ai-docs/reports/crits/2026-12-24-design-systems-data-foundations-2.md`, 1, from critic B: a trend that does not hold still prints "It holds", reproduced on real data, accepted. The decision stands: critic A found that the step makes the character "stronger".

## Consequences

- The trend's interface gains its claimed series and its statistic; the user signs it again.
