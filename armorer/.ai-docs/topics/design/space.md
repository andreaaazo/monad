<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Space and shape

A part of `.ai-docs/topics/design.md`: the language of space and shape, by its signed brief,
`.ai-docs/reports/briefs/2026-12-23-space-and-shape.md` (ADRs 0080 and 0081), its route (ADR 0082) and its
foundations, third round, which makes the fixes of the second crit:
`.ai-docs/reports/systems/2026-12-24-space-and-shape-foundations-3.md` (ADRs 0083 to 0092), all signed by
the user. They start from the foundations of the type, `.ai-docs/topics/design/type.md` (the user decided).

**The rules changed on 2026-12-26** (ADRs 0142 to 0151; the manager session decided, on the user's explicit
delegation). The design in force is the third,
`.ai-docs/reports/systems/2026-12-26-space-and-shape-rules-3.md`: it makes the 22 fixes of the second crit,
`.ai-docs/reports/crits/2026-12-26-design-systems-space-and-shape-rules-2.md`, "ready with fixes". **Of its
plan these are built:** piece 1, the lines and the small distances; of piece 2 the words of the colours of
a line, with `color.border.layer.front`; pieces 3 and 6, the grid of a page and its margin, as
`.ai-docs/reports/designs/2026-12-30-page-grid-and-margin.md` designs them (ADR 0160); and piece 4, the
strength of a colour. Not built: the edge of what does not answer and the veil, both in "Open points", and
every component.

**How to use it is in `docs/space.md`** since 2026-12-30, for who has only the package: how far apart, when
a line or a frame comes, what a control shows, what is in front, the three compositions, the rows. Here are
the reasons, what a component will need, what is not built and what waits for the user.

## The language

- Proposition: in Monad's work you see what belongs together before you read it. Idea: the gap draws the
  form (ADR 0080).
- One set of spaces and one rule of shape serve every product. When two contexts want different things from
  one space, Evidence wins (the user decided, ADR 0080).
- One density; the height of a row follows what the row does (ADR 0144).

## Principles

- Near over airy: the space goes around what is tied, never inside it.
- The gap over the line, the line over the frame. A line is drawn where distance would say something false,
  as between the rows of a table; a frame is for what can be pressed or typed in, and for what covers. What
  the colour language signed stays: hairlines of structure, a chart's grid, a cover's frame, a section with
  its own ground, a highlight, the mark of a choice.
- Few lines of alignment over a place for each thing: at most four in Brand and Evidence.
- Fewer things over tighter things.
- A reason over a habit, in every shape: each corner, edge and layer is drawn from the artwork or from the
  content (the user decided). No shadow outside the artwork (the user decided): what covers is told by its
  line (ADR 0143).

## The route

Route A, "A gap is a line left blank" (the user decided on 2026-12-24, ADR 0082). A distance is counted in
blank lines of its medium, and measures what is between things, never their height. A page that proves
hangs on one seam, a gap of half a line and not a stroke: names and claims end on it, all that is read
starts on it; in a narrow window they stand over their text. The route gave the seam to every page and let
what covers blank whole groups; ADRs 0145 and 0143 replace those two parts. Its pages are in `source/A/` of
`.ai-docs/reports/directions/2026-12-24-space-and-shape.md`; the values below win over the ones drawn
there.

The space and the shape that the route of the type shows were a sketch, which this route replaces (the
user decided on 2026-12-23).

## The rules

Details, renders and measures: the third design, named at the top.

### One line of ink

The thickness of one line says what happens (ADR 0142): 1 px at rest; 2 px where to look now, in front, in
focus, open or in error; 3 px pressed; 4 px on the one that is current, on one side alone. What is chosen
has the raised ground and a name in `type.strong`, never a heavier number; of several rows chosen each has
its tick, and only the one whose details are open has the bar. The pointer changes the colour and not the
thickness; a control with no line, and each in forced colours, gets one, inside a filled button. Focus,
error, chosen or read-only, pressed, pointer: a state that passes never takes the line of one that lasts,
and none moves a neighbour. The first button is filled, one for each part that stands alone, a page, a pane
or a layer: it gives up its fill while what it opened is open. What removes something is filled while
pressed, in a menu too, and in its confirmation. An error is a line, a sign and a sentence. The mark of a
choice is 24 px, a square one with a line of 1 and a round one with a line of 2. Every corner is square;
round are that mark, a switch and the node, which closes a claim with its proof and marks no choice; in
forced colours it is filled with `Highlight`.

