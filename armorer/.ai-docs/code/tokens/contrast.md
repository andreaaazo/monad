<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The tests of the contrast and of the gaps

A part of `.ai-docs/code/tokens/tests.md`: what holds `tokens/contrast.json` and
`tokens/constraints.json`. How a contrast is measured is in `.ai-docs/code/internal/contrast.md`.

- **`contrast_test.go` holds the 114 signed rows,** each with its use, size, weight, least contrast
  and Lc in light, in dark and in Brand, and compares them whole with every view: 6720
  measures, 112 in each, since two rows are of light alone and two of dark and Brand. On a sheet a
  state has the Lc of the ink of the text on the same ground, and a ground with no row of that ink
  is said by its name. The Lc are those the user signed; the least ones were worked out apart, from
  ARC's page. A row and its value changed together pass, as in the table of the colours.
  - A sheet is measured at the size of a window, 18 px, which no style has there: at its 16 px a test
    measures each style, above (ADR 0124).
  - No row stands on white paper, where all but Brand stands once a browser leaves the grounds out:
    the text over 36 px is measured there, above. Tried by hand: a state has Lc 104.8 there, and the
    ink of a filled button or of highlighted words 0, so both keep their ground (`docs/web.md`, "On
    paper"). Brand asks the browser to keep its ground (ADR 0040): printed by the pinned Chrome with the
    grounds off, it does, and its text has 96.7 (2026-12-25). Without that request Chrome darkens the
    words by itself, to 53.4; one that did not would leave them at 7.6.
  - Every colour role of every view has a pair, as a token or as a ground: a new role fails until
    it has one, but the veil behind a dialog, by its name: its contrast depends on what is behind, and
    no pair may name it.
  - **Every word behind a dialog has Lc 30 or less,** each text of a signed pair and its ground, in the
    page and in each section of another theme or context that a page may hold, under the veil of the
    page. The first form tried each veil on its own page alone, and a field in a light section of a dark
    page had 32.1. The 30 stands in no file of data: it is the one contrast that a word may not pass,
    of one colour, and a member of the schema for it would serve nothing else. ADRs 0143 and 0158 say
    it, the test writes it as a literal, and holds the sentence of `docs/colour.md`, with the role it
    names, to it. **A veil a hundredth weaker is refused, over six sections in light and over
    two in dark:** with a measure that always gave 0 the first test passed, and the two counts hold the
    sections and the rounding too. The veil and the page are mixed in the bytes of sRGB, as a browser
    does, and rounded the way that gives the most contrast, since a screen rounds in its own way: at
    0.78 in light the plain sum gives 29.8 on the page itself, and the pinned browser drew 30.3.
  - Nineteen seeded faults change one token in memory, and the test expects exactly the pairs and the
    gaps they break: one that breaks nothing shows that the checks do not refuse too much. Three hold
    the weights: an error at 69.99 for 70, refused as a label alone, one at 59.77 for 60, refused as
    a strong word too, and a destructive fill that leaves its label 69.87 for 70. A fault on a token
    that is missing says its name and fails alone: a panic there stops the program, and hides the
    tests that had not ended, other ones at each run (tried).
  - The words of a role give the lightest weight of its uses `text` and `spot` at 18 px when it is over
    400, and no other "weight" with a number. On a sheet the words of a state give none: it has the ink
    of the text there.
  - So a rule taken away together with its rows is still seen, by those words or by the weights of the
    styles, for each ink that a style may take beside its own. For `color.text.primary` and
    `color.text.placeholder`, for the weight of `color.text.display`, and for one ground taken out of
    a rule, only the signed rows say so (tried).
  - The choices the schema allows in `when` are those of the resolver document, both ways, but for
    `motion`, which no pair depends on: a new theme, context or medium is added to both.
- **`constraints_test.go` holds the ten signed gaps** in every view. One is between the ink
  round the layer in front and the grey of a control, which a window behind keeps: without it the first
  could take the second, and every pair would pass (tried). Brand takes those of dark, and each other
  medium those of a window, since no state is in a gap. A row and its value changed together pass here
  too.
