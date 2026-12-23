<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# internal/contrast

Measures the contrast of a text or a shape on its ground: `Lc(shape, ground)`. Lc is
above 0 for dark on light, below 0 for light on dark. It takes two `RGB` of
`internal/oklch`, which does not import it.

## How it works

- The formula is written from one page of mathematics, its published document, and is no
  port of a library (ADR 0034). `.ai-docs/sources.md` pins the document, and says what
  nobody opens.
- **Bytes go in, not the exact channels.** The measures the user signed were taken from the
  bytes a screen shows: without the rounding, 201 of the 261 signed values change at one
  decimal. The document allows both.
- **The result is not rounded:** 44.991 is under a limit of 45, and would pass as 45.0.
- Under a scaled difference of 0.1 the contrast is 0, and just above it is 7.3: the formula
  jumps there. A pair of colors that meets that jump can lose its contrast whole for one
  byte.
- It only measures. How much contrast a text needs, and which colors sit on which ground,
  come with the second increment of
  `.ai-docs/reports/designs/2026-12-23-contrast.md`.

## The tests

- **Where the expected values come from:** the ten of the colour cards in Figma, and six
  examples worked out from the document (the user decided). Four are greys at the limit
  under which contrast is 0. Red on black shows that the luminance, and not the green alone,
  tells the lighter color. `#0E0E0E` on `#919191` is 44.991, which rounding would change.
- **A new expected value never comes from this code.** It comes from a second calculation,
  written from the document in another language, and the report of the change holds it. The
  program that gave the signed values is not run again (ADR 0034).
- Each constant moved by 0.1% either way fails a test.

## What no test holds

- `<=` in place of `<` at the limit of near black, 0.022: no color of 8 bits meets it, tried
  on all of them. The same at the limit of 0.1: no two greys meet it, the other pairs were
  not tried. `>=` in place of `>` between the two luminances: when they are equal both give
  0.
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

- Nothing but tests calls `Lc`: the pairs of the tokens come with the second increment.
