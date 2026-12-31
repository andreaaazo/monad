<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0096. All that is read has one size, and eleven roles say what a text is

- Status: Accepted
- Date: 2026-12-23
- Area: `design`
- Decided by: user

## Context

- Its number was 0036 until 2026-12-24, when it met the default branch.
- The route (ADR 0032) and its principles (ADR 0094) say how large a claim is and that a role has one step in each medium. The list of the roles (ADR 0093), their sizes, the phone and the enlarged text were left to the foundations. ADR 0032 has a line with 59, 99 and 139 px: this one wins on it. The analysis: `.ai-docs/reports/systems/2026-12-23-type-foundations.md`.

## Drivers

1. The proof stays at reading size (ADR 0030).
2. One size for a role, and the least to choose (ADR 0094).
3. A text is named by what it is, never by how large.

Constraints of the user: the four faces (ADR 0028, 0029), the values of ADR 0031, the claims of ADR 0032.

## Options

| Option | Proof at reading size | One size for a role | Named by what it is |
| --- | --- | --- | --- |
| Status quo: sizes written page by page, as in the pages of the route | yes | no | no |
| One size of text, told apart by face, weight and place (chosen) | yes: 18 px everywhere | yes | yes |
| A ramp of 12, 14, 16 and 18 px, as most systems | no: conditions and limits go to 12 or 14 | no | no |

## Decision

- Chosen (the user signed): eleven roles, `name`, `title`, `heading`, `claim`, `proof`, `body`, `strong`, `voice`, `label`, `data`, `code`. All that is read is 18 px on lines of 28, 16 px (12 pt) on 25 in A4, but for `voice`, 24: the one paragraph where the author speaks. Headings are 24 px, titles 30, and 58 where Product and Brand open a wide page.
- A claim is 58, 98 or 138 px for a proof of two, three or four lines: the formula of ADR 0032 cut down to the whole pixel, so that it is never taller than its proof. A window under 75 rem has one step, 58 px.
- A claim grows with the text of the reader, up to the width of the page (the user decided).
- 16 px for controls and 12 px for secondary text stay out, since no page needs them (the user decided). The floors of ADR 0031 stay.
- Why it wins: on the first driver, wholly. It loses on rank: in a list, dates and codes are as loud as the names. Accepted by the user.
- Details: `.ai-docs/topics/design/type.md`, "The roles"; that the one step of 58 px holds under 56 rem and not under 75, which wins on that line of this ADR: ADR 0159; that a quote may have more than one paragraph, which wins on that line too: ADR 0166.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | drivers 2 and 3 | the pages of the route differ in size for one role | never |
| A ramp of small sizes | drivers 1 and 2 | `small.png` of the report | a real dense product could not be used at 18 px: it asks for one role, not for a ramp |
| 98 px for a claim on a phone | the value stays whole | 95 of the 168 values of the benchmarks break in two lines at 390 px | values were all as short as "38 ms" |
| A claim that stays at 58 px on enlarged text | one thing rises (ADR 0030) | at 200% the title is 60 px (`enlarged.png`) | never |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| Someone writes a smaller size by hand | a need asks for a role, with its text and why the others fail | the check that refuses a size outside the roles; until it exists, a hope |
| A changed colour takes a text under its contrast: the thinnest margin is Lc 0.8 | each ink is measured on each ground, at the size and weight of each role | a unit test, planned with the tokens |
| A state word on a dark sheet at weight 500 misses its contrast | there it takes `strong` | the same test |
| With the reader's own spacing at 320 px a claim breaks in two lines and passes its proof by 5 px | accepted: no word is lost | the audit of the report |

## Confirmation

- None automated yet: the tokens of the type are not built. The plan of the report names each test.

## Critique

- `.ai-docs/reports/crits/2026-12-24-design-systems-type-foundations.md`: ready with fixes. Its strongest finding: the size of a claim is read from the name of its class and not from its real proof, so that a short proof on one line leaves the claim three times as tall (finding 1). The rule stands; its form changes.

## Consequences

- The space foundations start from a line of 28 px, and place names, text and claims.

## Revisit when

- A real screen of a product, or one of the first ten pages, needs a text that no role names.
