<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# docs/slide.md

A part of `.ai-docs/code/docs.md`, with the slide to copy, `docs/slide.html`, and its picture. The cover
and the sheet: `.ai-docs/code/docs/cover-and-sheet.md`. Which rules of the inventory have their home here:
`.ai-docs/code/docs/results.md`.

## The tests

**`docs/slide_test.go` holds the slide,** in the pinned browser where it must be seen:

- `docs/slide.md` gives 19 values, each worked out again from the tokens of a slide that its row names,
  with its sums and its multiples. A row whose last cell is no such value fails.
- Each length that `docs/slide.html` sets by the name of a token is the one of that token, on a slide,
  and so is the size of its sheet when it prints. Three are its own, by name: the height of one Mbit/s,
  the white before the first letter of the claim, and the white between a level and its word. That white
  has one name in the three pages to copy, `--white-before`, and not the one of its letter, which changes
  with the claim. `docs/slide.md` names, as the white before the claim, the one that its `h1` takes.
- Its scale is the largest, to a hundredth, that leaves under the claim the 99 px that `docs/slide.md`
  asks. They are the signed rule: a blank line as the eye sees it, 86 px from the foot of one line to
  the top of the next, and the 13 px that a word keeps above it as below (`fit` and `gap.seen` in the
  sources of `.ai-docs/reports/systems/2026-12-24-composition-of-media-3.md`).
- What `docs/slide.md` tells who copies the slide to set, or to take away, is in the slide, by name, and
  so is the name with its lowest and its highest that it gives as an example.
- The highest run leaves the same 99 px less the white over a word, 86, and both hold at once.
- **The place of what is drawn, measured in the browser:**
  - a name stands at the first place that the rule of `docs/slide.md` leaves free: its level, then each
    run under it, from the nearest. It starts with its runs, ends before the drawing does, and is 2.9
    capitals from its level at most, nearer than to a line of the other that passes there: the signed
    rule ("Where a word may stand", `.ai-docs/reports/systems/2026-12-24-composition-of-media-3.md`).
    The 76 px of `docs/slide.md` are those 2.9 capitals. The two names of the slide are two cases, one
    at its level and one under a run;
  - a name put in the row of its value, as `docs/slide.md` says for the third case, keeps its weight and
    its line, clears a higher run, and the words at zero then stand at the start. The test moves them
    there: the slide itself has no such name;
  - the same row under its level, the fourth place, clears the level and the run over it, and is nearer
    to its own than to one under it. The test puts the two spans as the page says, by its words "before"
    and "lowest", so turning them round is red. The words of a row never break: one with no room passes
    the drawing, where a person sees it, and then ends with it, by the two properties that the page
    gives;
  - "Not clear" keeps its tie alone, from the middle of the node that is gone to the lower level, once
    the test has taken away what the page names;
  - the step goes from one level to the other with its two values in either order, and the line from
    the node ends at the higher;
  - the claim is one line of its column, and each of the two ways in which `docs/slide.md` parts a claim
    with no room is a form of the reader, of 90 against 298 Mbit/s;
  - the source stands apart from what is above it, one blank line over "Monad", whose last line is on
    the bottom margin. Its address is one line of its own and the start of the link. The link opens a
    page of `../monados/` that is there, at a commit and on no branch, since each run writes the page
    again: `0603ee21` is the last that wrote the one of the network.
- Its words are set in the family, weight, size, line and spacing of the styles of a slide, as the
  browser computes them; a value is `type.data` at 600.
- **The result that `docs/results.md` shows is the one measured:** the entry of the network in
  `results/testdata/monados/`, with the words, the rule and the conditions that `results/monados.json`
  gives it. The slide says its date. A newer entry there asks for a new page and a new picture.
- **Its words are those of the reader:** the title, the claim, the first three parts of the label
  and the words at zero are given to `Check` of `internal/result`, with the result that
  `docs/results.md` shows. So a change of the contract that would leave the slide behind is red. The
  lanes, the values and the names of the drawing, and its words for who does not see it, are worked
  out from the same result, the lowest and the highest beside each name too.
