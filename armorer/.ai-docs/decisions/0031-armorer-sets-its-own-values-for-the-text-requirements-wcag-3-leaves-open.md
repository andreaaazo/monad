<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0031. Armorer sets its own values for the text requirements WCAG 3 leaves open, and its minimum sizes

- Status: Accepted
- Date: 2026-12-23
- Area: `design`
- Decided by: user

## Context

- ADR 0006 pins WCAG 3, APCA and ARC Gold, and left the minimum size to a type brief: ARC's main page asks 18 px and its test page 16. WCAG 3, Editor's Draft of 9 December 2026, leaves "[values to be determined]" for blocks of text and text style.
- Asked for the values, the user answered: "Why WCAG 2.2? We said only and solely APCA, no? If so, adopt them all." So this is said: contrast is APCA alone; APCA and ARC, searched on 2026-12-23, give no value for line length, line height or margins; WCAG 2.2 lends a number and is no target.

## Drivers

1. Accessible by default (principle 21): each requirement of the target has a value a check can fail.
2. Each claim with its source (principle 15).
3. The page still works in each medium: controls, and a CV in A4.

## Options

| Option | A check can fail | Sourced | Works in each medium |
| --- | --- | --- | --- |
| Status quo: 18 px until a brief, no other value | size only | yes | not in A4 nor in controls |
| 18 px everywhere, 13.5 pt in A4 | yes | yes | A4 holds 354 words a page against 466 |
| The sizes and values below (chosen) | yes | all but four, which are the agency's | yes |
| Only the values that have a source | in part | yes | yes |

## Decision

- Chosen (the user decided). Sizes, at the size of use: 18 px for all that is read; 16 px at weight 500 or more for the short text of controls in Product; 12 pt in a page of A4; 12 px for secondary text that proves nothing, such as bylines and footers.
- Values: lines of at most 80 characters, 45 to 75 the aim; line height 1.5 or more from three lines on; paragraphs apart by at least 1.5 times the line spacing; side margins at least the size of the text; start-aligned, never justified; no hyphenation; no capitals for style; normal width; underline for links only; letter spacing never tighter than the font's up to 24 px; text to 200%, one column at 320 px and the reader's own spacing, with nothing lost; what a face or a size says is in the markup too.
- Text under 14 px takes the contrast of the 14 px row of ARC, with no reduction, since ARC's table has no value for it. Proof never takes the reduction for secondary text.
- Why it wins: every requirement can be checked, in every medium. It loses on size: at 16 px Inter's x-height is 8.7 px, under ARC's 9. The better practice is 18 px there too; user's decision.
- Details: `.ai-docs/topics/design.md`, "Accessibility target".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 1 | the draft's own "[values to be determined]" | never |
| 13.5 pt in A4 | driver 3 | the words a page holds, measured with Inter, margins of 20 mm, line height 1.5 | documents were read on a screen only |
| Only sourced values | driver 1 | margins, width, capitals and hyphenation would have none | the draft filled them |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| WCAG 3 sets other values | pinned by date; read again at each new draft | the next reading |
| Four values rest on the agency alone | named as such in the brief | the first crit of a route |

## Confirmation

- Criteria 1, 2, 8 and 9 of the brief, on each render; a unit test of the sizes once the tokens exist.

## Critique

- `.ai-docs/reports/briefs/2026-12-23-type-language.md`, "Independent critique", finding 8, accepted: the draft claimed ARC Gold without saying where the sizes of the user miss it.

## Consequences

- The colour pairs, measured at 18 px, are measured again at 16 px, at 12 px and in large titles.
- A small and pale byline is not possible: under 14 px, text of weight 400 needs Lc 100.

## Revisit when

- A new draft of WCAG 3 or of ARC gives a value for one of these.
