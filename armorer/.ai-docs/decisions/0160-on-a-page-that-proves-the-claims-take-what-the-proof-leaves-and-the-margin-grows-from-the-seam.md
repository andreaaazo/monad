<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0160. On a page that proves the claims take the room the proof leaves, and the margin grows from the seam

- Status: Accepted
- Date: 2026-12-30
- Area: `design`
- Decided by: the manager session, on the user's delegation of 2026-12-30

## Context

- A claim is a measured result in large type; its proof is the text beside it; the seam is the half line between the two. ADR 0145 decided a column of claims that grows, and a margin that grows with the window. ADR 0159, later and built, put a claim beside its proof from a window of 56 rem, `window.seam`, and wants the proof 32 rem wide there.
- **Both of the first do not fit the second.** Names, half a line and measure are 20 + 0.875 + 32 = 52.875 rem of a part. A window of 56 rem leaves 1.56 rem at each side. The margin signed by ADR 0145 has 2.68 there, and the proof gets 476 px of its 512.
- **This ADR wins on these lines of ADR 0145:**
  - "From a part 53 rem wide … the column of the claims starts at `page.names`": on a page it starts at a window of 56 rem. A part inside a page still wants 53;
  - "the margin grows with the window, from 18 px at 320 to 56 at 1200", with "a new token, `window.least`": it grows from 56 rem, and the token is not born;
  - "`window.wide` alone stays", and "`window.seam` and `window.stack` go away": `window.seam` stays. `window.stack` goes;
  - the one jump of a page is at 896 px and of 348, not at 938 and of 337.
- **And on one line of ADR 0159:** "Under 75 rem every context has the column of Product, 20 rem". The column grows there, from 334 px at 896 to 528 at 1155.
- The design, its measures and its renders: `.ai-docs/reports/designs/2026-12-30-page-grid-and-margin.md`.

## Drivers

1. The proof keeps its whole measure wherever a claim stands beside it, since the size of the claim is counted on those lines (ADR 0159).
2. No proof gets narrower, and no margin smaller, while a window grows; the text changes place once at most (principle 21, ADR 0145).
3. A window has the air that the signed design drew (ADR 0145).
4. Few names, since each is a one-way door from 1.0.0 (principle 17).

## Options

Measured on the page to copy of `docs/web.md`, at each pixel from 320 to 1920.

| Option | Whole proof | One jump, never less | Air at 768 px | Names |
| --- | --- | --- | --- | --- |
| Status quo: a fixed column, a step of the margin at 1200 | yes | **no:** 334 px at 896 and 246 at 1200 | 18 px | `window.stack` |
| The claims grow, the margin as signed, from 20 rem to 75 | **no:** 476 px at 896, whole from 938 | yes: 334 px | 37 px | one more, `window.least` |
| The same, and the margin falls to 18 px at 896, then grows | yes | **no:** 43 px at 895, 18 at 896 | 37 px | one more |
| **The claims grow, and the margin from 56 rem to 75** (chosen) | yes | yes: 348 px at 896 | 18 px | none more |

## Decision

- Chosen:
  - **the grid:** `page.names` is 20 rem in every context, `page.claims` is new, 33 rem, and `page.measure` is 32 rem in every window. From 56 rem the column of the claims takes what the half line and the measure leave, between the first and the second;
  - **the margin** is 1.125 rem up to `window.seam` and grows evenly from there to 3.5 at `window.wide`. The style sheet writes it from the four values;
  - **`window.stack` goes.** A table folds where its own words no longer fit, so the width is of each table: 23 rem stays, as the number of the one in the page to copy.
