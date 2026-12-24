<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Space and shape

A part of `.ai-docs/topics/design.md`: the language of space and shape, by its signed brief,
`.ai-docs/reports/briefs/2026-12-23-space-and-shape.md` (ADRs 0080 and 0081), its route
(ADR 0082) and its foundations, third round, which makes the fixes of the second crit:
`.ai-docs/reports/systems/2026-12-24-space-and-shape-foundations-3.md` (ADRs 0083 to 0092),
all signed by the user. The tokens are designed and not built: none is in `tokens/` yet.
They start from the foundations of the type, `.ai-docs/topics/design/type.md` (the user
decided).

## The language

- Proposition: in Monad's work you see what belongs together before you read it. Idea: the
  gap draws the form (ADR 0080).
- One set of spaces and one rule of shape serve every product. When two contexts want
  different things from one space, Evidence wins (the user decided, ADR 0080).
- One density; a second is added when a product asks for it with a real case (the user
  decided).

## Principles

- Near over airy: the space goes around what is tied, never inside it.
- The gap over the line, the line over the frame. A line is drawn where distance would say
  something false, as between the rows of a table; a frame is for what can be pressed or
  typed in, and for what covers. What the colour language signed stays: hairlines of
  structure, a chart's grid, a cover's frame, a section with its own ground, a highlight,
  the mark of a choice.
- Few lines of alignment over a place for each thing: at most four in Brand and Evidence.
- Fewer things over tighter things.
- A reason over a habit, in every shape: each corner, edge and layer is drawn from the
  artwork or from the content (the user decided). No shadow outside the artwork: what
  covers is told by its border and its ground (the user decided).

## The route

Route A, "A gap is a line left blank" (the user decided on 2026-12-24, ADR 0082). A distance
is counted in blank lines of its medium, and measures what is between things, never their
height. Each page hangs on one seam, a gap of half a line and not a stroke: names and claims
end on it, all that is read starts on it; in a narrow window they stand over their text. A
line is drawn only between rows that are pressed and between the rows of a table. What
covers takes the place of whole groups, which go blank, so no word is cut. Its pages are in
`source/A/` of `.ai-docs/reports/directions/2026-12-24-space-and-shape.md`; the values below
win over the ones drawn there.

The space and the shape that the route of the type shows were a sketch (the user decided on
2026-12-23), and this route replaces them. Two things in it miss ADR 0079, and the
foundations correct them: 18 px between paragraphs, and targets of 36 px in the filters and
21 in the menu. So does its gap between two claims, which misses ADR 0081.

## The tokens

16 tokens (the user decided, ADRs 0083 to 0092), in `source/tokens/` of the report of the
foundations.

- **Distances:** `space.within`, `.next`, `.group` and `.part` are ½, 1, 2 and 4 lines of the
  text of the medium: 14, 28, 56 and 112 px in a window, from a line of 28; 25 on A4, 56 on
  a slide, 70 on a cover. A distance runs from line to line, and no text that is read is
  trimmed to its letters; claims and names are (ADR 0090).
- **Which one:** a claim stands `space.within` from its proof, the node at the end of the
  proof; two results, and two items of a list, `space.next`; a title over its results, and
  two paragraphs in Literata, `space.group`, which asks `space.part` between a title and two
  of them (ADR 0081). The table of 26 rows is `source/src/steps.json` of that report.
- **The page:** `page.*` places the text in a window or on A4, says so in its `$extensions`,
  and has no value on a slide or a cover: `.ai-docs/topics/design/composition.md` places
  those (ADR 0088), and there a cover takes `space.within` between two groups, as a stated
  exception (ADR 0077). The top bar of a site stands at the margin, not on the seam (ADR
  0086).
- **The window:** `window.*` holds the widths where a page changes form, in rem, so that they
  follow the reader's text (ADRs 0083, 0087): one column under `window.seam`, 56, and the
  seam from there; a value over the next one under `window.stack`, 23; the wide margins and
  larger claims from `window.wide`, 75; the page centred over 90.
- **Edges** are square: `edge.rest` 1 px, `edge.active` 2 px for what acts or covers,
  `edge.off` dashed; round is only the ring of a choice of one and the node. A state is never
  told by a ground alone: 1 px at rest, 2 px under the pointer, and pressed two lines of 2 px
  with `edge.gap` between them, inside the first button in the ink of its words (ADR 0092).
- No token for a radius, a shadow or a density.
- In a window the line shows almost nothing against a step of 4 px: it is kept for one rule
  in five media.

## What covers

It stands on `color.surface.page`. The rows and groups it touches go blank, whole, and answer
nothing, counted again after a scroll (ADR 0091). Behind a dialog the text takes
`color.text.disabled`, which says "does not answer now" (ADR 0084). A dialog takes the place
of what it is about, and a menu hangs from the row of the first action (ADR 0089), on the
side with more room, and scrolls inside it (ADR 0091).

## Accessibility

- **Between paragraphs,** from the top of the last line of one to the top of the first line
  of the next, at least 250% of the font's own single line, as W3C measures it (the user
  decided, ADR 0079). As a gap: 2.5 × single line − line height, with the single line at
  1.21 of the size in Inter, 1.2 in Barlow, 1.485 in Literata, 1.32 in JetBrains Mono. For
  18 on 28 it is 26.5 px in Inter and 38.8 in Literata: one whole line is enough for the
  first only. It holds for every text of more than one line, an item of a list and a proof
  included (the user decided, ADR 0085).
