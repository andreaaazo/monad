<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# internal/result

Reads a result that follows its contract, refuses by name each part that leaves it (ADR 0118),
and judges its differences by the rule of its study (ADRs 0110 and 0111). The contract is
`results/result.schema.json`, and `.ai-docs/code/results.md` says what it holds. The tests of the
reader are there too, in `results/`, since they read its cases; those of the verdict are here. No
program calls it yet: the sentences and the canvases come after, in this package.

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
| `number.go` | the arithmetic, in exact fractions, and how a number is written |
| `testdata/verdicts.jsonl`, `testdata/bases.json` | results in short, with what the reading says of each, and the whole results they are laid over |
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

## How a difference is judged

- **Only things and the claims of a trend are compared:** each thing after the first with the
  first, and the last values of each series claimed with its first ones. A pair has one group, its
  differences, the second thing less the first; an outcome has two, cut at the widest empty
  stretch; answers have no runs. The three have no verdict, and their `Lead` is -1; nor has a trend
  with no claims, whose `rule` may be left out.
- **An end of a series is as many of its values as `ends` says** (ADR 0112): one that is missing is
  passed over, and those between the ends are left out. The groups go two by two, the start and
  the end of each claim.
- **What `most` says is true or refused:** no other series, claimed or not, changes as much as the
  first, in the unit or in percent, whether its change holds or not. From a level that is none
  there is no percent, and the unit alone is asked.
- **The title of a trend speaks of `Verdicts[0]`, the node stands on `Lead`:** where the first claim
  does not hold and the next one does, they are two. The signed reading takes the title of the
  next, and so says of September what March did.
- **The rule is asked in one order:** a thing with no runs, one with a single run, runs that mix
  where the rule asks them apart, a difference under the least that the rule asks, then `holds`.
  Of a percent and a `least`, the larger is asked. A difference of nothing never holds.
- **`Lead` is the first verdict of the strongest kind there is:** holds, mixed, too little, one
  run, missing.
- **Fractions, never floats:** exactly 10% holds at every scale. The signed reading cut two groups
  of 12,000 random results by an error of its floats.
- **The claim is a share while it rounds under 100, from there the unit,** and of a measure in % it
  is points (ADR 0111). A unit of more than six letters leaves the claim, and stays in the table.
- **What is written stands on the side of the rule where it was measured,** for each limit that the
  rule asks, a percent or a `least`, in per cent, in points and in the unit: a miss never rounds to
  what is asked, "+9.9%", and what holds never falls under it. From 95.4 to 85.6% the levels are not
  95 and 86, nine points apart where a tenth is nine and a half. A share is held to its percent as
  it is said, since a tenth between two means that never end has no other way to be written. Points
  and the unit do not say it, so there the share of the two levels is held, in the decimals of the
  percent of the rule and one at least: from 94.4 to 84.6% the levels are not 94 and 85, where who
  subtracts finds 9.6%. The rule is of the true values, and who subtracts the two written ones and
  rounds to the decimals of the rule finds it: of 10, 9.96% as 10.0; of 12.5, 12.46% as 12.5
  (decided for the user by the session it delegated, `.ai-docs/topics/design/data.md`). Of 0.25,
  0.243% is 0.24, and is refused: from 659 to 660.648% the levels are not 659.0 and 660.6. At four
  decimals, the most there are, a whole percent has none. The decimals are never those of the share
  that was measured, which takes one more where the levels give it alone: good `digits` were refused
  for it at the very limit.
- **A share has one decimal more where the levels give that alone,** as near a half, with any of the
  decimals that they can take: 10, 11, 11 against 12, 12, 12, by the mean, is "+12.5%", from 10.67
  to 12.00, with the `digits` 2 that the refusal asks for. Who subtracts finds 12, and 13 is what it
  rounds to. The levels first take more decimals, if one of them gives it whole, whatever they show
  of a level, then fewer, as long as each level shows two figures or is exact: 395.10 and 345.72 are
  "−12%", where three decimals say "−12.5%". The figures are significant ones, which the zeros at
  the start are not: 0.92 shows two, and 0.9 for 0.923 one. So 7.637, 4.773 and 1.923 are 7.6, 4.8
  and 1.9, "−37%", and with 0.923 in place of the last they keep three decimals and "−37.5%". On the
  way up one figure is enough: 39.5, 26.67 and 0.667 are 39.5, 26.7 and 0.7, "−32%". Points say no
  share, so they look for no fewer. Where a whole one is found it stays whole, "+13%" from 8 to 9
  (decided for the user by the session it delegated, `.ai-docs/topics/design/data.md`).
