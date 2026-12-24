<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0051. An icon stands in a box with a line of its own, and its words need no markup

- Status: Accepted
- Date: 2026-12-24
- Area: `design`
- Decided by: user

## Context

- The rule of ADR 0046 held only in a line of text. As the item of a flexible row the icon shrank and left the line; a second paragraph, a list and a long first word broke it: `.ai-docs/reports/crits/2026-12-24-design-systems-icon-foundations.md`, findings 1 to 3.
- The analysis: `.ai-docs/reports/systems/2026-12-24-icon-foundations-2.md`, "Foundations". This ADR extends ADR 0046: size, ink and line still come from the word.

## Drivers

1. It holds wherever a product puts an icon (principle 9: a rule, not a case).
2. A product writes little, and what it gets wrong is seen (principle 11).
3. Few elements in the page (principle 10).

## Options

| Option | Holds everywhere | What a product writes | Elements |
| --- | --- | --- | --- |
| Status quo | no | the first word in an element of its own | two |
| A box that holds the drawing, with the line of its text (chosen) | eight places of eight, at most 0.38 px off | the box, then plain words | one |
| The fixes the crit tried | no: flexible rows forbidden | the first word cut out | two |
| A grid of two columns | yes | all the words in one element, or a loose `<code>` becomes a column | two |

## Decision

- Chosen: the box (the user signed the foundations that hold it). It does not wrap, and a word joiner written by CSS ties it to the word. An icon that starts a block or a control hangs, by a margin on the icon.
- Why it wins: on the three drivers. It loses nothing measured to the fixes of the crit, and one `span` to a bare drawing.
- Details: `.ai-docs/topics/icons.md`, "Size, line and distance".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 1 | 2.38 px off at 18 px in a flexible row | never |
| The fixes the crit tried | drivers 1 and 2 | the line is lost in a flexible row; a first word that is code or a link cannot be cut out | a browser broke the box |
| A grid | driver 2 | read in the rules of CSS: each loose element of a grid is an item | every message were one element already |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| Safari breaks the tie | the box alone holds in the public tests of Safari 27.3; the joiner beside a word is plain text | none: not tried |
| A drawing is pasted with no box | the markup is generated, and the check of the target sees the wrong size | the page of seeded faults |

## Confirmation

- The browser tests of increment 2 of that report: the line in eight places, the target, the seeded faults. None is in the repository yet.

## Critique

- None ran: it makes the fixes of a crit "ready with fixes". Strongest objection, by the author: the wrapper is one more element for every icon, for the sake of rows that a rule could have forbidden.

## Consequences

- The names of the classes are a sketch until `/progetta` fixes them; from 1.0.0 they are a one-way door.

## Revisit when

- An icon is drawn with no element in the page, as a font or a native symbol of the platform.
