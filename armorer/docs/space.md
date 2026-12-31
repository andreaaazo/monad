<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Space and shape

How far apart two things stand, when a line or a frame comes between them, and what stands where. What one
distance, edge or width is for is in [`tokens/space.tokens.json`](../tokens/space.tokens.json); this page
has what joins several. A web page gets them as [Space and shape](web.md#space-and-shape) says. On
[a slide](slide.md), [a cover](cover.md) and [a sheet](sheet.md) composed whole, their own page places
each part.

Nothing checks these rules on your work.

## How far apart

In every medium, a distance is counted in blank lines of its text.

- **The gap says what belongs together,** before a word is read. Choose it by what the two things are to
  each other, from `space.within-control` to `space.part`, and never by how airy the page should look.
- **The space goes around what is tied, never inside it.** Around a group leave at least twice the widest
  gap inside it, or draw a line there. So for a group inside another too, three levels at most.
- **Two texts of one kind, one of them longer than a line, stand one line apart in Inter, `space.next`:**
  paragraphs, items of a list, proofs. On a cover it is two lines in Inter too. The paragraphs of a quote,
  in Literata, stand two lines apart, `space.group`.
- **The groups of a label beside a claim stand one line apart on a slide and a sheet, `space.next`, and
  half a line on a cover, `space.within`:** only there do two such texts stand nearer.
- **A title stands two lines over its results, `space.group`, and four lines over a quote of several
  paragraphs, `space.part`.** On a sheet each result has four lines over it.
- **Where room is missing, take something away,** and never tighten a distance.

## A line, a frame, a corner

- **Space parts two groups, before a line does.** In a page add a thin line, `edge.rest` in
  `color.border.structure`, in two cases: between two sections, where the page is there to read, to set or
  to work; and where the distance would say something false, as it can between the rows of a table.
- **A frame is for what a reader presses or types in, for what covers,** and for an object that is chosen,
  moved or deleted whole. The colour of each is in [Lines and edges](colour.md#lines-and-edges).
- **Every corner is square.** Only the mark of a choice of one, a switch and
  [the node](colour.md#the-colours-of-the-brand) are round.
- **Draw a line and an edge as a border or an outline,** never as a ground or a shadow alone: forced
  colours take both away.
- **No shadow stands outside the artwork of the brand.**

## What a control shows

In a window, that of a program too:

- **The thickness of its line says what happens,** one pixel more each time: `edge.rest`,
  `edge.attention`, `edge.pressed`, `edge.current`.
- **The pointer changes the ink of a line, not its thickness.** A control with no line gets one,
  `edge.rest`, and a filled button gets it inside, in the ink of its words, `color.text.inverse`.
- **What passes never takes the line of what lasts:** it adds its own inside. Where several meet, the
  order is focus, error, chosen or read only, pressed, pointer.
- **The ring of the focus stands outside a control,** `color.focus.ring` after `edge.gap`, and inside a
  row, a tab or an entry of a menu.
- **Nothing beside it moves.** Keep from the start the room of the thicker line and of the heavier name.
- **What is chosen has the ground `color.surface.raised`, its name in `type.strong`,** and its tick or its
  dot. Only the one that is current, or whose details are open, has the bar, `edge.current`. A number in
  its row gets no heavier.
- **A ground alone never tells a state:** a line, a mark or a word is there too.
- **Fill one button in each part that stands alone,** a page, a pane or a layer: with
  `color.action.primary`, or with `color.action.destructive.pressed` where it confirms a removal. While
  what it opened is open it has no fill, and its line is `edge.attention`.
- **An error is a line, a sign and a sentence** that says what to do.
- **What does not answer is dashed, `edge.disabled`, with no ground,** its edge in
  `color.border.control.disabled` and its words in `color.text.disabled`. Dashes say nothing else: the
  place to drop a file has a whole line.
- **What can only be read is plain text beside its name,** with no edge. Where a reader would expect to
  change it, a sentence says why they cannot.

## What is in front

In a window too:

- **One layer is in front, and its edge is `edge.attention`.** Once it opens a menu, the menu has that
  edge, and its own goes down to `edge.rest` in the same ink.
- **It covers its own rectangle alone,** on the ground of the page. Nothing under it moves or goes blank.
- **A menu hangs from the whole row it is about,** on the side with more room, and is never wider than the
  window. What removes something stands last in it, under a line.
- **A dialog is a question that stops the work.** It stands near the top of the window, 36 rem wide at
  most, and never nearer to its sides than the text of the page. A long text scrolls in it, and the
  answers stay in sight. Behind it the page recedes into its own ground, `color.surface.veil` over
  `color.surface.page`; a menu, a pane or a popover has no veil. A task that needs its list opens beside
  that list, as below.
- **The keyboard goes in and comes back:** Enter opens a layer and takes the focus inside, and Escape
  closes it and brings the focus back to what opened it, at the same place of the page.

## What stands where

In a window, and in a page that prints as its text flows. A page has one of three forms, by its task:

| The page is there | What stands where |
| --- | --- |
| to prove a result | The claims, and the names beside them, end on one line, in `page.claims` at most. All that is read starts after the seam, the half line between a claim and its proof, `space.within`: the title too. A table that does not fit there [starts at the margin](web.md#a-claim-beside-its-proof). |
| to read, or to set something | The title starts at the margin. The names take `page.names`, and end `space.within` before their text. |
| to work, in a window | A list and what it opens stand side by side. The title starts at the margin. |

- **What counts is the room there is:** for a page [the widths of its window](web.md#space-and-shape), and
  for a part of it its own. Where two columns do not fit, a claim or a name stands over its text, and what
  a list opens takes the place of the list, with a way back to the same row.
- **The top bar of a site starts at the margin,** in all three.
- **In [Brand and in Evidence](../README.md#design-characteristics) all starts or ends on four lines at
  most,** from one side of the page to the other, the top bar apart.
- **The title of a page to work is what was measured on it,** as "24 files", and with a filter "2 of 24".
  Its proof stands half a line from it, only while it is true of the whole list: if not, a sentence says
  what differs. With no room there, the proof goes in what the list opens, and never over the list. A page
  with nothing measured keeps its name.

## Rows and tables

- **There is one density, for every product.** In a window a row that is pressed, or that holds a control,
  is at least 44 px high, `target.least`. One that is only read is 36 px: a line of `type.data`, with
  `space.read-row` above and under it.
- **A table of figures is there to compare, or to act.** In a narrow window one to compare keeps its
  columns, with the name of each row over it when they need the room. It may be cut between two columns,
  never inside a figure: a line stands there, and a sentence says how many follow. One to act has the name
  and its action on one line, the values under them, and is never cut. Only where the columns do not fit
  even so does a value stand beside the name of its column. A table of words folds as
  [Text](web.md#text) says.
