<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The tests of the page to copy

A part of `.ai-docs/code/tokens.md`: how the page of `docs/web.md`, and a claim beside its proof on it, are
drawn in the pinned browser with the files of the package alone. The style sheet they read is of
`.ai-docs/code/internal/css.md`; what is left to a review, of `.ai-docs/code/tokens/unheld.md`.

- **The page to copy,** in `example_test.go`: it saves the page of `docs/web.md` beside the files of the
  package alone, opens it at eleven widths, in Product and in Brand too, and prints it at two. Each class
  is whole; title, proofs, table and command start on one line, which the test works out again from the
  tokens and the window; each claim is centred on its proof, `space.within` from it, and from `window.seam`
  starts and ends with its letters within half a pixel; the two have one size, `space.next` apart; it folds
  under `window.seam`, never on paper; a row is a line and twice `space.read-row`, and a value stands under
  its name under the width that the page writes, 23 rem, the least whole one where the table keeps its
  lines; it is centred over `page.widest`; a second pair in one `.result` has its measure too; and at 320
  px a long word in a proof, in a cell and in a command makes nothing scroll. **On a phone,** emulated, at
  390 and 320 px, it is as wide as the screen, with the text at 200% too, and its margin is 18 px, 36
  there. In 390 it was 980 px wide with no `viewport` line, then 482 for its table (2026-12-30).
- **A claim beside its proof,** in `claim_test.go`: the pair of that page, written again with 6 values, the
  3 classes, a proof of 2, 3 and 4 lines, in Evidence and in Product, 108 pairs in all, at five widths and
  on paper. It runs 14 times: with letters anywhere, near whole pixels and on them, with the text at 200%,
  with the spacing of a reader, with a product around it that stretches each pair and gives a margin to
  each `<div>` and `<p>`, and with no `text-fit`. No claim is taller than its proof by over half a pixel,
  leaves its column, covers the proof, or stands off its middle; each has the size that the formula gives,
  worked out again from the signed styles; a proof is as wide as `page.measure` beside its claim, 28 rem at
  most under it, or as the tokens leave it; and a claim over its proof is `space.within` from it. The size
  is not asked for under the spacing of a reader with `text-fit`, where only the limits are. On paper each
  is 52 px, and covers no proof with that spacing either. The pairs stand in a text of another size,
  `.type-heading`, so that `.type-proof` taken off `.result` is seen.
  - **`text-wrap: pretty` on a claim broke it on two lines** (tried, 2026-12-30): it is short for
    `text-wrap-mode: wrap` too, and a rule in no layer wins over the class. So `docs/web.md` asks
    for `text-wrap-style`. The page has no such rule since ADR 0163: `dd`, `li`, `p` and `pre` take the
    break of `<body>`, a figure in `.type-data` none, and a field, an editable box and an editable title
    are `stable`; `TestThePageToCopyHoldsWithThePackageAlone` reads each.
  - **The box is `container-type: size` wherever the two stand side by side,** and `inline-size` only where
    the claim stands over its proof, since there a box of `size` has no height. The page had it from 75
    rem, as the formula: that number could move with every test green, and with no effect on the page. **It
    keeps the pair on one sheet too:** a box with size containment does not break between two (CSS
    Containment 1, "Size Containment"). With `inline-size` there, 5 of the 108 were cut (2026-12-30).
  - **`align-content: start` on `.result`, and no `align-self`** (2026-12-30): in a grid or a flex parent
    that stretches the pair, and in a `.result` with a height of its own, the first alone keeps the claim
    on its proof. The second alone fails with that height, and beside the first moves no letter.
  - With no box, or with one of no height, as `align-items: center` makes it, a claim has the size of its
    step, or of the text: the same file draws both, and holds the two sentences of `docs/web.md`.
  - **Accepted:** on paper, with no `text-fit` and with the spacing of a reader, "+1,234 MiB/s" breaks on
    two lines, over and under its proof (seen in the pinned browser). ADR 0134 gives paper the step with no
    limit, and one would draw every claim on paper at 39 px there.
  - `.type-proof` and `.type-body` are drawn alike today, so no browser sees one in the place of the other:
    `TestTheWebPageNamesTheRulesOfThePageToCopy` reads the class in the page.
  - The table of `docs/web.md`, what each column holds, is read by that test and held to what is drawn, its
    head by the test of the room of a pair, since the two columns could be swapped there (2026-12-30); its
    71 and 43 px are worked out from the column and from 7.4.
- **Rules of `docs/web.md` drawn both ways, in `claim_test.go`,** the words of each read there
  (2026-12-30):
  - **a pair in a box as wide as what it holds,** in six forms: the proof keeps 32 rem and the claims get 20,
    and with the advice of the page they get all their column. The column holds a `100%`, which such a box
    counts as nothing, and `.claim-box` has no width of its own, by its `size` containment: with no
    `min-inline-size` the proof falls to 192 px, in silence. It is 0 where the claim stands over its proof,
    or a phone scrolls;
  - **names beside claims** start their text on the line of the proofs with the columns of `.result`, and
    not with `page.names`;
  - **a wide table,** in the box `.wide-table`, drawn as `docs/web.md` writes it: brought to six columns it
    starts at the margin at 896, 1024 and 1200 px and on the line at 1440, its heading always over it, and
    nothing scrolls. One of two columns stands where it does with no box, to the pixel. The box is a flex
    row that wraps, whose first item is as wide as the claims, so no width is written by hand. Its gap
    between a heading and its table is `space.group`. The tree of accessibility was read once with the box
    and without, and is the same;
  - the 25 rem that a product sets on a section move the claims of that section, and not those of the page,
    just under and just over the two widths of a window, where the column never jumps.
- **The column counts on each length of a product,** drawn at 75 rem: with a measure of 40 rem the claims
  leave the proof all of it, with a half line of 2 rem that too, and they never go under names of 30 rem.
  A number of the package in the place of a property was green until then: a mutation trial found it
  (2026-12-30).
