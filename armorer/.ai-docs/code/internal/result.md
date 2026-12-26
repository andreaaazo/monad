<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# internal/result

Reads a result that follows its contract, refuses by name each part that leaves it (ADR 0118),
judges its differences by the rule of its study (ADRs 0110 and 0111), and writes the title, the
sentence and the foot of a page and the words of an image (ADRs 0114 and 0118). The contract is
`results/result.schema.json`, and `.ai-docs/code/results.md` says what it holds. The tests of the
reader are there too, in `results/`, since they read its cases; those of the verdict and of all that
is written are here. No program calls it yet: the slides, the sheets and the covers come after, in
this package.

Its parts: `.ai-docs/code/internal/result/verdict.md` has how a difference is judged,
`.ai-docs/code/internal/result/words.md` how each text is written, and
`.ai-docs/code/internal/result/unheld.md` what no test holds.

## Files

| File | What it gives |
| --- | --- |
| `contract.go` | `Result` and its parts, and the shape of each kind: the members it asks for and takes, what its things hold, and how many they are |
| `read.go` | `Read(content)`, the numbers as they are written, and the checks of the things and of the rule |
| `trend.go` | what only a trend has: its marks, a value of each series for each, what it claims, and values enough for it |
| `words.go` | what a text may not hold: the words that compare or count, and the characters that nobody sees; what a title and the words of a canvas hold, by the unit |
| `refusal.go` | `RefusalError` and the name of each refusal of the reader, `ErrAbsent` to `ErrUnnamed` |
| `judge.go` | `Judge()`, which gives a `Reading`: the groups of runs with their levels, one `Verdict` for each thing after the first or for each series claimed, and `Lead`, the one that a sentence speaks of; its two refusals |
| `ends.go` | the two ends of each series that a trend claims, and `ErrMost`, where the first does not change most |
| `digits.go` | how many decimals the levels take, and whether they still give the difference |
| `claim.go` | the claim of a verdict, as a page says it (`Claim`) and as a table does (`Short`) |
| `page.go` | `Sentence()`, what a page says after the claim or by itself, and `SentenceAlone()`, the same for a page that no foot follows; their two refusals |
| `title.go` | `Title()`, the title for how the result ends, or the measure where it has none; `ErrTitle`, where the one that is asked for is missing, and `ErrOther`, where it speaks of another difference |
| `foot.go` | `Foot()`, what a page says under a drawing: the zero, which way is better, the runs and their order; `ErrFoot`, for a kind that has none |
| `canvas.go` | `Pieces(medium)`, the words of an image and of a page, each a claim, a proof and the labels of its rows; `ErrImage`, where nothing is compared, and `ErrMedium` |
| `number.go` | the arithmetic, in exact fractions, and how a number is written |
| `testdata/verdicts.jsonl`, `testdata/sentences.jsonl`, `testdata/pieces.jsonl`, `testdata/bases.json` | results in short, with the verdicts, the sentences, and the titles, feet and images of each, and the whole results they are laid over |
| `testdata/published.jsonl`, `testdata/drawn.jsonl` | the same, of the results that monados published and of the signed drawings |

## How it works

- **It reads four times, from the outside in:** each text and each null; the kind, and the
  members that it asks for and takes; the types; then the choices, the words, the rule and the
  things. The first refusal ends it, so a person mends one thing at a time.
- **A kind is a row of data,** in `shapes()`, and the checks read it: a new kind adds a row and no
  branch. The rule of the pairs, as many runs of each thing, and what only a trend has are checks
  of their own. Where a kind has no `each` or no `rule`, as the answers, their checks and their
  texts are of nothing.
- **A series is read as a thing:** `all()` gives it as one, so each rule of the things holds for it
  with no copy, their names, their number, their one value at least, and the figures that a title
  may type. A null is taken only as a value of a series (`gaps`), and is nil there.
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
- **A number keeps its digits.** `Number` is a `big.Rat`, read from the text of the file: 0.1
  is one tenth. The two ends are compared on the rounded number, as the schema does: a run of
  999999999999999.99999 is refused by both. From 1e-12 to under 1e15, in at
  most 40 characters, so that a file cannot ask for a number of a million digits. The limits are
  checked before the digits are read. A zero has no exponent, by which it could hide a small one.
- **The words are checked in one order:** the unit, the texts that nothing fills, those that end a
  sentence with a full stop, the title, the figures of the phrases and of the title, the words that
  compare or count, then the words of a canvas (their verb and forms, the two words with their ways,
  the places, the unit), and last the words of time and of speed.
- **The unit decides,** by the two patterns `times` and `rates`: which pairs a title takes
  (`turned`), which two words `words` takes with which ways (`directions`), and whether a phrase
  may speak of time or of speed (`checkNature`). A refusal prints the lists of that unit, so that
  a person never looks for one. For a pair it says of which value each word would be said.
- **A phrase says its unit,** as a whole word and in its own letters, since mW is no MW, unless
  `difference` has `{unit}`; of a unit that starts with per, `whole` alone. The refusal names both
  ways, `{unit}` first: a unit typed in each phrase reads as "less ms time". `standing` looks for
  it: a letter, a figure or a hyphen beside it joins, and an apostrophe does too, so "s" is not
  found in "monados's"; the place of the word holds no unit. The two signs of micro, U+00B5 and
  U+03BC, look the same and are one there.
