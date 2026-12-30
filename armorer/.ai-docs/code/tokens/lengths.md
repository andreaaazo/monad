<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The tests of the lengths

A part of `.ai-docs/code/tokens.md`: how the measures of a canvas, the space and the shape, and the
measures of a result are held beside the signed table, which changes with its values. What a *view*
is, and the table: `.ai-docs/code/tokens/tests.md`. What is left to a review:
`.ai-docs/code/tokens/unheld.md`.

## The measures

- The sums of each canvas are literals: the axis, the label, the core that the ring leaves to the
  node, the thick part of the line. They catch a measure changed together with its row. So do the
  shape of a slide, 16 by 9, and of A4 at 96 px to the inch. **The height of a cover follows from
  nothing:** changed with its row, it passes, and a review reads it.
- The file of each canvas holds the seven itself: a window has a node, and a canvas that forgot its
  own would take that one; where the values are equal, as the ring of a sheet, nothing else tells.
- A medium names one file at most, by its own name; a measure has the same words on each canvas.
- The group `mark` says what it holds in one list, and each `mark.*` of any medium stands there once.
  `README.md` names one by one the marks that a canvas has, since `mark.*` would take the box of a choice
  too: the test reads them, up to "Compute the rest", against the signed measures of the three.
- A narrow window, a slide and a cover have the colours of a wide window (ADRs 0054 and 0122). The
  generator leaves the last two out whole, so a colour that only they change would be dropped
  unseen; one that only a narrow window changes stops the style sheet too.

## The space and the shape

`space_test.go`. The table holds each value in each view, with its list of media. Beside it:

- on each medium `space.within-control`, `.within`, `.group` and `.part` are ¼, ½, 2 and 4 times
  `space.next`, in its unit, and `space.read-row` is a seventh of it, to 0.0005 since A4 has 3.571 px:
  a line changed with its row leaves the others behind;
- in a window a row that is only read, a line of `type.data` and twice `space.read-row`, is 36 px
  high, and `target.least` is 44 (ADR 0144);
- `space.within-control` sends, by its words, to the distance that says it is for an edge and its text;
- `edge.rest`, `.attention`, `.pressed` and `.current` grow in this order, by whole pixels (ADR 0142);
- at 75 rem and on A4 the margins, the claims, the half line of the seam and the whole measure stand in
  the width there is, and at `window.seam` the same with the names, the least of the claims (ADRs 0087
  and 0160). `page.widest` holds the first sum, and `window.seam` is under `window.wide`;
- **the margin of a window grows** (ADR 0160): the formula of the sheet is a literal of the browser test, and
  `TestAWebPageAndAProgramAreToldHowTheMarginGrows` holds the four numbers that `docs/web.md` and
  `docs/program.md` say of it;
- the column of the names is never wider than the one of the claims, and no context changes a length:
  `docs/web.md` says the second, and the same test reads it there;
- a length has the same words in each view, `mark.node` and those of the data too, but for
  `space.next` and `data.run-small.thickness` on a cover;
- the room that a claim and its proof want, 53 rem, and the 66 where the column of the claims is as wide
  as it gets, are worked out from the names, the claims, the half line and the measure, and every other
  number in rem that `docs/web.md` says of a claim is a width or one of its page. The 56 of
  `docs/program.md` is `window.seam`, and its 58 px are the one size that
  the three claims have in a narrow view;
- `TestTheWordsSayWhereAWideWindowStarts` holds the 75 rem of each text to `window.wide`, and the
  1200 px too; of the query that `docs/web.md` gives for a value of one's own, all of it;
- `README.md` names each group of the space, and no token that is not there;
- `docs/web.md` names each property of the sheet, in its table, and no other. It gives the five
  distances from a quarter of a line to four, each name with its words, the two widths of a window,
  how many they are and the side each is for, and the margin of a sheet. In what is not released
  yet, each file that `CHANGELOG.md` names is there, and each property is in the sheet, in the slide or in the
  cover to copy, or is the old name of one, which none of them holds;
- **`README.md` and the changelog name the media of a page, the member that lists them, and beside them
  each token that has the list,** `page.*`, `mark.choice` and four groups of the data, and no other: a
  measure of a canvas in that sentence is refused (`TestTheTokensOfAPageAloneAreNamed`, which ADR 0132
  knows by the name it had for the data alone). They name the marks that a canvas shares with a window,
  where `mark.choice` has no place.

## The measures of a result

`data_test.go`, each with its unit: a run is a third of `type.body` on each medium, 18 px on a cover
of 56; its cut and the step a third of it; a small run two thirds, under half on a cover, its cut a
sixth of a run, a whole pixel on a sheet; heights and the gap of two groups are lines (ADR 0106).