- **The levels have the decimals of the least one:** none from ten, two under it, more under a
  tenth, so that two figures show, and never more than the runs have. Then one more where a level
  that no run holds would lose a figure, unless each share is whole without it and not with it, and
  the levels show their two figures: 21.25 and 16.25 are 21 and 16, "−24%". Then one more at a time,
  up to one past those of the runs, while they hide what was measured: a level that reads as none, a
  difference that who subtracts does not find, the two groups of an outcome that touch, a difference
  of a pair that reads as none. Past that, or with too few `digits` in the data, the refusal says
  how many to write. In a trend the runs are those of every series, since they stand on one scale,
  and the levels those of the claims, unlike the signed reading, which with `most` counts those of
  the other series too; one that claims nothing has no level, and its values stand for them.
- **Points ask for a decimal more too where whole levels make them more or fewer than they are,** by
  the share between the two: from 49.4 to 50.5% it is "+1.1 points", not two. That alone refuses
  nothing: with `digits` 0 it is two, which who subtracts finds, and where more decimals would hide
  something the levels go back to those that do not.
- **A refusal says what to write here too.** It shows the digits only where the data has them. Where
  none of those that can be asked would do, it asks for a smaller unit: 18 of 9,000 random times
  ended there, and each was judged, or told how many digits to write, a thousand times smaller. Of
  9,000 counts and 9,000 shares, which have no smaller unit, none did. An outcome that does not fall
  in two groups is sent to the kind `things`: its runs are measured, and nobody writes others. Of a
  false `most` it says to leave it out, since often no series changes most both in the unit and in
  percent, and then no order of the claims would pass.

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

- `TestReadingSaysWhatIsListed`: each row of three lists, word for word. In `verdicts.jsonl` those
  at 9.9, 10 and 10.1% confirm ADR 0110, those at 99.4, 99.5 and 100%, with the miss at 9.996%, ADR
  0111, and those of the signed ice, its four months on 48 years, ADR 0112. Each limit has a row on
  both its sides, of a rise and of a fall. A `line` is a refusal whole, as a person reads it.
  `published.jsonl` has the 856 results of monados, each different, that
  `monados/benchmarks/results/` held on 2026-12-25, and `drawn.jsonl` the 92 of the signed drawings
  that compare things: a change of how a number is written shows there. Their answers are those of
  the code before the review, and the fixes left each one as it was. The first of the two goes when
  a test reads the results where they are, piece 10.
- `TestExactlyTenPercentHoldsAtEveryScale`: a thousand levels, each with one a tenth under it.
- Compared once with the signed reading, on 12,000 random results
  (`.ai-docs/reports/reviews/2026-12-25-implementation-result-verdict.md`): the same verdict and the
  same lead in each one that both judge. So on 7,850 random trends. Then with the rule written again
  in another language, from this page: 1,153 rows of the lists and 9,000 random results near the
  limits, the same words, the same levels and the same refusals
  (`.ai-docs/reports/reviews/2026-12-25-result-verdict/source/oracle.py`). The general test
  reads 8,000 others at each run ("The general test" of `.ai-docs/code/results.md`).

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
(`.ai-docs/reports/reviews/2026-12-25-result-verdict/source/faults.py`). These pass every test:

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
  of two, since `thing` is asked for and is one.
- **That `kind` is asked for:** without it there is no kind to ask for anything.
- **The order of the checks,** but for a member absent before one unknown: no other case has two
  faults.
- **What a trend keeps of a series but for its name:** the tests of the verdict read the name of a
  group, and not whether its series is `code` or what is `said` of it. Who draws a trend reads them.
- **What changes nothing in the verdict:** which of two gaps as wide as each other an outcome is cut
  at, and whether its first or its last gap is looked at, since a group that holds a gap as wide as
  its cut is refused; where the cut starts when all the runs are one; fewer decimals than none,
  which write a whole number as none do; the decimals of a share from a level that is none, which
  nobody reads, and those of one that the levels give neither whole nor with a decimal, which is
  refused or asks for more either way; the verdicts of a kind that has none; a kind that `Read` has
  refused already.
- **What changes nothing:** a claimed name compared in any case, since the names of the series are
  told apart in any case already; a letter more among those that join a word or mark an exponent, the
  space that both names of a pair get, the room that a list is given before it is filled, what
  stands in place of a pair, of `{word}` or of an apostrophe as long as it joins or parts as they
  do, the step of the search of a unit, but for one that starts with a sign, and the empty
  `default` that the linter asks of a `switch`.

## Open points

- **"Passes" does not say what two equal values do:** the schema and `README.md` say that no value
  of one passes one of the other, and `Judge()` takes two that are equal as mixed: 10, 11, 12
  against 12, 13, 14 is "Not clear". Piece 7 makes the words say "reaches".
- **Whose value is "written as 0" is not said:** the levels alone are looked at, and runs of 0.4, 5
  and 5 pass with no decimal. Who writes each run, piece 7 or 9, says which decimals the runs have.
