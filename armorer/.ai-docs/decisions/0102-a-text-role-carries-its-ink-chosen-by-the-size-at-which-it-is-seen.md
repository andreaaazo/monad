<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0102. A text role carries its ink, chosen by the size at which it is seen

- Status: Accepted
- Date: 2026-12-24
- Area: `design`
- Decided by: user

## Context

- Its number was 0042 until 2026-12-24, when it met the default branch.
- The type foundations said "above 36 px `text.display`" and did not say whether 36 is drawn or seen: a slide is drawn at 1920 px and seen at 1280, a cover drawn at 1200 and seen at 390. The pages drew one ink, and the check of the contrast measured another (finding 8 of the crit). The analysis: `.ai-docs/reports/systems/2026-12-24-type-foundations.md`, "Colour".

## Drivers

1. One source (principle 9): the page and the check read one datum.
2. The target of contrast is for what the eye meets: at most Lc 90 for text over 36 px, by ARC Gold (ADR 0006).
3. The standard format, with nothing of ours in it (ADR 0008, 0024).

## Options

| Option | One source | What the eye meets | Standard format |
| --- | --- | --- | --- |
| Status quo: a rule in words | no: page and check differed | not said | yes |
| The name of the color token in the `$extensions` of the style (chosen) | yes | yes, a value for each medium | the standard members stay alone enough for size and line |
| A table that pairs style and color | no: one style in two places | yes | yes |

## Decision

- Chosen (the user decided): each style holds the name of its ink in each medium, `"ink": "color.text.primary"` or `"color.text.display"`, beside its figures and its trim, under the key of ADR 0097.
- The rule that gives it: over 36 px as seen, `text.display`; up to 36, `text.primary`. A slide counts two thirds of its pixels, a cover 390 of 1200.
- `label` and `strong` may take the ink of a state, and `label` the secondary and the inverse: they are the exceptions, written in the same data.
- The ink is that of the style at its default size. A title of 30 px read at 200% is 60 px and keeps `text.primary`: Lc 96.8 on the light page. More contrast than the most asked, for a reader who asked for larger text, is accepted.
- Why it wins: the first two drivers. It loses on the third: a tool that ignores `$extensions`, as Figma, does not see the ink.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 1 | the title of a slide drawn at Lc 96.8, and measured at 85.4 | never |
| A table beside the styles | driver 1 | this fault, with two places that disagreed | the ink changed with the theme by more than its token already does |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A size changes and its ink does not follow | the check of the contrast refuses an ink that is not that of its size | seeded: the title of a slide in `text.primary`, refused |
| The sync to Figma loses the ink | it writes the ink as the fill of the style | none: the sync does not exist |

## Confirmation

- None automated yet: a unit test planned with the tokens, in `tokens/`, over `internal/contrast`.

## Critique

- `.ai-docs/reports/crits/2026-12-24-design-systems-type-foundations.md`, B5, accepted: the critic compared the pages with the matrix, and found a slide title at Lc 96.8 where the design had written 85.4. No critic read this form: it is the fix of a crit "ready with fixes" (ADR 0016).

## Consequences

- The titles and names of slides are softer than in the first round. `ink` is a member of a published interface, with the door of ADR 0097 from 1.0.0.

## Revisit when

- The DTCG format gives a composite text style a place for its color.
