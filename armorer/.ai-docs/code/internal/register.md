<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# internal/register

The writer of the words of the results, `results/generated/texts.md`: what a person typed in
`results/monados.json` and no check can know to be true, all together, to be read (ADR 0156). It is
for who reads a change of the register.

## How it works

- `Write(opening, content)` gives the bytes of the page of one register; it writes no file. It names no
  study and no system (principle 12): `cmd/generate` gives the opening and the name of the file.
  `.ai-docs/code/results.md`, "The register of monados", says what the register is.
- **Three tables, each text once:** what was measured, 23 phrases; the conditions in short, 24, those of
  a table, of one measure (`limits`) and of a `when`; the names of the systems, 7.
- **A phrase stands with both its words, as it is printed,** and not as it is typed: "less time saved" is
  seen to be false, and "{word} time saved" is not. Beside them, how it starts where no difference holds
  shows whether the verb goes with it.
- **A condition stands beside its long form and all that it is said of,** each table after its study, so
  that one given to a wrong study is seen in the diff, and is read against the right document. Of a
  measure the register does not say the study. Two with the same short form and another long one are two
  rows.
- **The names are those of the reader:** the short one, else the one of the column; on a page `said`, but
  for a name that is typed, in backquotes. The rule is written here again, in three lines, since the one
  of `internal/result` belongs to a result that was judged. The two tests of `results/`, below, hold them
  together.
- The rows of the phrases and of the conditions are in the order of the letters, so a new one moves
  nothing else; the systems are in the order of the register, which says what is compared with what.
- **What the page leaves out has a name.** In the type `held`: the rule, the statistic, what a run is
  called, `aside`, and the phrases of a page. A member that is not there stops the page by name, so a new
  kind of text is placed by a person and is not left out unseen (principle 11). Inside `words` the types
  are those of a result, and what the page does not take of them is dropped in silence: `percent` and
  `difference`, the phrases of a cover, and `ways`, as in "No run is as low".
  The opening of the page and `docs/results.md` say so to who reads.

## What it refuses

- `ErrNone`: no phrase, no condition of a table, or no system. A register may have no `limits` and no
  `when`.
- `ErrPair`: a measure whose words are not two.
- `ErrWords`: a text that is not there, or that would break the table: `|`, `<` or a line end. It names
  the first place in the order of the letters, and the text.
- What is no JSON, or a member that the register does not have, by the error of the decoder.
- It asks no more of a text: the schema of the register and the reader of a result do.

## The tests

- A literal page, with a register invented for the test: a condition said in two tables and in two
  studies, two with the same short form, one of a `when` of two measures, a name typed, and each kind of
  name. One refusal for each rule, with its whole message.
- `TestRunListsTheWordsOfARegister` of `cmd/generate/` holds the opening; `TestGeneratedFilesAreInLine`
  the real file.
- `TestTextsAreThoseThatACanvasSays` reads the real page, and wants its phrase on each of the 126 slides
  of the published results, and its conditions in short and its names on each of the 126 covers: a page
  that showed other words than those printed would be read for nothing. The other way round, it names the
  7 texts that no canvas says today, those of what is measured once or of three systems.
  `TestTextsAreThoseThatAPageSays` wants the long forms and the names of a page on the 39 pages of two
  systems; of three, a page names two.
- The errors of the decoder change their words from a run to another, by design ("cannot", "unable to"):
  a test asks for the part that does not.

## Open points

- That a person reads a changed row is a hope: the page makes it seen in the diff.
- The phrases of a page (`phrases`), the shorter ones of a cover (`percent`, `difference`) and the ways
  of a run (`ways`) are not on it: none ends in a title. They can lie as well.
- The order of the conditions of a table, in which a title says them, is not on it: `results/testdata/monados/says.json` holds it for the pieces that it lists.