- The roles that `docs/results.md` gives to the parts are those of the rules of `docs/slide.html`,
  and the differences it says are those that the reader says.
- **`TestTheSlideIsDrawnAsItsPicture` draws the slide again and compares each pixel** with
  `docs/slide.png`, with no tolerance. This can hold because nothing of the machine reaches the
  drawing: the browser is the pinned one, the letters are ours, and two switches take away the
  hinting and the colours of the screen that the machine asks for. Tried on 2026-12-30: the same
  bytes with four configurations of the fonts of a machine, with one font installed, and in virtual
  machines on processors from SSE4.2 to AVX-512:
  `.ai-docs/reports/reviews/2026-12-30-implementation-usage-rules-results-page/source/processors.txt`.
  Without the two switches the configuration of the fonts did change the pixels. The one that asks
  for letters with no smoothing at all still does.
- **When it is red,** the page, a token, a font or the browser changed, or that machine draws
  otherwise: the same test on another machine says which. Its message gives the command, which
  leaves the new picture in a folder: look at it, and put it in the place of the old one. The pinned
  Go and browser come first in `PATH`. With no `-outputdir` the image lands in `docs/_artifacts/`,
  in the tree. An update of the browser that changes how letters are drawn holds back its pull
  request until then.
- It is not one of the files of `task generate`: who has the package runs that, and nothing it runs may
  open a browser (ADR 0155).

**What no test holds, and a review reads:** that at the commit of its link the page has its numbers, which
`git show` says, 298 and 151 whole and those of the sheet rounded, 22 and 23 for 22.27 and 22.55, and the
job of the tests cannot, with no history there; the name of its source and who signs are typed, and seen
in the picture alone, as the ink of the address is; the words of `docs/slide.md` on where each part
stands, on the row over its level, on what leaves first, on why the link is of a commit, on the PDF and on
a small window, and the word of `docs/results.md` that parts a page from a slide; the four places of a
value and its name, on any result but that of the slide; that the address answers on the web; and that its
PDF has no margin, keeps its ground and opens the address, tried by hand on 2026-12-30.

## Open points

- **On the runner of CI the picture is not tried yet:** it draws it for the first time when this
  reaches it, and keeps no image of a red run. If it differs there and nowhere else, that test goes
  and the picture stays (the manager session, on the user's delegation). The others hold the
  lengths, the styles, the words, the values, the lanes, the roles and the scale. What nothing would
  hold then: the place of each part, and that the picture is of the page as it is.
- **What the crit of the slide leaves to the user** (`.ai-docs/reports/crits/2026-12-30-docs-slide.md`):
  the words of the upload, which say a file that the study does not send (1), and "Each line is a run",
  beside lines that are no runs (5). The short condition proposed there does not fit a cover: the crit
  of the cover has the new one (`.ai-docs/code/docs/cover-and-sheet.md`).
- **The slide was filled by its own rules with the 71 differences of `results/testdata/monados/` that
  hold,** by a script on 2026-12-30: `.ai-docs/reports/reviews/2026-12-30-implementation-docs-slide-fixes.md`.
  No test does it. What does not fit whole:
  - two have no free place for the words at zero, as in the signed composition: 122 against 6,023
    random writes, and the clock one hour ahead. By the page they have no drawing;
  - seven have a label too long for the canvas, by 10 px or by 66, with the study already gone from
    the source, and were so before. By the page the drawing leaves and then the key, three lines: much
    for 10 px. Their conditions take three or four lines.
- **The slide was filled again on 2026-12-30 with all the 126 comparisons,** the 55 that are "Not clear"
  too. By the three places that it gave until then, 23 of these had none for the second value: over the
  lower of two close levels it is nearer to the line of the higher. The fourth place is theirs, for the
  value and its name together. 22 take it, and one ends its row with the drawing. Two still have none,
  those above; and seven more labels are too long, 14 in all, from four conditions. When results are
  added, the scripts of `.ai-docs/reports/designs/2026-12-30-cover-and-sheet-to-copy.md` fill the page
  again: no test does.
