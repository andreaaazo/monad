<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# internal/result

Reads a result that follows its contract, refuses by name each part that leaves it (ADR 0118),
judges its differences by the rule of its study (ADRs 0110 and 0111), and writes the title, the
sentence and the foot of a page and the words of an image, a slide, a sheet and a cover (ADRs 0114
and 0118). It says too whether a piece already written has the words of its result. The contract is
`results/result.schema.json`, and `.ai-docs/code/results.md` says what it holds. The tests of the
reader are there too, in `results/`, since they read its cases; those of the verdict and of all that
is written are here. No program calls it yet: who draws a piece comes after.

Its parts: `.ai-docs/code/internal/result/verdict.md` has how a difference is judged,
`.ai-docs/code/internal/result/words.md` how each text is written, and
`.ai-docs/code/internal/result/unheld.md` what no test holds.

## Files

| File | What it gives |
| --- | --- |
| `contract.go` | `Result` and its parts, and the shape of each kind: the members it asks for and takes, what its things hold, and how many they are |
| `read.go` | `Read(content)`, the numbers as they are written, and the checks of the things and of the rule |
| `trend.go` | what only a trend has: its marks, a value of each series for each, what it claims, and values enough for it |
| `words.go` | what a text may not hold: the words that compare or count, the names of the things in a phrase, and the characters that nobody sees; what the words of a canvas hold, by the unit, and what is no unit |
| `refusal.go` | `RefusalError` and the name of each refusal of the reader, `ErrAbsent` to `ErrUnnamed` |
| `judge.go` | `Judge()`, which gives a `Reading`: the groups of runs with their levels, one `Verdict` for each thing after the first or for each series claimed, and `Lead`, the one that a sentence speaks of; its two refusals |
| `ends.go` | the two ends of each series that a trend claims |
| `digits.go` | how many decimals the levels take, and whether they still give the difference |
| `claim.go` | the claim of a verdict, as a page says it (`Claim`) and as a table does (`Short`) |
| `page.go` | `Sentence()`, what a page says after the claim or by itself, and `SentenceAlone()`, the same for a page that no foot follows; their two refusals |
| `title.go` | `Title()`, which the data puts together: what a slide says, then each condition in short, or the measure; it refuses nothing |
| `foot.go` | `Foot()`, what a page says under a drawing: the zero, which way is better, the runs and their order; `ErrFoot`, for a kind that has none |
| `canvas.go` | `Pieces(medium)`, the words of an image, a page, a slide, a sheet and a cover, each a claim, a proof, the labels beside it and what stands at the zero, with `Runs`, the number of runs that a cover says over its zero; `Check(medium, piece)`, which refuses a piece of other words; `ErrImage`, where nothing is compared, `ErrMedium` and `ErrPiece` |
| `spoken.go` | the words of a slide, a sheet and a cover, with those that the data chose; `ErrTwo`, for what is not two things, `ErrClaimless`, where nothing is judged, `ErrUnworded`, without `words`, and `ErrCover`, where a cover would not say how it was measured |
| `number.go` | the arithmetic, in exact fractions, and how a number is written |
| `testdata/verdicts.jsonl`, `testdata/sentences.jsonl`, `testdata/pieces.jsonl`, `testdata/canvases.jsonl`, `testdata/bases.json` | results in short, with the verdicts, the sentences, the titles, feet and images, and the slides, sheets and covers of each, and the whole results they are laid over |
| `testdata/drawn.jsonl` | the same, of the signed drawings |
| `testdata/signed.jsonl`, `testdata/signed.differs.jsonl` | 45 results with the slide and the cover that the signed reading gives or refuses, and each that says other words now, with its reason |

## How it works

- **It reads four times, from the outside in:** each text and each null; the kind, and the
  members that it asks for and takes; the types; then the choices, the words, the rule and the
  things. The first refusal ends it, so a person mends one thing at a time.