- **A figure is read whole:** "99.100" and "1,000" are one each, in the digits of any script. A
  phrase may type a figure of the measure or of the unit; a title, one of a name, of a condition or
  of a mark too.
- **It sees what the schema cannot:** a figure that nobody measured, in a phrase or in a title; a
  phrase without its unit; two things with one name, long, short or said, whatever the case and the
  spaces; a pair with more runs of one thing, and a series with more or fewer values than the marks;
  a claim of a series that is not there, or of more values at an end than half of those of a series;
  more than 40 characters; a zero with an exponent; digits or `ends` a hair over a whole number; a
  unit that starts with a figure of another script; a word with the long s of old print, ſ, which
  `(?i)` of Go takes for an s.
- **The words are written twice,** here and in the schema, which has no switch for the case and
  shares no file with Go. Nothing generates one from the other. `inWord` holds the letters and
  the hyphens that join, as the patterns of the schema do. Compared on 2026-12-25 with each
  character of Unicode before, inside and after a word, the two said the same. A pair of a title
  is read in the capitals of A to Z alone, as the schema writes it.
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

- `TestReadingSaysWhatIsListed`: each row of five lists, word for word. `sentences.jsonl` has each
  form of a sentence, each of its parts alone, and both refusals (ADRs 0114 and 0115: a condition is
  said in the words of the study, and in every form). `pieces.jsonl` has the first letters of a
  sentence, each end of a title and each place of a name in it (ADR 0118), each part of a foot, of an
  image and of a page, and their refusals. A name, a unit and a noun that end with a full stop have
  a row for each place where they end a sentence. In `verdicts.jsonl` those at 9.9, 10 and 10.1%
  confirm ADR 0110, those at 99.4, 99.5 and 100%, with the miss at 9.996%, ADR 0111, and those of
  the signed ice, its four months on 48 years, ADR 0112. Each limit has a row on both its sides, of
  a rise and of a fall. A `line` is a refusal whole, as a person reads it. `published.jsonl` has the
  856 results of monados, each different, that `monados/benchmarks/results/` held on 2026-12-25, and
  `drawn.jsonl` the 92 of the signed drawings that compare things: a change of how a number is
  written shows there. Their answers are those of the code before the review, and the fixes left
  each one as it was. The first of the two goes when a test reads the results where they are, piece
  10.
- `TestExactlyTenPercentHoldsAtEveryScale`: a thousand levels, each with one a tenth under it.
- Compared once with the signed reading, on 12,000 random results
  (`.ai-docs/reports/reviews/2026-12-25-implementation-result-verdict.md`): the same verdict and the
  same lead in each one that both judge. So on 7,850 random trends. Then with the rule written again
  in another language, from this page: 1,153 rows of the lists and 9,000 random results near the
  limits, the same words, the same levels and the same refusals
  (`.ai-docs/reports/reviews/2026-12-25-result-verdict/source/oracle.py`). The general test
  reads 8,000 others at each run ("The general test" of `.ai-docs/code/results/random.md`).

## Open points

- **Whose value is "written as 0" is not said:** the levels alone are looked at, and runs of 0.4, 5
  and 5 pass with no decimal. The sentence writes the runs of an outcome and of pairs alone, which
  are looked at. Who writes each run, piece 9, says which decimals the runs have.
- **Where nothing is claimed, two levels can look further apart than they are, or alike when they are
  not, and published results do it today:** the RAM of the kernel tables with a swap disk, 27.33 and
  27.59 MiB of one run each, is "27" and "28 MiB", 3.7% apart where 0.95% was measured; 28.5 and 28.46 s
  away from the network are 29 and 28; 49.41 and 48.9 of a disk are both 49. Of the 608 published
  comparisons that claim nothing, 43 are written one percent of the first level or more away from what
  was measured. Nothing false is claimed, and the reader sees a difference that is not there. Only what
  holds or is too little asks the levels for its difference. Left to piece 10, the published results,
  since one decimal more there changes published levels and signed drawings (the session
  `manager-sessioni-claude`, delegated by the user, 2026-12-25). To try first: where the reason is one
  run or runs that mix, one decimal more, up to those of the runs, while the written difference is that
  far from the measured one.
- **The sentence that stands with no foot, `SentenceAlone()`, does not say what its numbers are
  where nothing is judged:** of three runs against one it is "25 s with monados, 38 with NixOS
  default. Only one run of monados, so nothing is claimed.", and nobody says that 38 is the median
  of 3 runs. So it is of three things, one with no result. Over a foot the reader knows how many
  runs, "medians of 3 runs and of one", and an image says it too; where one of two has no result the
  foot says "2 runs" and not that its value is a median, as the signed page does not. **Piece 9, the
  first to use that sentence, is not done until each page without a foot says it;** the user
  confirms the words with the others before 1.0.0 (decided by the session `manager-sessioni-claude`,
  delegated by the user, 2026-12-26).
- **A unit that is a word keeps its small letter where a sentence starts,** "packets in the load: …",
  since the rule makes no exception. A phrase that starts with another word avoids it. With inches
  written "in", so does every phrase that starts with that word.
- **An image is as wide as its words:** the measure, the claim and the name of a thing are of any
  length up to that of the contract, and nothing here measures them. The design measured its lines at
  297 of the 304 px that it has. Who draws it, after the rules of the space, measures them again.