- Why it wins: it is the only one that keeps the first two drivers, and it adds no width.
- **What it costs, on the third driver:** from 390 to 895 px a page has less air than the signed design, 18 px where it drew 21 to 43. It is seen most at 768, a tablet held upright. That a whole proof is worth more than that air **is a judgement, not a thing proved: it is to be tried with people.**
- **A wide claim beside a narrow proof was drawn,** "+1,234 MiB/s" and "123 Mbit/s" at 896, 960, 1024, 1088, 1155 and 1168 px, in Evidence, Brand and Product. The claim gets smaller, 46 px tall at 896 and 69 from 1155; **the height of the proof does not change:** three lines, 84 px, at every width.
- Details: `.ai-docs/topics/design/space.md`, "Three compositions".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 2 | the sweep of today | never |
| The margin as signed | driver 1 | the sweep of the signed margin; `896-today-signed-chosen.png` | a claim stood beside its proof from 58.5 rem: ADR 0159 says 56 |
| The margin that falls and grows again | driver 2 | the same sweep, worked out from its values | nobody saw the window change |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| Someone moves one of the four values, and the pair no longer fits at 56 rem | the sum is a test, not a sentence | `TestTextStandsInsideTheMargins`, red with the narrow margin at 1.6 rem |
| A page on a tablet looks tight | none: it is the cost above | a hope, until people see it |
| A scroll bar takes 15 px of the window | the proof gives them up, 511 px of 512 at 896, as ADR 0159 accepted | measured, not a test |

## Confirmation

- `TestTextStandsInsideTheMargins`, `TestTheColumnOfTheClaimsHoldsTheOneOfTheNames`, `TestNoContextChangesALength`, `TestThePageToCopyHoldsWithThePackageAlone`, `TestThePageToCopyIsAsWideAsAPhone` and, in `internal/css`, `TestWriteGrowsALengthFromOneWidthToTheOther`: they come with the two increments of the design.

## Critique

- `.ai-docs/reports/reviews/2026-12-30-design-page-grid-and-margin.md`, by two critics of the code and one of what is seen. The strongest finding: ADR 0145 says that "a wide table takes the whole width", this ADR took that away and did not name it, and a table of six columns that fits today at 960 and 1024 px made the page scroll sideways.
- What it changed, decided by the manager session on the user's delegation, 2026-12-30:
  - **that line of ADR 0145 stands.** A table that does not fit beside the claims starts at the margin;
  - **the margin that falls at 896 px was refused for the wrong reason.** ADR 0145 forbids a text to get narrower, not a margin: that clause of driver 2 is of this ADR alone. Drawn, that margin has more air, 37 px at 768 and 43 at 895, and at 896 its fall is not noticed, since the whole page changes form there. It loses because it asks for one more public name and one more rule. The air can be added later, and breaks nothing;
  - **an option was missing:** a margin that grows slowly to 25 px at 896, then to 56 at 1200. It loses: 5 px more at 768, and beside a scroll bar the proof has 497 px of its 512.
- `.ai-docs/reports/crits/2026-12-30-page-grid-and-margin.md`, of what was built, by one critic of what is seen and one of the system. The strongest finding: names beside claims kept `page.names` and left the seam, 208 px from the claims at 1440 px, against ADR 0145. They take the column of the claims now, and `docs/web.md` says so.
- What else it changed: a table that does not fit takes its heading to the margin with it, by a box that finds by itself where it fits (the manager session, on the user's delegation, 2026-12-30); and in a box as wide as what it holds the proof keeps its measure.
- What it saw and left: with short values a page leans right from about 960 to 1300 px, the price of a column with room for a long one.

## Consequences

- Between 896 and 1199 px what starts on the seam and is wider than the measure, a title or a wide table, has less room: 512 px at 1024, for 654. In Product it has less from 1200 too, since the column of the claims takes 33 rem there, for 20.
- At 896 px the title goes from the whole page to the seam, so its box is narrower there, as before this ADR.
- No context changes a length any more.
- No version is published: before 1.0.0 a name may still go (ADR 0011).

## Revisit when

- People find a page tight between 390 and 895 px.
- A part of a page changes its form by its own room: `window.seam` becomes a width of the part, as ADR 0159 says.
