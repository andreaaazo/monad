<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0124. The contrast of a style is measured at its own size as it is seen, and the pairs say the weights the styles have

- Status: Accepted
- Date: 2026-12-24
- Area: `tokens`
- Decided by: Claude, approved by the manager session on the user's delegation

## Context

- `contrast.json` measures each text at 18 px. The styles have 16 px on a sheet, which asks for more contrast, and sizes seen from 18 px up elsewhere (ADR 0102).
- It sets the words of the states and the inverse at weight 600. That comes from the foundations of the colour, before the type, and from no ADR. The styles set a `label` at 500 and a `strong` word at 600.
- This ADR adds one ink to a line of ADR 0102, of the user: "`label` and `strong` may take the ink of a state, and `label` the secondary and the inverse".
- The analysis: `.ai-docs/reports/designs/2026-12-24-type-tokens.md`, Choices 5 and 6, and "After the review".

## Drivers

1. No silent value (principle 11): a text too pale for its size is seen.
2. One source (principle 9): a size is written once.
3. The least to build (principle 10).

## Options

| Option | No silent value | One source | Least to build |
| --- | --- | --- | --- |
| Status quo: 18 px, 600 | no: 16 px and 500 are never measured | yes | nothing |
| A test measures each style, on the grounds that the pairs give its ink (chosen) | yes | yes | one test, one row of ARC's table |
| A rule for each style, medium and ink | yes | no: each size is written twice | over 100 rules (inferred) |

## Decision

- Chosen: a test takes each style in each view, with its size as it is seen, its weight, its own ink and each other ink its words name. It measures it on the grounds that `contrast.json` gives that ink. An ink with no ground fails.
- The table of ARC gains its row of 16 px.
- In `contrast.json` the inverse on a fill is at 500, since there it is a `label`. On `color.surface.highlight`, as text that the reader selects, it stays `body` at 400. Each of the four states is at 500, as a `label`, and at 600, as a `strong` word.
- On a sheet the fills of an action hovered or pressed are left out: nothing is pressed on paper. There 4 pairs would miss, 73.8 for 75.
- `type.label` may also take `color.text.disabled`, the ink of a disabled label. A disabled control has a name, and no other style is its own. It holds at 16 px, 59.7 for 55. **To be confirmed by the user.**
- `color.text.placeholder` has no style yet, and a test names it as the only ink of a text without one. At 16 px on a sheet it would miss: 69.8 for 70 in light, 59.7 for 70 in Brand.
- Why it wins: on the second driver. Who reads `contrast.json` alone does not see the sizes of the styles.
- Details: `.ai-docs/reports/designs/2026-12-24-type-tokens.md` until the increment, then `.ai-docs/code/tokens.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 1 | 18 px at 500 asks for Lc 70, the rule asked for 60 | no style were under 600 |
| A rule for each style | driver 2 | inferred | a program outside Go measured the contrast |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| `color.state.error` on `color.surface.pressed` in light holds by little, 70.8 for 70 | the test names it as soon as the colour moves | `TestPairsHold`; an error a step paler is seeded and caught |
| Text over 36 px, while it is selected, goes over the most of 90: 95.0 in dark and in Brand, 104.7 in light | accepted, by the manager session on the user's delegation: it lasts as long as the selection, whose only cue is the reverse | `TestTextStaysLegibleWhileItIsSelected` holds the least, not the most |
| An ink of a text is never measured at the size of a style | each ink of a text in `contrast.json` has a style, but the placeholder | `TestEachInkOfATextHasAStyle` |
| A style takes an ink its words do not name | the words and the inks are compared both ways | `TestDescriptionsNameEachInkOfTheirStyle` |

## Confirmation

- `TestPairsAreTheSignedOnes`, with the increment of the weights, which ships alone. `TestTextHasTheContrastOfItsSize`, `TestTextStaysLegibleWhileItIsSelected`, `TestEachInkOfATextHasAStyle` and `TestTableIsTheOneOfThePage`, with the styles.

## Critique

- `.ai-docs/reports/reviews/2026-12-25-design-type-tokens.md`: the strongest finding is that the test skipped two inks of a text, the disabled and the placeholder, and that one of them misses on a sheet (A1). It holds: the first enters the words of `type.label`, the second is named as left out.

## Consequences

- 43 rules for 39, and 107 signed rows for 95. No colour changes.
- `/sistema-progetta` decides which style a placeholder has, and whether it prints.
- The user confirms the ink that `type.label` gains.

## Revisit when

- A style gets a size under 16 px, or ARC changes its table.