- **A kind is a row of data,** in `shapes()`, and the checks read it: a new kind adds a row and no
  branch. The rule of the pairs, as many runs of each thing, and what only a trend has are checks
  of their own. Where a kind has no `each` or no `rule`, as the answers, their checks and their
  texts are of nothing.
- **A series is read as a thing:** `all()` gives it as one, so each rule of the things holds for it with
  no copy, their names, their number and their one value at least. A null is taken only as a value of a
  series (`gaps`), and is nil there.
- **A thing holds one of what its kind lets it hold:** none, or two at once, is refused as a
  count, at the thing; one of another kind, as a member, at its own place. `all()` gives the things
  of every kind, and that of an outcome, which stands alone in `thing`.
- **A refusal says what, where, what was found and what to write,** in one line. `RefusalError`
  has the four apart, and `errors.Is` finds the name. The measure stands before it from the
  choices on: until the types are read there is none to say, so a null, a kind, a member, a type
  or a number is refused without it. Who reads many results says which one it was.
- **A wrong type is told in the words of the decoder,** which name a type of Go beside the place.
  The first program that shows a refusal to a person says what it needs there.
- **What to write is true of its place.** A number says that a run alone may be 0, since a percent
  and a least are above it; the digits say their own limits at once.
- **The place is asked for only by a refusal.** It is as long as the file is deep: asked for at
  each value, 210 KB of lists 5,000 deep take 14 s in place of 2 ms.
- **A number keeps its value, and no final zero.** `Number` is a `big.Rat`, read from the text of the
  file: 0.1 is one tenth, and 10.0 is 10 ("Open points"). The two ends are compared on the rounded
  number, as the schema does: a run of 999999999999999.99999 is refused by both. From 1e-12 to under
  1e15, in at most 40 characters, so that a file cannot ask for a number of a million digits. The
  limits are checked before the digits are read. A zero has no exponent, by which it could hide a small one.
- **The words are checked in one order:** the unit, the texts that nothing fills, those that end a
  sentence with a full stop, the figures of the phrases, the words that compare or count, then the words
  of a canvas (their verb and forms, the two words with their ways, the places, the unit), and last the
  words of time and of speed.
- **A phrase is read for what denies or multiplies** (`denied`, ADR 0152), **and for the names**
  (`checkPhrases()`): it stands beside a difference, and one that names a thing gives it to that thing,
  "36% less time with make" where make is the slower. So any name is refused there, of the first thing
  too, in each kind; a thing called by a common noun of its phrase, or by its article, "A", gets another
  word or another name. The two places are taken out first, since a thing may be called "unit". It has
  one space between two words and no full stop at its end, as the sentence goes on.
- **A refusal says how an honest text is written** (`reworded()`): "response time" for "response times",
  "without a network" for "no network", "failed builds" for "builds that fail to end", another word for one
  that only ends in fold. Of the other words, as "hardly", it says only what they do. The list stays closed
  to all.
- **The unit decides,** by the two patterns `times` and `rates`: which two words `direction` takes with
  which ways (`directions`), and whether a phrase may speak of time or of speed (`checkNature`). A refusal
  prints the lists of that unit, so that a person never looks for one.
- **A text ends a sentence by its place, and not by its name alone** (`ending`): the basis, a reason, and
  the `long` of a condition and of `when`. That of a mark ends none, and may have a full stop.
- **A phrase says its unit,** as a whole word and in its own letters, since mW is no MW, unless
  `difference` has `{unit}`; of a unit that starts with per, `whole` alone. The refusal names both
  ways, `{unit}` first: a unit typed in each phrase reads as "less ms time". `standing` looks for
  it: a letter, a figure or a hyphen beside it joins, and an apostrophe does too, so "s" is not
  found in "monados's"; the place of the word holds no unit. The two signs of micro, U+00B5 and
  U+03BC, look the same and are one there.
- **A number of times is no unit** (`multiplies`): times, x, × and a word that ends in fold or, past a
  hyphen, in times. A canvas sets the difference beside "more", and from 3 times to 6 it is "3 times more"
  of what doubled. A size stands in its unit, or as a share, and a product takes a hyphen, "GB-seconds".
