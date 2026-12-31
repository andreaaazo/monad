<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# internal/contrast

Measures the contrast of a text or a shape on its ground, and tells whether each pair of a
file has the contrast its use needs, and whether tokens keep the gaps another file asks.

| File | What it gives |
| --- | --- |
| `contrast.go` | `Lc(shape, ground)`, the formula: above 0 for dark on light, below 0 for light on dark |
| `least.go` | the least and the most contrast of a use, by size and weight, or by the limits of the file |
| `pairs.go` | `ReadPairs(content)`, `Pairs.Measure(input, tokens)` and `Pair.Holds()` |
| `orders.go` | `ReadConstraints(content)`, `Constraints.Measure(tokens)` and `Gap.Holds()` |

It takes the bytes of `internal/oklch` and the types of `internal/dtcg`, and neither imports
it. It names no token, theme or context: the files of Armorer are `tokens/contrast.json` and
`tokens/constraints.json`.

## The formula

- The formula is written from one page of mathematics, its published document, and is no
  port of a library (ADR 0034). `.ai-docs/sources.md` pins the document, and says what
  nobody opens.
- **Bytes go in, not the exact channels.** The measures the user signed were taken from the
  bytes a screen shows: without the rounding, 215 of the 279 signed values change at one
  decimal. The document allows both.
- **The result is not rounded:** 44.991 is under a limit of 45, and would pass as 45.0.
- Under a scaled difference of 0.1 the contrast is 0, and just above it is 7.3: the formula
  jumps there. A pair of colors that meets that jump can lose its contrast whole for one
  byte.

## The contrast a use needs

- **The table is ARC's "Sorted by Font Size",** with the rules of its level Gold (ADR 0006,
  ADR 0034). `.ai-docs/sources.md` pins the day it was read. It is in Go, not in the data,
  because it is a standard's and no file of ours chooses it. What is no text is the
  opposite: 45 is a choice of the user, so it is `nontext` in the file.
- **`dim` is a shape under those 45 on purpose,** and only the edge of a control that does not answer
  is one (the user decided, ADR 0154). It has a least and a most, once for all, in the member `dim`: 30
  and 40. The 40 is of the approved drawings; the 30 is ARC's, for a disabled text.
  The most is under `nontext`, or the file is refused (`ErrDim`): so no contrast is right for both
  uses, and a rule with the wrong one fails.
- Only the rows from 16 px are here, the size of a text on a page of A4. A smaller size is
  refused until it brings its row, its use and its test: ARC gives the 14 px row too, and ADR 0031
  allows it.
- Between two sizes the row of the smaller one counts: it is the stricter one. ARC also
  permits a value between the two rows, and says no rule for it.
- **`body` needs 15 more when its cell is under 75, and never less than 75.** ARC's words
  give 70 to body text of 18 px at weight 700. Its lowest level already asks 75 of body text,
  so ours is the larger of the two.
- **Two rules are Armorer's own, stricter than ARC's:**
  - a cell with no number is refused for `spot` too. The page has two marks there: one asks
    for a larger or heavier font, the other, at weight 200 up to 24 px, still allows text
    that is no content. The copy of the table in the tests keeps both marks;
  - the most of Lc 90 above 36 px is for `spot` too. ARC writes it for body and fluent text.
- Text of 48 px at weight 100 needs at least Lc 90 and may have at most 90, by the two rules
  together: `Holds` refuses any other contrast, so in practice nobody sets text there.
- **The size a rule gives decides whether the most of Lc 90 applies,** and it is the smallest
  size of that text. A rule of 18 px says nothing of the same role at 40 px: a test of `tokens/`
  measures each style at its own size (`.ai-docs/code/tokens/tests.md`).

## The pairs

- A rule says that a token may sit on some grounds, for one use. `When` lists inputs of the
  resolver document, and the rule is for those that match one of them whole; with none, for
  every input. So a value that changes one day in a single context is measured with no edit.
- **What would let a pair pass in silence is refused by name.** `ReadPairs` refuses a missing
  or null `nontext`, `dim`, `rules`, `on` or `use`, an unknown use, and a size or a weight on what is no
  text. The schema of `tokens/` refuses them too, but only its tests run it. It refuses limits of `dim`
  that are not in order as well, which the schema cannot compare.
- **`Measure` refuses an input that leaves out a choice a rule names.** The resolver fills it
  with its default and `Measure` cannot: with no context, the pairs of a rule for one context
  would vanish with no error.
- It checks every entry of `When`, even after one matches, so whether an input is refused
  never depends on the order of the entries.
