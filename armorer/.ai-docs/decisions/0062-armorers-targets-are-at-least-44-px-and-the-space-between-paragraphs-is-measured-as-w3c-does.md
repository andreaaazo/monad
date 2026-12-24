<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0062. Armorer's targets are at least 44 px, and the space between paragraphs is measured as W3C does

- Status: Accepted
- Date: 2026-12-23
- Area: `design`
- Decided by: user

## Context

- ADR 0031 gives a value to what WCAG 3 leaves open. It says nothing of the size of a target, the area that answers a click or a touch; WCAG 3, Editor's Draft of 9 December 2026, has no requirement for it.
- One of its lines, "paragraphs apart by at least 1.5 times the line spacing", can be read in three ways, and the pages of the signed route pass one of them only. This ADR wins on the reading of that line; the rest of 0031 stands.
- Contrast is APCA alone (ADR 0006): here too WCAG 2.2 lends numbers and is no target.

## Drivers

1. Accessible by default (principle 21): a check can fail on the value.
2. Each claim with its source (principle 15).
3. It works by mouse and by touch, in a window and on a phone.

## Options

| Option | A check can fail | Sourced | By mouse and by touch |
| --- | --- | --- | --- |
| Targets, status quo: no value | no | no | unknown |
| Targets of 24 px | yes | WCAG 2.2, 2.5.8, level AA | under the 28 pt that Apple gives as the minimum on a phone |
| Targets of 44 px (chosen) | yes | WCAG 2.2, 2.5.5, level AAA; the default of Apple on a phone | yes |
| Targets of 48 px | yes | Material 3 | yes, with the tallest rows |
| Paragraphs, from top to top: 14 px between them, for 18 on 28 | yes | the words of 0031, read on distances | not a driver here |
| Paragraphs, W3C's measure: 26.5 px for Inter, 18 on 28 (chosen) | yes | Understanding 1.4.8 | not a driver here |
| Paragraphs, the empty space itself: 42 px, for 18 on 28 | yes | the words of 0031, read on the gap | not a driver here |

## Decision

- Chosen (the user decided). A target is at least 44 by 44 CSS px. A link inside a sentence or a block of text is exempt, as in WCAG 2.2. The area may be larger than what is drawn.
- Chosen (the user decided). From the top of the last line of a paragraph to the top of the first line of the next there is at least 250% of the font's own single line. As a gap: 2.5 × single line − line height, where the single line is the ascent, descent and line gap of the font at that size.
- What Claude computed from it, on the files of the four families, and the user did not see: the gap depends on the family. Inter asks 26.5 px at 18 on 28, and 24.4 at 16 on 24; Literata, whose single line is 1.485 of its size, asks 38.8 and 35.4. One whole line is enough for Inter at 18 on 28, not for Literata, nor for the CV by 0.4 px.
- Why they win: both have a source and a check can fail on them. 44 loses to 24 on the rows a view can hold; accepted, since a list can still answer on its whole row.
- Details: `.ai-docs/topics/design/space.md`, "Accessibility".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| No value | driver 1 | no ADR and no topic names one | never |
| 24 px | driver 3 | Apple's guidelines, Accessibility, read on 2026-12-23: 44 pt as default, 28 as minimum | Armorer were used by mouse alone |
| 48 px | the density of Product, with no gain a source of ours asks for | Material 3, density | a platform of Monad asked for it |
| Paragraphs from top to top | driver 2 | W3C's text gives another measure | W3C changed its text |
| Paragraphs, 42 px of gap | driver 2; none of the 19 pages measured has as much | the report below, "Live pages: the gaps" | readers proved it better |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| 44 px is no multiple of a line of 28, and breaks the rhythm of a list | the space brief receives both numbers | the first crit of its routes |
| A drawn control is smaller than its area, and two areas overlap | areas never overlap | a check on the boxes of each render, not written yet: a hope until then |
| WCAG 3 sets its own values | pinned by date; read again at each new draft | the next reading |

## Confirmation

- None in code yet. Each render of a route or a component is measured in the browser: the box of each target, the gap between paragraphs.

## Critique

- `.ai-docs/reports/research/2026-12-23-landscape-space-and-shape.md`, "Independent critique", finding 5, accepted: the draft gave W3C's reading as the only one; the three were put to the user. The value of the target was in the draft that critic read, as an open point, and no finding is against it. This text was written after.

## Consequences

- The signed route of the type (ADR 0032) keeps its rule for text and misses both values in its pages: 18 px between paragraphs, choices of a filter 36 px high, links of the menu 21. Its buttons are 44. The foundations correct them; its report is a photo and does not change.
- A page of prose in Literata needs more than one line between paragraphs, or another way to part them.

## Revisit when

- A new draft of WCAG 3 gives a value for one of these.