- **A figure is read whole:** "99.100" and "1,000" are one each, in the digits of any script. A phrase
  may type a figure of the measure or of the unit.
- **It sees what the schema cannot:** a figure that nobody measured, or a thing named, in a phrase; a
  phrase without its unit; two things with one name, long, short or said, whatever the case and the
  spaces; a pair with more runs of one thing, and a series with more or fewer values than the marks; a
  claim of a series that is not there, or of more values at an end than half of those of a series; more
  than 40 characters; a zero with an exponent; digits or `ends` a hair over a whole number; a unit that
  starts with a figure of another script; a word with the long s of old print, ſ, which `(?i)` of Go
  takes for an s.
- **The words are written twice,** here and in the schema, which has no switch for the case and
  shares no file with Go. Nothing generates one from the other. `inWord` holds the letters and
  the hyphens that join, as the patterns of the schema do. Compared on 2026-12-25 with each
  character of Unicode before, inside and after a word, the two said the same.
  `TestEachTextRefusesTheWordsThatTheDataSays` and `TestTextRefusesEachCharacterThatNobodySees`
  try each word and each row of characters on both.

## How the two are held together

- `TestReaderRefusesByName`: each case of `refused.jsonl` is refused under its name and no other,
  at its place. A name with no case fails.
- `TestSchemaAndReaderAgreeOnEveryBrokenMember`: each member of each example takes each value of
  `brokenValues`, one at a time, most of them wrong. The two refuse the same ones, but for the six
  rules of `apartRules`, which the schema cannot write; the reader always by name.
- `TestReaderTakesEachValueThatTheSchemaLists`: a value added to a closed list of the schema.
- `TestReaderKeepsEachNumberAsItIsWritten`: the one test that looks at what `Read` gives back.
- `TestReaderRefusesWhatIsNoResult`: a result cut at each of its bytes, two in one file, a member
  that stands twice, a letter that is none.

## How the verdict is held

- `TestReadingSaysWhatIsListed`: each row of five lists, word for word. `sentences.jsonl` has each form of
  a sentence, each of its parts alone, and both refusals (ADRs 0114 and 0115: a condition is said in the
  words of the study, and in every form). `pieces.jsonl` has the first letters of a sentence, each form
  of a title and each result that has its measure for one, that of a yes or a no as a question (ADR
  0156), each part of a foot, of an image and of a page, and their refusals. A name, a unit and a noun
  that end with a full stop have a row for each place where they end a sentence. `canvases.jsonl` has
  each form of a slide, a sheet and a cover, whole and in its order, and each refusal: the conditions in
  their short form too, as "VM" (ADR 0115), and the short names (ADR 0116). In `verdicts.jsonl` those at
  9.9, 10 and 10.1% confirm ADR 0110, those at 99.4, 99.5 and 100%, with the miss at 9.996%, ADR 0111,
  and those of the signed ice, its four months on 48 years, ADR 0112. Each limit has a row on both its
  sides, of a rise and of a fall. A `line` is a refusal whole, as a person reads it. `drawn.jsonl`
  has the 92 results of the signed drawings that compare things: a change of how a number is written
  shows there. Its answers are those of the code before the review, but for the decimals of 15 that ADR
  0153 changed. The "Confirmation" of that ADR names `published.jsonl` too, the 856 results of monados: it
  went on 2026-12-30, and `verdicts.jsonl` and `FuzzEveryWordIsTrue` confirm it alone.
- `TestCanvasesSayWhatWasSigned`: the 45 results that the signed reading was tried with, against its
  slides and covers. It refuses 30, and so does this one: 24 are not two things with runs enough, two
  have no words, and four are refused before a canvas is asked for. The test names the refusal of each.
  Of the 30 slides and covers of the other 15, 14 say the same, 10 other words, and 6 are refused; each of
  the 16 is listed whole with its reason, and one that is not needed any more fails. The colon after a
  name on a cover, which no signed one had, is put there by a rule of the test and not listed; another
  one leaves out the forms with their runs over the zero, which none had either.
