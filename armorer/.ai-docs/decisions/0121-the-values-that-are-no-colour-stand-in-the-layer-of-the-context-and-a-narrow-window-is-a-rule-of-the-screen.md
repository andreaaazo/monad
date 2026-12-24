<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->
# 0121. The values that are no colour stand in the layer of the context, and a narrow window is a rule of the screen

- Status: Accepted
- Date: 2026-12-24
- Area: `armorer`
- Decided by: Claude, approved by the manager session on the user's delegation

## Context

- The signed plan of the space gives its trial a third layer, `armorer.medium`, a rule `@media (width < 75rem)`, and an attribute `data-medium` for a slide and a cover (`.ai-docs/reports/systems/2026-12-24-space-and-shape-foundations-3.md`, "Plan", 2). It left the form of the narrow window to this design.
- Read in the pinned browser, that trial gives 8 wrong values of 3328, and a slide saved as a PDF takes the distances of A4: 25 px for 56.
- The analysis: `.ai-docs/reports/designs/2026-12-24-values-in-the-style-sheet.md`, Choices 2 to 5. This ADR wins on those three lines of the plan.

## Drivers

1. Each view has its signed value, in every section and on paper (principle 11).
2. Few public names, each a one-way door from 1.0.0 (principles 10 and 17).
3. The native mechanism (principle 8).

## Options

| Option | Signed values | Public names | Native |
| --- | --- | --- | --- |
| Status quo: no value but a colour | none | none | — |
| The layer of the context, `@media screen and (width < …)` (chosen) | 3328 of 3328; 6144 of 6144 with the data beside | none | yes |
| The signed trial | 3320 of 3328 | a layer, an attribute | yes |
| A container for the narrow window | 172 wrong of 3328: `:root` has no container above it | none | not for the page |

## Decision

- Chosen: a value that is no colour is a custom property of `:root`, in the layer of the context. What some context changes is written again on `[data-context]`, then on the context that changes it. A narrow window is `@media screen and (width < …)`, with the width taken from a token; paper is `@media print`, after it.
- A slide and a cover have no rule yet (decided by the manager session on the user's delegation). The increment that draws the pieces brings `data-medium` with their PDF: `.ai-docs/topics/design/composition.md`, "Canvases".
- Why it wins: on the first two drivers. It loses one case to the trial: a product that sets `--page-names` on `:root` alone is not followed inside a section with a context, and sets it on the context, for the window it means. Accepted: the same cause gives the trial its 8 wrong values.
- Details: `.ai-docs/topics/design/space.md`, "The tokens".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| `armorer.medium` | driver 2 | no value shares a name with a colour, so the order of the rules is enough | a product had to put its rules between the two |
| `@media` with no `screen` | driver 1 | on A4 the width is that of the page: a value that narrow changes and paper does not prints narrow (tried) | nobody printed |
| A container | driver 1 | CSS Conditional 5, 30 October 2025: with no container above, the query is unknown | a page were shown in a pane of another |
| `data-medium` now | driver 2 | its PDF, its states (ADR 0054) and a dark slide are not designed | a page drew a slide today |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A page changes the text size of `html`: the distances follow, the width of the rule does not (Media Queries 4, 1.3) | `README.md` says it with the tokens of the space | none: a hope |
| A value follows the theme one day | refused by name | a case of `TestWriteRefusesAValueWithNoForm` |

## Confirmation

- `TestWriteGivesTheValuesOfEachMedium` and `TestWriteGivesAValueThatOneContextChangesInOneMedium`; the browser reads the real ones with the tokens of the space.

## Critique

- `.ai-docs/reports/reviews/2026-12-24-design-values-in-the-style-sheet.md`: the strongest objection is that the advice planned for `README.md`, a value set on `:root, [data-context]`, also beats the narrow window and paper, 512 wrong values of 3328 (finding 5, critic A). It holds, and the advice changed: `.ai-docs/topics/design/space.md`, "Open points".

## Consequences

- Without `narrow` in the document the style sheet does not change by a byte.
- The list of media of a token (ADR 0088) is read by a test and not by the generator, as long as every medium the sheet draws is on it. The increment of the slide reads it.

## Revisit when

- The style sheet draws a slide or a cover.
