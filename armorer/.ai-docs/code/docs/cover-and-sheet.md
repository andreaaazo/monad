<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# docs/cover.md and docs/sheet.md

A part of `.ai-docs/code/docs.md`, with the two to copy, `docs/cover.html` and `docs/sheet.html`, and their
pictures. How a picture is compared and drawn again, and how the slide was filled with each result:
`.ai-docs/code/docs/slide.md`. Which rules of the inventory have their home here:
`.ai-docs/code/docs/results.md`.

## The tests

**`docs/canvas_test.go` holds the canvases that differ from the slide,** a cover and a sheet, in the
pinned browser where it must be seen. Each test runs on every canvas of `canvases()`, with the numbers
of its own page, so a canvas more is a row there:

- the values of the page, worked out again from the tokens of its medium, and each length that the copy
  sets by the name of a token. What it sets of no token stands in the row, by name;
- the styles of its texts, the weight of a value read from the page; the roles of its parts, as
  `docs/results.md` gives them; its one theme and context, that its page says too, and its one node;
- the words, by `Check` of the reader; the runs, the levels, the lanes and the words for who does not
  see it, from the entry of the network that the slide shows: a sheet has its upload and its search of a
  name, which is "Not clear";
- the scale, the largest that leaves both whites of the page, to the claim from the highest word and from
  the highest run;
- the place of the tie, of the node, of the step and of the label, by the sums of the page, with the two
  levels in either order; that a claim keeps to its column, and the label to the margins;
- that each word is at most 2.9 capitals from its level, nearer to it than to the other, over nothing, and
  cannot break;
- each part that "Copy it" names is in the copy, as a class, an element or a property;
- what paper does with each ground: a cover keeps all, and a sheet its node alone, so with backgrounds off
  the paper stays white (ADR 0040 keeps the grounds of Brand alone). Every other part that a sheet draws is
  a border: one more ground is red. Compared once with a real PDF, on 2026-12-30. The style sheet gives
  Brand the same `print-color-adjust` that the cover sets, so no test sees the line of the cover go;
- the picture, pixel by pixel, as for the slide.

`docs/cover_test.go` holds what a cover alone has: its rows, as many as the reader writes at most; its
address, the start of the one of the study; its title, by the reader; the two claims that the page gives,
of 151 and of 90 against 298 Mbit/s, and one too wide for its column; the four places of a value, set by
the words of the page, and the capital that it leaves over the words at zero; the number of runs one row
over those words, from either end of their line, in a form that `Check` takes; "Not clear", made as the
page says, in one row and with its tie under it.

`docs/sheet_test.go` holds what a sheet alone has: its study, by the title of its page, with its day and
its address, said once over who signs, since both results are of one study; the same words, of another
study, at the end of the first label; no paragraph that ends with a word alone, tried with a longer one of
the reader (that the label of a slide, a cover and a sheet breaks as `type.proof` is in `canvas_test.go`); the height that one result takes from the other, with the last still on
the bottom margin; a second result that holds, given the parts that the page names; the four lines over
each result; one title, in the tab and on the page; a row that ends with its drawing.

**What no test holds, and a review reads.** Of both, and of the slide: which measure a row of "Its measures"
names in its first cell. The test works out the sum and the value of the row alone, so two first cells that
change places pass. Of the cover: which of its two kinds a page takes, what leaves
the label first, that a condition never does, the initials on a wallpaper, which side of its level a value
takes, first the right and then the left for the number of runs, a white over a run larger than the page
asks, that its runs are small from nine lanes on, and the words that an image needs beside it. Of the
sheet: on which result the node is, when the words at zero are shorter, that the study is under the last
result, that the one of the first is a `p` with a commit of its own, and what paper keeps with backgrounds
and without, with its PDF of one page of A4, tried by hand on 2026-12-30.

## Open points

- **The cover was filled too:** 91 of the 126 are whole. 34 have a row wider than its 614 px in each
  form that the reader writes, from six phrases, for `/copy-scrive`; the clock one hour ahead has no
  place for its zero. 23 of the 91 have no room for the number of runs in their label: it stands over
  the words at zero, on 18 at the right and on 5 at the left. On 6 a value came less than a capital over
  those words: 4 take the other side of the level, and 2 cannot, "38%" with 36 px and "37%" with 29.
- **The sheet was filled with each of the 126,** once as its first result and once as its last: 124 are
  whole. The same two of the slide have no place. In 99 the last result takes height from the first. In
  seven the two results are of two studies, and each says its own. "Disks of a server benchmark" takes two
  lines with its day, which never breaks.
- **What the crit of the cover and of the sheet leaves to the user**
  (`.ai-docs/reports/crits/2026-12-30-docs-cover-and-sheet.md`, finding 5). The slide and the sheet say the
  simulated line of the upload since 2026-12-31. Two gaps stay:
  - **a cover and a title do not say it:** their short form is still "far server", since the yes of the user
    names the long one alone (the manager session, on the user's delegation, 2026-12-31). "100 ms line"
    has room on a cover, 565 px of 614; "simulated line" has not, 623;
  - **the search of a name crosses a simulated line too,** of 20 ms, most of the 22 ms compared, and no
    word says it.

  Its proposal D is no longer needed: `.ai-docs/topics/design/composition.md`, "Open points".
