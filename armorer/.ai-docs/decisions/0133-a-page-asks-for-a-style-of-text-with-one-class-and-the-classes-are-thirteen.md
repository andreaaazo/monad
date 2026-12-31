<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0133. A page asks for a style of text with one class, and the classes are thirteen

- Status: Accepted. The user confirmed it, 2026-12-31 (ADR 0170)
- Date: 2026-12-25
- Area: `design`
- Decided by: Claude, approved by the manager session on the user's delegation. The user confirms it before 1.0.0

## Context

- The tokens hold thirteen styles for a page, `type.<role>` (ADR 0097), and no file that a page can link holds them. The third increment of `.ai-docs/reports/systems/2026-12-24-type-foundations.md` puts them in the style sheet. Its words were "for each role its properties and one class".
- A style is up to eleven declarations: family, size, weight, spacing, line, ink, figures, ligatures, trim, wrap, and the break of a long word. From 1.0.0 a public name leaves only through an alias kept for one major version (ADR 0011).

## Drivers

1. No silent loss, from principle 11: a page that asks for a style gets all of it.
2. The fewest names to keep, from principle 10 and ADR 0011.
3. It holds in every place where a text can stand: a nested context, a filled button, a highlight.

## Options

| Option | No silent loss | Fewest names | Every place |
| --- | --- | --- | --- |
| Status quo: each page copies the values | no: a changed size reaches nobody | none | by hand |
| A class for each style, `.type-body` (chosen) | yes: one name, the whole style | 13 | all but a pseudo-element and HTML that a page does not write |
| The class, and a property for each part, `--type-body-size` | no: a page takes the size and leaves the line, a size with no role (ADR 0097) | 13, and about 65 | all |
| A property for each style with the short form `font` | no: `font` holds neither spacing, ink, trim nor wrap, and it resets the figures | 13 | all |

## Decision

- Chosen: one class for each style, thirteen today: `.type-name`, `.type-title`, `.type-heading`, `.type-claim-2`, `.type-claim-3`, `.type-claim-4`, `.type-voice`, `.type-proof`, `.type-body`, `.type-strong`, `.type-label`, `.type-data`, `.type-code`. The sheet names no property for a part of a style. A role more is a minor version (ADR 0097); one taken away or renamed is a major one.
- **The words are those of the tokens, which the user decided** (ADRs 0093, 0096, 0097): `type.claim.3` is `.type-claim-3`. So who knows one name knows both, and a role renamed before 1.0.0 renames its class. The prefix `type-` follows `--space-` and `--page-`, which name no brand either.
- **Two names wait for the user, before 1.0.0,** since only they can change them:
  - `.type-name`, the weakest: who has not read `README.md` puts it on the name of a person in a table, and gets 138 px. The other name is `opening`;
  - `.type-claim-2`, `-3` and `-4`, or one `.type-claim`, which measures the proof by itself. It draws the same in 72 pairs of 72, and the number, written by hand, goes wrong: the first draft of `README.md` gave `-3` to a proof of two lines.
- A class changes by itself in a narrow window, on paper and in each context, also nested, by the nearest `data-context` above the text.
- **A style whose ink is that of the page writes no colour.** It takes the one of the text around it, so a label on a filled button, a strong word in a highlight and a section with its own theme stay legible. A style over 36 px writes its own ink (ADR 0102).
- `.type-code` and `.type-strong` inside another style take its size and its line.
- **Who has a pseudo-element or HTML that others write:**
  - a pseudo-element takes the style of its element: put the class there. Words that need another style are an element of their own, as the name of a column that a narrow table repeats in each cell;
  - HTML made by a program, as from Markdown, gets the classes from that program, which adds one to each element it writes, or in a step after it;
  - never copy the values. A case that neither covers brings its need here: a property added later is a minor version, one taken away is a major one.
- Why it wins: on all three drivers but the pseudo-element, which the lines above cover.
- Details: `.ai-docs/topics/design/type.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 1 | `README.md` says that the sheet does not hold the styles | never |
| Class and properties | drivers 1 and 2 | two cases of the signed pages ask for one: a label in a `::before`, for which an element does, and the header of a row that is strong only where the table is stacked. The second waits for the component of the table | that component found no other form |
| One class for the claims, `.type-claim` | a decision of the user, ADRs 0097 and 0101 | the same drawing; but 138 px without its box, and one spacing for three sizes | the user chose it, above |
| Another prefix, `text-` or `armorer-type-` | driver 2 | the first is what utility classes use; the second is longer than every other name of the sheet | a product met a collision: WordPress writes `type-<kind of post>` on each post |
| A property with `font` | driver 1 | tried: tabular figures and `code` without ligatures are lost inside it | `font` held the rest |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A class loses to a rule of the product | the sheet stands in its own layers, so a product wins on purpose | the test of the order of the layers, there today |
| A class name collides with one of a product | the prefix `type-` | none: a hope |
| A name proves wrong after 1.0.0 | an alias with `$deprecated` for one major version (ADR 0097) | none yet: the reader refuses `$deprecated`, and an alias of a style has no ink. Due before 1.0.0 |
| A title with its own `data-context` takes the size of the context above it | `README.md` says where the attribute goes | none: a hope |

## Confirmation

- A test compares the classes of the sheet, of `README.md` and of `CHANGELOG.md` with the signed styles, both ways. The browser test compares each part of each class with its token, in each context, theme, window and on paper.

## Critique

- `.ai-docs/reports/reviews/2026-12-25-design-type-styles.md`: ready with fixes. Its strongest finding here: the names were the door, and no option weighed them (finding 6). They are weighed above.

## Consequences

- The thirteen names are a one-way door from 1.0.0. So are three things that a page writes with them: the address `fonts/fonts.css`; the names of its fonts, as `Inter fallback`, for who hosts the files alone; and what a claim asks of the box around it, `container-type` and `.type-proof`.
- **The names of the font files are not promised** (decided by the manager session on the user's delegation, 2026-12-25; the user confirms it with the rest). ADR 0033 already expects one to change, JetBrains Mono as a WOFF2. A page takes the folder whole and names the sheet alone. A program with no page loads a file by its name, so it is told the same: the four that the styles take are in `fonts/fonts.css`, all of them in `fonts/fonts.json`, and each change is a line of `CHANGELOG.md`. Not chosen: to promise them too, which makes of each changed font a major version or a second copy of the file. ADR 0135 of the resolved views, not merged yet, promises the family inside a file and never the name of the file: the two agree.
