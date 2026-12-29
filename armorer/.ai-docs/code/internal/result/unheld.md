<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# What no test of internal/result holds

A part of `.ai-docs/code/internal/result.md`: what the faults planted by hand and by script showed
that every test lets pass, and why.

## What no test holds

Each value, condition and message was changed alone, 450 faults made from the code itself
(`.ai-docs/reports/reviews/2026-12-25-implementation-result-reader/source/faults.py`), and then the
lines of the title and of the words, with their schema
(`.ai-docs/reports/reviews/2026-12-25-implementation-result-words/source/faults.py`), and those of
the three kinds after `things`, some with the schema changed the same way
(`.ai-docs/reports/reviews/2026-12-25-implementation-result-kinds/source/faults.py`), and those of
the trend, each loop cut short too
(`.ai-docs/reports/reviews/2026-12-25-result-trend/source/faults.py`), and those of the verdict,
each sign and operation turned round too, with the rules asked in another order or of another thing
(`.ai-docs/reports/reviews/2026-12-25-implementation-result-verdict/source/faults.py`), a trend's
too (`.ai-docs/reports/reviews/2026-12-25-implementation-result-trend-verdict/source/faults.py`). A
review ran the last two again on the lines of both, whole, with the faults that a critic had found
(`.ai-docs/reports/reviews/2026-12-25-result-verdict/source/faults.py`). Those of the title, of the
foot and of the image came with their piece
(`.ai-docs/reports/reviews/2026-12-26-implementation-result-piece/source/faults.py`), and again with
its fixes, each undone too, in the same script of `2026-12-26-implementation-result-piece-2`; those
of the canvases, of the closed list and of the sentence alone in that of
`2026-12-26-implementation-result-canvas`, and again with their fixes in that of
`2026-12-26-implementation-result-canvas-2`.
These pass every test:

- **The words of a refusal and of its name.** `TestRefusalSaysWhatWhereAndWhatToWrite` holds that
  a line gives the four parts, and the review reads them. The limits of a number come from the
  constants, and five cases hold them and those of the digits. The numbers of things, the names of
  the kinds and what a thing holds come from `shapes()`.
- **Which pair a refusal shows** of the two that a title has, and whether it shows a pair whole or
  one of its words: what it shows is always in the title.
- **How long a refusal takes:** a place asked for at each value again would pass.
- **Names that look the same:** two forms of the Greek sigma at the end of a word, or a Korean
  syllable and its letters apart, are two names. A person reads the names (ADR 0118).
- **The advice for the name of a member:** one with a space at its end is told to write words on
  one line, as a text is, where "leave it out" is meant.
- **What cannot happen:** a number of JSON that `big.Rat` does not read; an outcome of no thing, or
  of two, since `thing` is asked for and is one; a page whose sentence or foot is refused, of a result
  that `Judge()` took.
- **That `kind` is asked for:** without it there is no kind to ask for anything.
- **The order of the checks,** but for a member absent before one unknown: no other case has two
  faults.
- **What a trend keeps of a series but for its name:** the tests of the verdict read the name of a
  group, and not whether its series is `code` or what is `said` of it. Who draws a trend reads them.
- **What changes nothing in the verdict:** which of two gaps as wide as each other an outcome is cut at,
  and whether its first or its last gap is looked at, since a group that holds a gap as wide as its cut
  is refused; how many levels stand side by side in a result of one thing or of none, which has no two;
  where the cut starts when all the runs are one; fewer decimals than none, which write a whole number as
  none do; the decimals of a share from a level that is none, which nobody reads, and those of one that
  the levels give neither whole nor with a decimal, which is refused or asks for more either way; the
  verdicts of a kind that has none; a kind that `Read` has refused already.
- **What changes nothing:** a claimed name compared in any case, since the names of the series are
  told apart in any case already; a letter more among those that join a word or mark an exponent,
  the space that both names of a pair get, the room that a list is given before it is filled, what
  stands in place of a pair, of `{word}` or of an apostrophe as long as it joins or parts as they
  do, the step of the search of a unit, but for one that starts with a sign, what is written over a
  name already found in a title, which of two equal levels or numbers of runs a slide writes, a
  list read to its first two where it never has more, as the labels of a sheet, and the empty
  `default` that the linter asks of a `switch`.
- **The letters past ASCII beside "without", "or" and "and"** in what a title does without or compares
  with (`upTo`), and before the "fold" that ends a unit: `text_test.go` holds them for each word of a
  list, and not there.
- **"Per cent" in a phrase of shares,** which `checkShares()` looks for: the list of the words that deny
  has it, and is read first.
- **Which form a refused piece is told against** where two are as close, and how the last word of a
  row parts from the first of the next in what `Check()` says is left out.
