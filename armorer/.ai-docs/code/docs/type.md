<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# docs/type.md

A part of `.ai-docs/code/docs.md`. The reasons of its rules: `.ai-docs/topics/design/type.md`.

## What it holds

**`docs/type.md` has what joins several styles of the text since 2026-12-30,** for each medium. Three
rules left the home that the structure gave them (the manager session, on the user's delegation): T34, a
slide seen at two thirds and a cover at a third, holds for two media; T36, the other inks of a style,
joins two styles; T35, what a face says is in the markup too, holds in a program and in a PDF, and
`docs/web.md` keeps the elements of HTML. A page for every medium loses the exception that stood beside
the example: so read each of its rules against `docs/slide.md`, `docs/slide.html`, the page to copy of
`docs/web.md` and the values of a sheet and of a cover, and name there the media where it does not hold.
Two critics found eleven rules that had lost one. T6, one paragraph in the voice and more for a quote
alone, is on one style, so its home is the description of `type.voice` (ADR 0166). Why, with the options
rejected: `.ai-docs/reports/designs/2026-12-30-usage-rules-type.md`.

## The tests

`docs/type.md` is read by `tokens/type_page_test.go`, since what it says is held to the styles as they are
resolved:

- the face of each style, in every view, `type.claim.unclear` of a cover too; the style of a name in each
  of its places, a literal, with a word that the description of that style has; the claim of each number
  of lines, with its "or more", in every medium and in `window.seam`; the other inks of each style, both
  ways; the two texts at 600; the one style that a single medium has; and, by their descriptions, the inks
  that change at 36 px and those of a highlight and of an empty field;
- the limits, as numbers and with their direction, "80 characters at most": the window of a slide, the
  phone of a cover, the 36 px, the least size on a screen, on a sheet and in a control, the line height,
  the 28 rem. The 80, 45 and 75, and the 16 px and the 500 of a control, are literals: no token has
  them;
- that a slide is seen at two thirds and a cover at a third, worked out from the two canvases.

What no test holds of it: `.ai-docs/code/tokens/unheld.md`, "The styles of the text".

## Open points

- **One rule of the text is not in the guide:** T24, 12 px for a byline, since no style has it and the
  page would send its reader to break "no product has a size of its own" (the manager session, on the
  user's delegation).
