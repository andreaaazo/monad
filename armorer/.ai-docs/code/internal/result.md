<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# internal/result

Reads a result that follows its contract, and refuses by name each part that leaves it
(ADR 0118). The contract is `results/result.schema.json`, and `.ai-docs/code/results.md` says
what it holds. Its tests are there too, in `results/`, since they read its cases. No program
calls it yet: the verdict, the sentences and the canvases come after, in this package.

## Files

| File | What it gives |
| --- | --- |
| `contract.go` | `Result` and its parts, and the shape of each kind: the members it asks for and takes, what its things hold, and how many they are |
| `read.go` | `Read(content)`, the numbers as they are written, and the checks of the things and of the rule |
| `trend.go` | what only a trend has: its marks, a value of each series for each, what it claims, and values enough for it |
| `words.go` | what a text may not hold: the words that compare or count, and the characters that nobody sees; what a title and the words of a canvas hold, by the unit |
| `refusal.go` | `RefusalError` and the name of each refusal, `ErrAbsent` to `ErrUnnamed` |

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
- **The words are checked in one order:** the unit, the texts that nothing fills, the title,
  the figures of the phrases and of the title, the words that compare or count, then the words of
  a canvas (their verb and forms, the two words with their ways, the places, the unit), and last
  the words of time and of speed.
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

## What no test holds

Each value, condition and message was changed alone, 450 faults made from the code itself
(`.ai-docs/reports/reviews/2026-12-25-implementation-result-reader/source/faults.py`), and then
the lines of the title and of the words, with their schema
(`.ai-docs/reports/reviews/2026-12-25-implementation-result-words/source/faults.py`), and those of
the three kinds after `things`, some with the schema changed the same way
(`.ai-docs/reports/reviews/2026-12-25-implementation-result-kinds/source/faults.py`), and those of
the trend, each loop cut short too
(`.ai-docs/reports/reviews/2026-12-25-result-trend/source/faults.py`). These pass every test:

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
- **What changes nothing:** a claimed name compared in any case, since the names of the series are
  told apart in any case already; a letter more among those that join a word or mark an exponent, the
  space that both names of a pair get, the room that a list is given before it is filled, what
  stands in place of a pair, of `{word}` or of an apostrophe as long as it joins or parts as they
  do, the step of the search of a unit, but for one that starts with a sign, and the empty
  `default` that the linter asks of a `switch`.