- `TestPieceWithoutAWordIsRefused`: each form of each medium of an example, with each of its words left
  out, one at a time: what is left is another form, or is refused (ADR 0114).
  `TestPieceOfOtherWordsSaysWhatItLeavesOut` has a reason, a space and two values changed, and what the
  refusal says of each, gone or added; `TestPieceIsReadAgainstItsClosestForm` wants it to name no word of
  a longer form. `TestPieceWithOtherRunsOverItsZeroSaysWhatItAdds` puts a wrong number over the zero of
  each cover, and wants it named before the words at the zero.
- `TestPieceWithOneLetterChangedIsRefused`: each letter of the first and of the last form of each medium
  changed or taken away, and its first two rows made one, for a claim with no comma and for one with it.
  `TestPieceWithAnotherWordIsReadAgainstItsForm`: the fullest form with one word changed is read against
  that form, though it leaves out no word of a shorter one: what it adds counts too.
  `TestEachWordThatDeniesHasItsWayOut`: a refusal offers no way out that is false of its word, as "without"
  is of what hardly happens.
- `TestExactlyTenPercentHoldsAtEveryScale`: a thousand levels, each with one a tenth under it.
- Compared once with the signed reading, on 12,000 random results
  (`.ai-docs/reports/reviews/2026-12-25-implementation-result-verdict.md`): the same verdict and the
  same lead in each one that both judge. So on 7,850 random trends. Then with the rule written again
  in another language, from this page: 1,153 rows of the lists and 9,000 random results near the
  limits, the same words, the same levels and the same refusals
  (`.ai-docs/reports/reviews/2026-12-25-result-verdict/source/oracle.py`). The general test
  reads 8,000 others at each run ("The general test" of `.ai-docs/code/results/random.md`).

## Open points

- **A run typed with a final zero loses it:** 10.0 is read as 10, so the levels of a study whose every
  run ends so take a decimal less. Pairs of 10.0 and 8.0, 9.0, 9.0, 9.0 are "−1.3" for −1.25, and the
  general test, which counts the decimals in the same way, sees nothing. Of the 856 published results
  83 lose a zero, and none gives another difference for it. To keep it as typed is no answer by itself:
  monados writes a count as 86780.0 fragments. A contract that says that a final zero was measured
  would settle it, with those pairs as a row of `sentences.jsonl`.
- **Whose value is "written as 0" is not said:** the levels alone are looked at, and runs of 0.4, 5
  and 5 pass with no decimal. The sentence writes the runs of an outcome and of pairs alone, which
  are looked at. No piece writes each run yet: who draws one says which decimals the runs have.
- **Over a foot, a value beside a missing result is not said to be a median:** "1.5 ms with monados.
  No result with NixOS…", over "2 runs", as the signed page. Without a foot the sentence says it,
  "Median of 2 runs."
- **A unit that is a word keeps its small letter where a sentence starts,** "packets in the load: …",
  since the rule makes no exception. A phrase that starts with another word avoids it. With inches
  written "in", so does every phrase that starts with that word.
- **An image is as wide as its words:** the measure, the claim and the name of a thing are of any
  length up to that of the contract, and nothing here measures them. The design measured its lines at
  297 of the 304 px that it has. Who draws it, after the rules of the space, measures them again.
- **A canvas is not measured either:** a cover has room for the first of its forms, or for a later one,
  only by the letters and the room that the design gives it. `Pieces()` gives them all, the fullest first,
  and who draws a cover takes the first that fits, and refuses a result of which none does. A form with
  `Runs` comes before the same one with none: it asks for a row more in the drawing. `Check` takes the one
  with none too, and cannot tell a number that had no room from one forgotten. The words of 91 covers of
  the 126 comparisons of monados, all that `docs/cover.md` can draw, were read back from the page on
  2026-12-30, and `Check` took each; 23 have `Runs`.
- **A cover of two numbers of runs says its conditions alone,** and neither the median nor the runs: the
  page that it leads to says them. Without a condition and a `when` it is refused.