- **The tokens are those the resolver gives for the same input.** `Measure` cannot tell: an
  unknown theme, context or medium, or dark tokens with a light input, are the fault of the caller.
  The resolver refuses the first, when it gets the same input. The tokens are an argument
  because the seeded faults change one in memory.
- **A path that names a token of another type is refused as one that names none**
  (`ErrPath`, "path that names no whole color"), in the pairs and in the gaps: a style of text has
  no contrast of its own. So is a color with an `alpha`: its contrast depends on what is behind it.
- The same pair given twice is refused, by a rule written twice or by a ground named twice.
  The same token on the same ground for two uses, or at two sizes or weights, is two pairs.
- A pair keeps its measure whole, and `Holds` compares that: a table that rounds it is for
  people.
- **What the code alone lets through,** and the schema or the views of `tokens/` stop:
  - a rule that is not for the input is not checked: a wrong path or size in it is refused
    only for an input it is for;
  - a value in `When` that no context has, as a mistyped theme, matches nothing in silence;
  - a size or a weight of 0 on what is no text reads as none.

## The gaps

- Two lists, since they measure two things. `fainter`: on one ground, each token has less
  contrast than the one before it, by `least` in Lc. `distinct`: any two tokens differ by
  `least` in OKLCH lightness.
- **`distinct` says how far, never which way.** Any two are compared, not only neighbours: a
  third state equal to the first would pass. Two states swapped do pass, so an order that is
  no order of contrast needs a test of its own (`.ai-docs/code/tokens/contrast.md`).
- **One ground is enough for an order.** While its tokens are all darker than the ground, or
  all lighter, and none is so near that its contrast is 0, the term of the ground cancels out
  of the difference: the gap is the same on every such ground. So Brand, on Void Black, has
  the gaps of dark.
- `Holds` has a tolerance of 1e-9, because 0.24 − 0.20 is under 0.04 in floating point.
- `ReadConstraints` refuses a missing or null list, ground, `least` or second token, by its
  place in the file, as `/fainter/1`: a group has no name of its own.
- `Measure` takes no input, unlike the pairs: a constraint holds in every view.
- The same gap given twice is refused, the other way round and with another `least` too: two
  numbers would say the same thing.
- A `least` of 1e-9 or under is taken, and the tolerance then lets two equal colors pass. No
  real constraint is so small.

## The tests

- **Where the expected values come from:** the ten of the colour cards in Figma, and six
  examples worked out from the document (the user decided). Four are greys at the limit
  under which contrast is 0. Red on black shows that the luminance, and not the green alone,
  tells the lighter color. `#0E0E0E` on `#919191` is 44.991, which rounding would change. A
  seventh came later, worked out the same way: green on red, so that red alone does not tell
  it either.
- **A new expected value never comes from this code.** It comes from a second calculation,
  written from the document in another language, and the report of the change holds it. The
  program that gave the signed values is not run again (ADR 0034).
- Each constant of the formula moved by 0.1% either way fails a test.
- `least_test.go` holds a second copy of the table, in the shape of the page, with its marks.
  Each value is also asked one pixel below its size, where the row above still counts.
- The fixtures of `pairs_test.go` and `orders_test.go` use names of their own, as "ink" and
  "sheet": the names of Armorer are tested in `tokens/` (`.ai-docs/code/tokens/tests.md`).

## What no test holds

- `<=` in place of `<` at the limit of near black, 0.022: no color of 8 bits meets it, tried
  on all of them. The same at the limit of 0.1: no two greys meet it, the other pairs were
  not tried. `>=` in place of `>` between the two luminances: when they are equal both give
  0.
- **A text that a product sets larger than 36 px with no style of ours.** `color.text.primary` is
  Lc 96.8 on the page in light, past the most of 90. In a style it fails a test of `tokens/`.
- A `why` that says nothing: the review reads it.
- Six of the thirteen constants moved by 0.01%, one way each: a reader compares them with
  the document.

## Before each push

The repository is public, and nothing of the library enters it (ADR 0034). Two searches,
run in `armorer/`, give one file each, `internal/contrast/contrast.go`:

- `git grep -n -i -e apca -e sapc -- . ':!.ai-docs' ':!.claude'`: one line, the address of
  the document. `.ai-docs/` and `.claude/` are left out because they name the library to
  forbid it.
- `git grep -l -E '2126729|7151522|0?721750' -- . ':!*.md'`: the coefficients of luminance,
  in no other file, `.ai-docs/` included.

## Open points

- Only tests read the two files. The matrix of the pairs as a file comes with the provenance
  (ADR 0034).
