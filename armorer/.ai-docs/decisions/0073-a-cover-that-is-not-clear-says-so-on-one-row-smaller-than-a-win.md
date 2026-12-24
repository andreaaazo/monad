<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0073. A cover that is not clear says so on one row, smaller than a win

- Status: Accepted
- Supersedes: 0071
- Date: 2026-12-24
- Area: `design`
- Decided by: user

## Context

- ADR 0071 gave "Not clear" two rows at 158 px. Minutes later, in the work on the data language, the user chose one row at 112 px, with two rows not among its options. The second crit of the composition found the two decisions, drew both on the same result, and asked: `.ai-docs/reports/crits/2026-12-24-design-systems-composition-of-media-2.md`, finding 9.

## Drivers

1. The data is seen on every cover with a result (ADR 0062).
2. The words are the same on every medium, and one form holds in both languages (principle 9).
3. A result that is not clear is as loud as a win.

## Options

| Option | The data is seen | One form | As loud |
| --- | --- | --- | --- |
| Status quo: two rows at 158 px | in a drawing of 249 px; 5 of 27 real results refused; a value beside the zero | no | yes |
| One row at 112 px (chosen) | in a taller drawing; none of the 27 refused | yes | less, and still the largest thing there |

## Decision

- Chosen: one row at 112 px (the user decided), with no node and no line. The line of the axis starts under the words.
- Why it wins: on drivers 1 and 2. It loses a part of 3; accepted.
- Details: `.ai-docs/topics/design/composition.md`, "The route".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | drivers 1 and 2 | `covers-now-and-tried.png` of the crit, third row | the column of a cover were wider |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The last letter touches the axis | the axis starts under the words | `check.mjs`: a line of the axis that starts beside the words is a fault, caught |
| 112 px is a size no token holds | it is `type.claim.unclear`, in the type tokens of the cover (ADR 0076) | `check.mjs` compares the size as drawn with the token |

## Confirmation

- `check.mjs` in the source of the third round, `.ai-docs/reports/systems/2026-12-24-composition-of-media-3.md`: "Not clear" at 158 px, and on two rows, are two of its faults, both caught. They become tests with the result.

## Critique

- `.ai-docs/reports/crits/2026-12-24-design-systems-composition-of-media-2.md`, finding 9, the one it answers. No critic has read this decision: that crit was the last of the design, and the crit of what is built sees it.

## Consequences

- 224 of the 231 drawings of real results are made, and not 219. Counted as whole pages with every word, 222.

## Revisit when

- A cover has a wider column.
