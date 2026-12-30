<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# docs/program.md

A part of `.ai-docs/code/docs.md`.

## The tests

`docs/program.md` is read by `tokens/program_test.go`. What stands before "The styles of the text" is
held sentence by sentence, as when it was a section of `README.md`
(`.ai-docs/code/internal/views.md`). There, each member of a colour in the schema has its row, but for
`colorSpace`; and the item of `CHANGELOG.md` on the views names each, its two files and the members of a
view, and nothing else. The styles are held by their names and values, both ways, there and in the
schema of the views:

- The rows are the members of the schema, the names of each row are a literal, and so are those of
  the text around.
- **Each example is worked out again from its rule,** and never copied: a `rem` in each case, a space
  on larger letters, where the letters stand in a line, a canvas. What a system or a font says is a
  literal of the test: Android's 30 for 18, the ascent of Barlow and of Inter.
- The kinds in the schema are those of the four faces. The four members that two schemas share have
  one text.
- Of the words alone, a test holds those that would draw a wrong text: the ink "of the same view", a
  line "never a multiple" of the one of the font, a space "with its unit", `liga` and `calt` "off".
  The rest: `.ai-docs/code/tokens/unheld.md`, "A style outside a web page".

## Open points

- **X11 and X12,** how a program finds a view and which theme a file takes, are provisional (ADR
  0117). They were public already, and moved as they were.
