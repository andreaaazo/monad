<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0040. On paper a page of a chosen dark prints in the colours of the light theme, and Brand keeps its black

- Status: Accepted
- Date: 2026-12-23
- Area: `design`
- Decided by: user

## Context

- PDF in A4, on screen and printed, is supported, and nobody had decided what a dark page prints. A browser prints without grounds by default, so "a chosen dark prints dark" was false: the paper is white, the text pale, and the native fields are dark slabs whose words cannot be read.
- The analysis: `.ai-docs/reports/crits/2026-12-23-style-sheet.md`, finding 1.

## Drivers

1. Every word can be read, on paper too (principle 21).
2. The page keeps the character of the brand (principle 20).
3. Little ink, and nothing the reader must set.

## Options

| Option | Words, without grounds | Character | Ink |
| --- | --- | --- | --- |
| Status quo | a field at Lc 0, the text at 53 to 62 | the node is an empty ring | little |
| A chosen dark prints in light, Brand keeps its black (chosen) | fields at 103, labels at 105; Brand as on the screen, its empty native field included | the paper of the route; Void Black for Brand | little for dark, much for Brand |
| Both print as on the screen | as on the screen | whole | a full sheet for each dark page |
| A chosen dark prints in light, Brand as today | dark is cured; Brand stays at Lc 0 | Brand has no black | little |

## Decision

- Chosen (the user decided): the second row. In print the chosen dark takes the light scheme; Brand asks the browser to keep its grounds, with `print-color-adjust: exact`.
- Why it wins: it is the only one where every word of a dark page can be read and Brand stays Brand. It loses on the ink of a Brand page, which is a cover more often than a text.
- Details: `.ai-docs/topics/design.md`, "What is supported".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 1 | `paper-dark-controls.png` of the crit | never |
| Both as on the screen | driver 3 | a dark ground on each sheet | a reader needed the exact screen in a PDF |
| Brand as today | driver 1 | `paper-brand.png` of the crit | Brand never held a native field, nor text |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| `print-color-adjust` is a hint, and a browser may ignore it | the words of a Brand page then print pale, as today | tried in the pinned Chrome alone |
| A filled button loses its fill and prints a pale label, Lc 47 | the same property on the button, said by `README.md`, then in the component | tried: `paper-dark.png` of the crit |
| Nobody can export a dark PDF of a dark page | none: it is the cost of the choice | none |
| The brand file does not use Void Black for "large printed colour fields without production testing and proofing", and a printed Brand page is one | `README.md` asks for a proof before a print run | read on 2026-12-23; the user did not have it when deciding |

## Confirmation

- `tokens/browser_test.go`, its combinations on paper, read during a real print, fails without each of the two rules. The images are in the folder of `.ai-docs/reports/reviews/2026-12-23-implementation-style-sheet.md`.

## Critique

- `.ai-docs/reports/crits/2026-12-23-style-sheet.md`. The strongest objection, of the visual critic: the regression is blocking, since the user had been told only that "a chosen dark prints dark". It was accepted, and this decision is its fix.

## Consequences

- A Brand page has a grey frame in its margins, unless the document, Brand as a whole, gives `@page` the ground of the page. With `margin: 0` in its place, the text touches the edge of the paper from the second sheet on (`paper-brand-two-sheets.png` of `.ai-docs/reports/crits/2026-12-24-style-sheet.md`).
- Each component that draws a mark, a bar or a fill as a ground says whether paper keeps it.

## Revisit when

- A product prints or exports pages, or the covers and decks are made from the style sheet.