- **Targets:** what answers a click or a touch is at least 44 by 44 CSS px, drawn or not; a
  link inside a sentence or a block of text is exempt (the user decided, ADR 0079). 44 is no
  multiple of a line of 28.
- **Groups:** from a group to the nearest thing outside it, in any direction, at least twice
  the widest gap inside it, or a drawn line between them (the user decided, ADR 0081). It
  holds between a level and the one that holds it, three levels at most in a view; a gap
  runs between the lines of a text or the drawn edges of a figure or a control. It is the
  value for the "sufficient surrounding space" that WCAG 3 leaves open.
- An edge that parts, answers or covers is a border or an outline, never a ground or a
  shadow alone, so that it stays in forced colours.

## Level references

In the folder of "Level references" of `.ai-docs/topics/design.md`, seen on 2026-12-23. Still
Curve (`type-owner-composition`) and Performance evidence (`type-owner-evidence`) set the
level (the user decided); no form is copied.

| Medium | Ordinary | Good | Excellent |
| --- | --- | --- | --- |
| A page that proves | `form-page-danluu` | `form-brief-oxide-rfd` | `form-page-distill` |
| A brand composition | `form-brief-modal` | `form-brief-rsms-inter` | `type-owner-composition` |
| Data | `form-brief-planetscale` | `form-live-govuk-table` | `type-owner-evidence` |
| An interface | `form-home-github` | `type-linear-app` | `form-interface-things` |
| What covers | `form-live-radix-playground` | `form-home-linear` | `form-cover-things`, without its shadow |
| A page of A4 | `type-arxiv-page` | `type-boe-page` | `type-nature-page` |
| A slide | `type-deck-ordinary` | `type-deck-evans` | `type-deck-figma` |
| A cover in a feed | `type-cover-cloudflare` | `type-cover-github` | `type-cover-vercel-kernel` |
| A specification of space | `form-govuk-spacing` | `form-atlassian-spacing` | `form-antd-spacing` |

## Open points

- **To build,** one increment at a time (the user decided the order). The first is built:
  `internal/dtcg` reads a line, `strokeStyle`, beside the lengths and the extensions of a token
  (`.ai-docs/code/internal/dtcg.md`), so the signed files load. The modifier `medium` is built,
  but for `narrow` (ADR 0053). What a new group must bring is in `.ai-docs/code/tokens.md`, "A
  group or a medium more". The second is built too: the style sheet takes a length, a line and a
  narrow window (`.ai-docs/code/internal/css.md`, "A value that is no colour"). The third brings the
  tokens. The trial of the third round no longer holds where it differs from what is built (ADR
  0121):
  - no layer `armorer.medium`: the values stand in `armorer.context`;
  - a narrow window is `@media screen and (width < 75rem)`: with no `screen` it reaches A4 too;
  - what a context changes, `page.names`, is written again on each section with a context. In the
    trial a section of Evidence inside a page of Product keeps the 20 rem of Product, and not 33;
  - a slide and a cover wait for the increment that draws them (decided by the manager session on
    the user's delegation). In the trial the PDF of a slide takes the distances of A4, 25 px for 56:
    it was read on a screen alone. Their values enter the tokens with the third increment.
- The third increment brings the test of the media lists: the generator does not read them, and a
  medium spelt wrong passes it (tried). It holds the signed list of each token, and the data adds
  its four.
- Its `README.md` tells a product how to set a value of its own: on its context, and inside
  `@media screen and (width >= 75rem)` when it means the wide window. Tried with 25 rem for
  `--page-names`: only Product in a wide window changes. Set outside that rule, on
  `:root, [data-context]`, it also beats the narrow window and paper, since a rule with no layer
  wins: a phone takes 25 rem for 20 and paper 25 rem for 290 px.
- It says too that a page never changes the text size of `html`: the distances would follow, and
  the width of the narrow window would not.
- There is no third crit: the one of what is built looks at the menu after a scroll, after a
  resize and at 200%, and at what is pressed.
- The insight of the brief is assumed: nobody was asked whether air pulls a claim from its
  proof. Its study waits for the user.
- For the components: the form of a link under the pointer and pressed, that of a box already
  ticked under the pointer, and what a field does with a value longer than itself.
- For who designs the dialog: two signed decisions of 2026-12-24 give it two edges, and the
  user has not chosen. Here: one line of 2 px, `edge.active`, no veil, the page behind in
  `color.text.disabled` (ADR 0084). In `.ai-docs/topics/design/motion.md`: its own line of
  1 px in the colour of structure, two more at 4 and 10 px round it, and a veil that fades.
  A menu is a cut in both.
- Motion was drawn on a phone with a margin of 16 px and a dialog 21 px from the window;
  `page.margin` is 18 there, and the dialog stands on it. Its lines shrink to the room they
  find, so the rule holds and its numbers for a phone are measured again.
- On the cover of the foundations two results stand 70 px apart, as far as the title over
  them and farther than "Monad" under them, 44, against the 140 of ADR 0081; two proofs
  stand 140 px from line to line where ADR 0085 asks 169.5. The covers signed since are
  those of `.ai-docs/topics/design/composition.md`.
- Nobody has tried yet a screen reader under a menu or a dialog, a printed page, a second
  browser, a touch screen, or a real theme of forced colours.