A line that parts is Flux Blue, `color.border.structure`: rows, the head of a table, the bar, sections. An
edge in grey or ink, `color.border.control`, is of what can be pressed (ADR 0148); the ink round the layer
in front, and under its title, is a role of its own, `color.border.layer.front`. Colour never says it
alone: what can be pressed is closed on its four sides, or has a mark, an underline or a sign. So the scale
of a progress bar, which nobody presses, is one open line of the same blue, as the axis of a chart, under
the part that is done in ink (the manager session, on the user's delegation, 2026-12-30); closed, it would
look like a field. What opens a list has one arrow after its word (ADR 0147).

### What covers

One layer is in front, with 2 px of ink; the window or the dialog under its menu goes down to 1 px of ink,
and what is behind keeps its grey (ADR 0143). In forced colours that window also keeps 2 px under its
title. A dialog has that line as the inner one of the three outlines of the motion, with the ground of the
page between them. A layer covers its own rectangle, and nothing goes blank.

A menu hangs 7 px from the whole row it is about, edge on edge, on the side with more room; its head says
whose it is, and what removes stands last, under a line. It is never wider than the window, and a long one
is cut through the letters of a line, or its head says how many entries there are. A dialog, near the top,
is a question that stops the work, on a veil of the colour of the page, which waits for the user ("Open
points"): its text scrolls and its answers stay in sight; text that is cut is the first stop of Tab. It is
36 rem wide at the most, and stands on `page.margin`. Nothing that is cut looks whole, in any layer. **Each
layer is reached and left by the keyboard:** Enter goes in, Escape comes back to what opened it, at the
same place; Tab closes a menu and goes on. Once a removal is confirmed the focus goes to the row after, or
to the title when none is left. What was typed in a form stays there until "Cancel".

### One density

A row that is pressed, or holds a control, is 44 px high; one that is only read is 36, a line of 28 and
`space.read-row` on each side, in rem so that it grows with the text (ADR 0144). The size of the text and
the 14 px beside a word do not change. A second density waits for a product with a real case.

### Three compositions

By the task, and by the room the part gets (ADR 0145). **To prove:** claims and names end on the seam, and
the title starts after it, from a part 53 rem wide, which a window of 56 rem, `window.seam`, gives: the column
of the claims takes what the half line and the measure leave, from 20 rem to 33 (ADR 0160). **To read and
to set:** the title starts at the margin, and names end half a line from their text, in 20 rem, when both
fit. **To work:** a list and what it opens stand side by side from 63.5 rem; under it the pane takes the
place of the list, with the way back and the focus on its title. The title of the page is what was measured
on it, "24 files", with its proof half a line from it, only when that is true of all of it: with a filter,
empty, loading or with a file that does not match it says so. A row never moves under the finger: when an
error takes room over the list, the page scrolls by as much, by itself and not by the browser (ADR 0149).
Names end half a line from their values everywhere. Past 90 rem the rest is left at the two sides. A group
is parted by space and a thin line; a frame is for an object chosen, moved or deleted whole. When the text
grows, the margins give way before the words. A label stands a quarter of a line from its field (ADR 0150).
The margin is 18 px up to 56 rem of window, and grows evenly from there to 56 at 75, so that the proof
keeps its whole measure; the page is tighter for it from 390 to 895 px, which waits for people (ADR 0160).
A name changes place once at most, at 56 rem on a page.

Each width at which a part changes form is the sum of what must fit in it, in the table "The widths" of the
third design, `.ai-docs/reports/systems/2026-12-26-space-and-shape-rules-3.md`. None is a token but the one
of a page, `window.seam` (ADR 0160).

### What does not answer, and what is only read

Dashed and dim, with no ground, and in forced colours all in the grey of the system; its mark of a choice
stays. That it is dim waits for the user: "Open points". Dashes say nothing else. What is only read is
plain text beside its name, with the reason when one would expect to change it (ADR 0146).

### Tables

Each says if it is to compare or to act (ADR 0147). To compare: the columns stay, the name goes over its
row in a narrow window, the cut falls between two columns, never in a figure, and is said. To act: name and
action on one line, the values under it, the head once, "Sort by" and "Choose all" over it; the head never
covers what takes the focus. A value beside its name comes only when the columns do not fit. On a page that
proves a table starts after the seam; one that does not fit beside the claims starts at the margin and takes
the whole width (ADRs 0145 and 0160).

## The tokens

As built today. The plan of the third design still adds `color.border.control.disabled` and
`color.surface.veil`, and changes the words of others: its table "The words" holds each one.

21 tokens (the user decided 16 of them, ADRs 0083 to 0092; the others are of ADRs 0142, 0144, 0150 and
0160): 20 in `tokens/space.tokens.json`, and in the file of each medium that changes one, and `mark.choice`
in `tokens/mark.tokens.json`.

- **Distances:** `space.within`, `.next`, `.group` and `.part` are ½, 1, 2 and 4 lines of the text of the
  medium: 14, 28, 56 and 112 px in a window, from a line of 28; 25 on A4, 56 on a slide, 70 on a cover. A
  distance runs from line to line, and no text that is read is trimmed to its letters; claims and names are
  (ADR 0090). `space.within-control`, a quarter of a line, 7 px in a window, parts what is of one control
  (ADRs 0150 and 0161).
- **A row that is only read** has `space.read-row` above and under its words, 4 px in a window and a
  seventh of a line elsewhere (ADR 0144).
- **Which one:** a claim stands `space.within` from its proof, the node at the end of the proof; two
  results, and two items of a list, `space.next`; a title over its results, and two paragraphs of a quote in
  Literata, `space.group`, which asks `space.part` between a title and that quote (ADRs 0081 and 0166). The
  table of 26 rows is `source/src/steps.json` of that report.
- **The page:** `page.*` places the text in a window or on A4, and says so in its `$extensions`. Names take
  `page.names`, 20 rem, and what is read `page.measure`, 32, in every context and in every window. The
  claims, and the names on a page that has claims, take what the half line and the measure leave, from the
  first to `page.claims`, 33: the formula is
  in the page to copy of `docs/web.md`, on `body` and on each section with a context, or a value of a
  product on its section would do nothing. It is for no slide and no cover:
  `.ai-docs/topics/design/composition.md` places those (ADR 0088), and there a cover takes `space.within`
  between two groups, as a stated exception (ADR 0077). The top bar of a site stands at the margin, not on
  the seam (ADR 0086). A table that does not fit beside the claims starts at the margin with its heading,
  by the box `.wide-table` of `docs/web.md`, which finds by itself where it fits: a rule by hand moved the
  table alone, and in the windows where it fits too (the manager session, on the user's delegation,
  2026-12-30).
- **The window:** `window.*` holds the widths where a page changes form, in rem, so that they follow the
  reader's text (ADRs 0083, 0087): one column under `window.seam`, 56, and the seam from there, with the
  larger claims (ADR 0159); the margin grows from there to `window.wide`, 75, with no step; the page
  centred over 90. A table folds where its own words no longer fit, so that width is of each table and no
  token: 23 rem for the one of the page to copy, whose test finds the least that holds it.
- **Edges** are square: `edge.rest` 1 px, `edge.attention` 2, `edge.pressed` 3 and `edge.current` 4, by
  "One line of ink"; `edge.gap` 2 px, between an edge and the ring of the focus; `edge.disabled` dashed.
  Round is only the mark of a choice of one, a switch and the node. A state is never told by a ground
  alone. The box of a choice is `mark.choice`, 24 px.
- No token for a radius or a shadow, and none yet for a density.
- In a window the line shows almost nothing against a step of 4 px: it is kept for one rule in five media.

## Accessibility

- **Between paragraphs,** from the top of the last line of one to the top of the first line of the next, at
  least 250% of the font's own single line, as W3C measures it (the user decided, ADR 0079). As a gap: 2.5
  × single line − line height, with the single line at 1.21 of the size in Inter, 1.2 in Barlow, 1.485 in
  Literata, 1.32 in JetBrains Mono. For 18 on 28 it is 26.5 px in Inter and 38.8 in Literata: one whole
  line is enough for the first only. It holds for every text of more than one line, an item of a list and a
  proof included (the user decided, ADR 0085). Two items of one line stand one line apart too (the user
  decided, ADR 0168).
- **Targets:** what answers a click or a touch is at least 44 by 44 CSS px, drawn or not; a link inside a
  sentence or a block of text is exempt (the user decided, ADR 0079). 44 is no multiple of a line of 28.
- **Groups:** from a group to the nearest thing outside it, in any direction, at least twice the widest gap
  inside it, or a drawn line between them (the user decided, ADR 0081). It holds between a level and the
  one that holds it, three levels at most in a view; a gap runs between the lines of a text or the drawn
  edges of a figure or a control. It is the value for the "sufficient surrounding space" that WCAG 3 leaves
  open.
- An edge that parts, answers or covers is a border or an outline, never a ground or a shadow alone, so
  that it stays in forced colours.

## Level references

In the folder of "Level references" of `.ai-docs/topics/design.md`, seen on 2026-12-23. Still Curve
(`type-owner-composition`) and Performance evidence (`type-owner-evidence`) set the level (the user
decided); no form is copied.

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

- **To build,** one increment at a time (the user decided the order). The next are the components; what is
  left of piece 2, and piece 5, the veil, wait for the first two questions to the user below. A slide and a
  cover wait for the increment that draws them (decided by the manager session on the user's delegation);
  their values are in the tokens. The trial of the third round gives way where what is built differs (ADR
  0121).
- **For the user: may the edge of what does not answer be under Lc 45?** ADR 0146 draws it dim, at 32.6 in
  light and 31.3 in dark; ADR 0006, decided by the user, asks 45 of every shape and has no exception. The
  two contradict each other, and neither changes before the answer: until then that edge is the one of a
  live control, dashed. The advice is an exception for that edge alone, from 30 to 40, with `neutral.60` in
  dark and Brand: 30 is the least that ARC Gold gives a disabled text, and one approved step changes. The
  other road is from 25 to 40, as drawn, where 25 is a judgement:
  `.ai-docs/reports/reviews/2026-12-30-design-line-colours.md`, finding 5. With none, the dimmest edge has
  45.6 in light, 47.6 in dark and 48.2 in Brand, for 58.9, 49.1 and 49.8 of a live one:
  `.ai-docs/reports/designs/2026-12-30-line-colours.md`.
- **For the user: may the words of the page fade behind a dialog, while it is open? Yes or no.** ADR 0143,
  decided on the user's delegation, veils the page there until its strongest word has Lc 30 at the most;
  ADR 0006, decided by the user, asks of every text what the level Gold of ARC asks, never under 30, and
  has no exception. The two contradict each other on those words, and neither changes before the answer:
  until then no veil is in the tokens.
  - **Yes** brings the veil: the page steps back, and the question stands out alone. In the trial of
    2026-12-30 the words of the page went from 96.8 to 24.6 in light and from 96.0 to 24.4 in dark: one
    still sees which page it is, and its words are pale. It is an exception for what is behind a dialog
    that stops the work, and for nothing else.
  - **No** brings no veil at all, and the line of ADR 0143 on it goes: the dialog is told by its edge of 2
    px of ink. A lighter veil is no third road: under the faint black of the browser, which `docs/web.md`
    would take away, 7 of the 42 pairs of a text already miss Gold in light, and 16 in dark.
  - The advice is yes: nothing there can be used before the dialog closes. The draft of WCAG 3 that ADR
    0006 pins counts what is behind such a dialog out of the view: "Content that constitutes a new view
    includes modal dialogs, because the other content in the viewport is no longer actively available"
    (Editor's Draft of 9 December 2026, "view"). ARC has no such line.
- **For the user: may a line have its Lc 45 on one side alone?** ADR 0006, decided by the user, asks it
  against each adjacent colour. Three lines miss it on one side, and `docs/colour.md` says so: the edge of
  a layer in front where it crosses ink, 0 outside and 96 inside; the line of a progress bar under the part
  that is done, 38.3 in light and 42.9 in dark and Brand; and, since the charts, the line of zero under a
  single series, 24.2 in light and 0 in dark. The advice is yes: a line is seen when one side tells it. A
  no costs a thread of the colour of the page round each layer, and one between a line and what stands on
  it.
- **A product's own value** goes on its context, inside `@media screen and (width >= 75rem)`: outside it, a
  rule with no layer also beats the narrow window and paper. **`page.claims` alone takes no query** (the
  manager session, on the user's delegation, 2026-12-30): inside one, the 25 rem of the example make the
  column jump from 528 to 400 px at 1200, against ADR 0160. Outside, it is 400 px from 984 up, a phone does
  not change, and on paper it has 290.5 px for 290, since the column takes only what the proof leaves
  (measured at each pixel from 320 to 1920). The browser test draws it on both sides of each width. The
  others step at 1200 px, and `docs/web.md` says so: a margin of 2 rem goes there from 55.9 px to 32, and a
  measure of 40 rem takes the column from 528 px to 434 (measured, 2026-12-30).
- **For the user, before 1.0.0:** the words of `docs/web.md` on paper, which nobody signed: the margin goes
  on the sheet, `@page { margin: 48px; }`, and the page has none. The signed drawing does so, and the text
  is 395 px wide; with the margin of the browser and `--page-margin` together, 343 (tried).
- The rules that `docs/web.md` gives a button and a field take the names of `edge.*`, but draw neither what
  is held down nor what is current, and say so: the approved drawing uses `::after`, which a submit input
  has not. The first component brings the states of ADR 0142.
- **With people, nothing was tried.** Six tests are written in
  `.ai-docs/reports/research/2026-12-25-plan-signs-and-densities.md`; the drawings of all six are ready,
  and the first, the fourth and the fifth take an afternoon. Each ADR says which one would overturn it. The
  second no longer asks for a density: it compares the row of 57 px of today with that of 36.
- **To try with people on the final form:** a long table with blue lines, and the thickness of a line that
  stays in px while the text doubles; and the margin of 18 px on a tablet held upright. If it is tight, the
  way back is drawn: a margin that grows from 20 rem to 43 px, and falls to 18 at 56 rem
  (`.ai-docs/reports/reviews/2026-12-30-design-page-grid-and-margin.md`, finding 4).
- **Not decided:** the first view of a page of Brand, how many panes a tool may show, what parts two
  charts, an error on a row that is chosen, and the form of a switch. The first is a matter of
  `.ai-docs/topics/design/composition.md`.
- The insight of the brief is assumed: nobody was asked whether air pulls a claim from its proof. Its study
  waits for the user.
- For the components: what a field does with a value longer than itself, and a table with fields in a
  narrow window, which the design only refuses; a table whose names stand under the claims, end on the
  seam, and leave the figures to start on it, drawn in that same review, finding 1; and what the edge of a
  window behind does under the pointer, since the ink a control takes there (ADR 0142) is that of the layer
  in front (ADR 0143).
- Motion was drawn on a phone with a margin of 16 px and a dialog 21 px from the window; `page.margin` is
  18 there (ADR 0160), and the dialog stands on it. Its lines shrink to the room they find, so the rule
  holds and its numbers for a phone are measured again.
- On the cover of the foundations two results stand 70 px apart, as far as the title over them and farther
  than "Monad" under them, 44, against the 140 of ADR 0081; two proofs stand 140 px from line to line where
  ADR 0085 asks 169.5. The covers signed since are those of `.ai-docs/topics/design/composition.md`.
- Nobody has tried yet a screen reader, a printed page, a touch screen, or a real theme of forced colours.
  In a second and a third browser only the rows that stay under the finger were tried.
