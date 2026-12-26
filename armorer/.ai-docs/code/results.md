<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# results

The contract of a result: what a comparison, a trend, a row of a table and a canvas are given,
as a schema, with the cases it takes and refuses (ADRs 0110, 0116 and 0118). It holds the five
kinds, `things`, `outcomes`, `pairs`, `trend` and `answers`, with their words and titles. Its
reader is `internal/result/` (`.ai-docs/code/internal/result.md`), which no program calls yet.

Words used here: a *thing* is what is measured, as a system or a setting. A *run* is one
execution of a measurement. A *text* is a member that a person types in words. A *phrase* is a
text that a sentence takes in: `phrase`, and the three of `words`. A *pair* is the two words of a
title, `[more|less]`, of which the data chooses one. A *series* is one line of a trend, and a
*mark* is the place of its values, as a year. A trend *claims* that some of its series change from
one end to the other.

## Files

| File | What it holds |
| --- | --- |
| `result.schema.json` | the contract, written by hand |
| `schema_test.go` | holds the schema to its examples and to its cases, and has the helpers that edit a result |
| `text_test.go` | tries each word and each character that a text refuses, each pair of a title with each unit, a value of another type at each place, and that the examples hold every member and `README.md` every kind, word and pair |
| `agree_test.go`, `refusal_test.go` | hold the reader to the same examples and cases, and to the schema |
| `random_test.go` | makes results at random, and reads those of `testdata/found.jsonl` |
| `given_test.go` | reads a result apart from the reader, and says which rule it breaks of those that no schema can say |
| `truth_test.go`, `scan_test.go`, `levels_test.go` | the general test: what is true of a result, what a text says, and what its levels say |
| `testdata/examples.json` | whole results, which the schema takes |
| `testdata/refused.jsonl` | results that leave the contract |
| `testdata/taken.jsonl` | results that only look as if they did |
| `testdata/found.jsonl` | the results that a fault, real or planted, was seen on, whole, each with its fault |
| `testdata/titles.jsonl` | the titles that the user signed with the pages, each in a whole result of its unit |

## How it works

- **The dialect is draft-07,** as every schema of the project. Its patterns are read by the
  regular expressions of Go too, which do not look ahead and have no switch for the case: so a
  word is written `[Ff][Aa][Ss]…`, and what a text must not hold stands under `not`.
- **`definitions` holds each member once.** `line` is every text: one line, no space at its ends,
  no character that nobody sees, each accent joined to its letter. `judges` are the words that
  compare; `claims` are those and the words that count, "half", "all", "every" and "most". A
  phrase, a condition and the basis refuse `claims` (`filled` holds them). A measure, a name, a
  unit, a reason and the names of a run refuse `judges` alone: "All files, read" is an honest
  measure.
- **A word counts whole, and a letter or a hyphen beside it joins:** `faster-whisper`, "Thanos"
  and "Allée" pass, "the faster one" and "2×faster" do not. Neither JavaScript nor Go counts an
  accented letter as part of a word, so the pattern names those of Latin, Greek and Cyrillic, and
  the two hyphens of print. Beside a letter of any other script a word is still refused.
- **The patterns ask for whole characters of Unicode,** since the row of what nobody sees goes
  past U+FFFF. Tried on 2026-12-25: Ajv 8.20.0 takes the schema, and so do the JSON service of VS
  Code, which sets the flag `u`, and `jsonschema` of Python; Ajv 6.15.0, and Ajv 8 with
  `unicodeRegExp` off, refuse it whole. `README.md` says so to who writes a result. In Python a
  text may end with one line break, since its `$` stands before it.
- **No member stands beside a pattern that matches it:** for one record with both, Ajv 8 as it comes
  refuses the whole schema, and so `difference` has its `{unit}` in a branch of its own. A test
  holds it, since no test here runs JavaScript. With `strict: true` Ajv 8 refuses the schema, which
  leaves out a `type` where another rule has it.
- **The unit says what a higher value is,** and no member is added for it (ADR 0118): `time`, a
  unit of time; `rate`, a unit over or per one; any other is neither, "Seconds" and "MB/S"
  included, since a unit is read in its own letters. The conditions at the top of the schema hang
  three things on it: the pairs of a title, the two words with their ways in `words`, and the
  words of time and of speed (`lasting`, `speeds`) in a phrase and in a title that holds. Without
  it "a longer time" could be said of the faster system.
- **A title compares once, in its pair.** Its `not` finds a comparing word anywhere but right
  after a bracket or a bar. "Than" may follow the pair: "[more|less] than". Extremes, as "best",
  stand in no title, since a pair of three things says nothing of the third.
- **One thing is compared with nothing,** so an outcome and a result of one thing have the title
  `unclear` alone: a title that `holds` would never be said. One whose other things are `missing`
  keeps both, since who writes the title does not know yet how the measurement ends. A trend
  compares its two ends, so one series is enough, but only what it claims: with no `claims` it has
  `unclear` alone. Each signed title of a trend that holds stands in a result that claims.
- **A claim of a trend asks for runs apart,** since a trend holds when no value of its start mixes
  with those of its end (ADR 0112), and a `least` is asked beside that, never in its place. A title
  that holds says "most" only where `most` is true: no other member says what the word claims. And
  `most` asks for two series, since one is compared with no other.
- **A series is a thing with a value for each mark:** its `name`, `said` and `code` are those of a
  thing. It has no `short` and no `missing`: a value that is missing is null, and one at least is
  not. A mark takes no word that compares, as a name; it may stand twice, for two values of one
  day.
- **`source` alone may compare,** since it cites the title of another's work.
- **A trend may have a `least`,** as ADR 0112 says and the signed reading does, between the two ends
  of a series. What a limit between two dates never judges is two things (ADR 0119).
- **The places of a phrase:** `{word}` once, `{unit}` in `difference` alone, and no other brace or
  bracket. A text that a sentence takes as it is has none (`filled`), nor has `unclear`: a pair
  moved there from `holds` would be printed with its brackets.
  With `%` as the unit, `difference` has its `{unit}`, which the reading fills with points, and
  none of the three holds `shares`. `when` is no phrase: it is a condition, and follows its rules.
- **A text that ends a sentence has no full stop** (`unstopped`): the basis, a reason, and the `long`
  of a condition and of `when`. The sentence has its own, and would print two. A name may end with
  one, as "Acme Inc.", and so may what a cover shows alone. A question mark and "…" pass.
- **A rule on `words` is written once for its three phrases,** with `patternProperties`.
- **What a thing is called is written once,** in `name`, `short`, `said` and `code`, and so are
  its `runs`: the three records of a thing point there. `thing` has runs or a reason, `measured`
  has runs, `answered` has an answer.
- **`kind` stands twice,** at the top and in the record of its kind. The one at the top gives an
  editor its list. The top has no `additionalProperties`: each kind closes its own record.
- **A result cannot name its schema:** the record is closed, `$schema` too. A person maps the
  file in the settings of the editor.
- The validator is the one of the tokens, in tests alone (`.ai-docs/code/tokens/tests.md`).

## A case

Each line of `refused.jsonl` and of `taken.jsonl` is one edit away from an example, so that
what it proves is that edit alone.

| Member | What it is |
| --- | --- |
| `name` | what the case is, once in its list |
| `of` | the example it starts from |
| `at`, `to` | the place that changes, and its new value. With no `to`, the member is taken away |
| `with` | other places that must change with it, when the example would be refused for them |
| `want` | in `refused.jsonl`: the name of the refusal that the reader gives |
| `field` | the place that the refusal names, when it is not `at` |
| `alone` | the reader alone refuses it: the schema takes it, and the test wants that too |

- **To add a rule:** a case just past its edge in `refused.jsonl`, and one just inside in
  `taken.jsonl`.
- **To add a word** that a text refuses: the lists of the schema, of `words.go`, of
  `README.md` and of `text_test.go`. The test has seven, each with the unit it is tried with and
  the places that refuse it, and tries each word in each text: at both ends, in capitals and in
  brackets. `TestALetterBesideAWordJoinsIt` holds what joins a word, once for each pattern: a new
  pattern gets a line there.
- **To add a pair:** a row of the table of `README.md`, `turned` in `words.go`, and the schema,
  which has it twice: among the pairs, and in the condition of the units that do not take it.
  `TestReadmeListsThePairsThatATitleTakes` tries each pair both ways round with a unit of each
  sort. A pair enters with the study that asks for it (ADR 0118).
- **To add a signed title:** a whole result in `titles.jsonl`, and the number in
  `TestContractTakesEverySignedTitle`.
- **To add a member:** an example holds it, or `TestExamplesHoldEachMemberOfTheContract` fails.
  Then every test that walks the examples reads it: absent, of another type. A text goes into
  the example `memory`, where the words are tried, and its place into the list of
  `TestEachTextRefusesTheWordsThatTheDataSays`.
- The `least` of the example `clock` is made up: no study of monados sets one between two systems,
  and its 5 s are a limit between two dates (ADR 0119). The example `ice` is a sample of the
  signed trend, one year of six from 1981 to 2023, with the December that nobody measured. Its
  claim, that September changes most, holds with both series on the 48 years too, and on a sample
  of the same step from any other year. Its `ends` are 3 in place of 10; its `better`, its `basis`,
  its condition and its title that is not clear were written for it, `better` for the pair worse
  and better alone. An example claims only what the signed reading finds in it.
- `says` is a part of what the refusal tells to write.
- `alone` marks what draft-07 cannot say: two names that are one, a number of more than 40
  characters, a zero written with an exponent, digits or `ends` a hair over a whole number, a unit
  that starts with a figure of another script, a word with the long s of old print, ſ, which Go
  takes for an s, and the six rules between members: a figure of a phrase or of a title that nobody
  measured, a phrase that leaves its unit out, a pair with more runs of one thing than of the other,
  a series with more or fewer values than the marks, a claim of a series that is not there, and one
  of more values at an end than half of those of a series. `apartRules` of `agree_test.go` names
  those six, and one that nothing needs fails.
- **To add a kind:** its record in the schema, in `oneOf` and in the list of `kind`; its shape in
  `contract.go`; an example, and its texts in `TestEachTextRefusesTheWordsThatTheDataSays`; in
  `refused.jsonl`, one case for each member of another kind, for each member that its things do not
  hold, for a figure in its phrase and in its title, and for its `kind` changed to another. The value
  of such a member is one that its own kind takes, and the rest of the thing is whole: else the case
  is refused for another reason, and the schema can let the member in unseen. A rule
  that the schema and the reader both lose for that kind is seen by those alone. Then the number in
  `TestSchemaTakesAnExampleOfEachKindAndNothingMore`, `README.md` and the changelog.

## Random results

`random_test.go` turns 96 bytes into a result: each choice takes one. `FuzzSchemaAndReaderAgree`
gives 8,000 of them to the schema and to the reader, and wants both to take each one or both to
refuse it. Nearly half are taken.

The reader refuses more, by the rules that draft-07 cannot say. `breaks()` of `given_test.go` works
out five of them again, from the result alone: a name that nobody can tell from another, a phrase
that leaves its unit out, a pair with a run too many, a series with a value too few, a claim of what
is not there. The reader must refuse a result that breaks one, and no other that the schema takes.
No random result breaks the other rules of the reader alone, listed under "A case": one that does
enters `found.jsonl` only with its rule in `breaks()`.

- **They change at each run,** so that each run looks where none did. The design had chosen the
  same 8,000 for ever, since a red that comes and goes is worse than a fault found later; the user's
  delegate asked for others at each run on 2026-12-25, on two conditions, the next two points.
- **A red says what to do:** the result, the line that does all of them again, `RESULTS_START=<n> go
  test -run '^<the test>$' ./results`, and to try it on main, since the fault may be older than the
  change under test. The start is good for one version of `random_test.go`: a choice more there
  changes every result. The line is written as the test starts too: a fault that never ends stops it
  at the time limit, where nothing else is said.
- **What was found is tried for ever.** The fix of a fault adds the result that showed it to
  `testdata/found.jsonl`, whole, with a `name` that says what was wrong. Those there today come from
  faults planted by hand, most of them ones that 8,000 results meet fewer than ten times: each was
  seen to stop the fault it is named after.
- **To look for longer,** by hand and never in a check: `go test -run '^$'
  -fuzz=FuzzSchemaAndReaderAgree -fuzztime=10m ./results`, which changes bytes as it learns, or the
  same test again and again with `-count=1`, or Go answers from its cache. What `-fuzz` finds it
  leaves in `testdata/fuzz/`, as bytes that mean another result at the next change of the generator:
  the result goes to `found.jsonl`, and the file away.
- **To add a rule, a word or a kind,** the generator types it, right and wrong: what it never types
  is never tried. The test fails when no result reaches one of the kinds, or breaks one of those
  five rules.
- It takes about a second, and the general test another.

## The general test

`FuzzEveryWordIsTrue` gives the random results to `Judge()`, and reads what comes back as a person
with the numbers at hand would. It works out each level, each difference and each verdict by itself,
with whole fractions, and never asks the reading what is true. `TestEveryWordIsTrueOfWhatWasFound`
does the same on `testdata/found.jsonl`. Three rules have no source but the code and its doc,
and the test has them by the same steps: the order in which a verdict leads, the digits of a share,
and how far under the percent of the rule two written levels may read, half of the last decimal of
that percent, and of one decimal at least unless the levels have four; where a share is said, half
of one per cent.

| It reads | It wants |
| --- | --- |
| each verdict (`truth_test.go`) | the reason, the sign and the one that leads to be those of the runs; "most" said only where no other series changes as much, in the unit or in per cent |
| each claim and each short form (`scan_test.go`) | every character understood from the left: the sign, a number that rounds to the measured one, the unit in its own letters; a share where there is one that rounds under 100%, on its side of what the rule asks; what is too little told as the larger of the two that the rule asks, and less than it as it is said too |
| the levels (`levels_test.go`) | each to stand for the runs of the thing that it names; with each number of decimals from none to four, or to one more than the runs have: who rounds the two levels and subtracts them finds what is said, on its side of the rule; nothing measured is written as none; the two groups of an outcome stay apart |
| the decimals that nobody asked for | to say what one of those numbers says, to be one more than those of the runs at most, and to give each share whole where that many can, by the rule of "A share has one decimal more" in `.ai-docs/code/internal/result.md`, which the test works out by itself |
| each refusal | to be right: no two groups, another series that changes as much, or decimals that do not say what is read with others: those typed, or one more than the runs have; and to have a way out: the test writes the digits that it asks for, or leaves them out and takes a smaller unit, and wants a verdict |

- **What it does not read yet:** the title, the words, the phrase, the measure, the conditions and
  the names, which no verdict says. Pieces 7 to 9, which say them, add how to read each.
- **It fails when no random result reaches** a kind, one of the five verdicts or of the three
  refusals of `Judge()`, or a share that needs its decimal.
- **To add a sort of text,** write what a person reads in it: a rule copied from the code is wrong
  with it.

## What no test holds

Each value of the schema was changed alone, 584 faults made from the schema itself: taken out,
a step narrower and wider, and one value, member or bound more. So were the words and the titles,
with the reader beside them, 1,131 faults more; the three kinds after `things`, in one place and in
the schema and the reader together; and the trend, with each rule of the contract lifted from each
of the five kinds. Each has its `source/faults.py` in `.ai-docs/reports/reviews/`, in
`2026-12-25-implementation-result-contract`, `-words`, `-kinds` and `-trend`. That of
`2026-12-25-result-trend` runs all of the trend again, and cuts each loop short, to its first item,
to its first two and to its last. These pass every test:

- **The words of a title and of a description.** `TestEveryPartOfTheContractIsDescribed` holds
  that each stands, and the review reads what it says. So for the section "A result as data"
  of `README.md` and the entry of the changelog, but for the kinds they name, the lists of
  words and of units, and the pairs of a title. The numbers they repeat are words too: three
  things, four series, two marks, three values at an end, 40 characters, 1e-12 and 1e15. That a
  program needs the flag `u` is one of those sentences: no test runs JavaScript.
- **Which record a member stands in.** `TestExamplesHoldEachMemberOfTheContract` compares the last
  name alone: `short` of a condition stands for `short` of a thing.
- **What repeats another rule:** `type` beside a `not`, which already refuses every value that is
  no text, and in the record of a kind, since the top has it; `kind` at the top, and in the
  `required` of its record; the bracket after a word, in the `not` of a title, where the end of
  the pattern finds it too.

The random results alone, with no listed case beside them, were tried on faults of the reading too
(`.ai-docs/reports/reviews/2026-12-25-implementation-random-results/source/faults.py`). They miss
what follows. The listed cases of `internal/result/testdata/` see each of these that changes what is
read, but no list sees what nobody thought of, as a percent over 100 before a review planted it.

- **What the generator never writes:** more than four values at an end, a group of more than ten
  runs, runs of more than five decimals or with an exponent, a percent of three decimals.
- **How many decimals a level has,** past those that its differences need, and the other names of a
  thing: no verdict writes them. The sentence, piece 7, is the first.
- **The words of a refusal,** but for the digits that it asks for: the way out that it gives is
  always tried.
- **The space before a unit,** which may break a line or not, and a number under none.
- **The rules that the reader has alone,** past the five of `breaks()`.
- **Which refusal comes first,** and a member that is absent or of another type: a random result is
  whole, but for one member at times.
- **"Most", where another series ties in per cent alone:** no random trend has two such series.

## The lines of each piece

The contract comes in thirteen pull requests: the ten of
`.ai-docs/reports/designs/2026-12-24-result-contract-2.md`, "Plan", with 4b, the trend, 5b, its
verdict, and 6b, the general test. A reader with an empty context found what their drafts leave out,
each planted again. Who writes a piece takes its line, and then the line goes. The four drafts that
are left are in the design.

| With | It takes |
| --- | --- |
| 7, 8, 9 | each brings to `given`, in `given_test.go`, the members that its texts read, as they stand in the draft of 6: `Title`, the rest of `Words`, `Each`, `Basis`, `Better`, `Measure`, `Phrase` and `Conditions`; and adds its names to `seen()` by hand, since the list there has grown |
| 7, the sentence | its hunk of `answersOf` in `says_test.go` by hand: a refusal answers with its `line` too. the constants `slower` and `fewer`, which their first caller brings, and so what the verdict has and nobody read: `figure()`, `amount()`, `pointed()`, and `by` and `left` of a `Verdict`, what the rule asks and the unit that left the claim. `noPlus` is `plus` now, in 8 and 9 too. `count()` for the pairs alone: its other branches and `even()` come with 8, their first caller. The comment of the package adds that it writes. A trend has its verdict, and no draft from here on names one: it is refused by name, with a case, or it would be told as two things, and the foot of one that claims nothing would find no group and stop the program. Its words and its drawing stay with the increment 7 of the foundations, which takes the title of `Verdicts[0]` and puts the node on `Lead`. It decides whether a mean of whole runs is refused where whole levels would do: the first of the open points. And it corrects the words on two equal values, about three lines: "passes" is "reaches", in `rule/apart` of the schema and in `README.md`, since its "No run of one is as fast" says the same |
| 8 | what waits for the next one is named in the text of the pull request: `Piece.Zero`. It refuses a trend by name, as 7. Its hunks of `random_test.go` by hand: its `title()`, `pair()` and `titled()`, which name the things and choose words that go with the unit, take the place of the `title()` that stands there |
| 9, the canvases | `number` and `share` of a `Verdict`, the claim with no sign and whether it is a share. A trend is refused by name, as in 7. The constant `wordPlace` and `holds()`, a word looked for in any case, which their first caller brings. Five of its signed answers, the rows 4, 33, 40, 41 and 44, copy the words of a refusal that changed since: "write {unit} after {word} in difference, or the unit in it as a word". One more, a cover that is refused for its decimals, says "digits that do not write the difference that holds", which is "digits that hide what was measured" now |
| 10, the published results | the register of monados in the rows of `results/` in `CLAUDE.md`, `AGENTS.md` and the overview. A refusal says the measure only once the types are read, so who calls the reader adds which result of the file it was. Its test reads the results where they are, so `internal/result/testdata/published.jsonl`, a photo of them, goes |
| the random results of the sentence, a pull request of its own after 7 | first the open point "A thousand times smaller is not always enough", or the long run of seeds that it asks for finds that red |
| each | the test that confirms ADRs 0110, 0111, 0114, 0115, 0116, 0118 and 0119, named here or in the doc of its path. In the ADR only the `Details:` line changes, to send there: its "Confirmation" stays as it was signed (`.ai-docs/README.md`, "Order") |

## Open points

- **A thousand times smaller is not always enough.** Two means 9.99999997% apart, with a rule of 10%,
  are refused with "write the runs in a smaller unit". Nothing false is said, but no four decimals of
  a unit a thousand times smaller tell them from 10%, and `obeys()` finds no way out. A million times
  smaller does, with two. It was red before the fix of the limits too, and came once in 2,400 runs of
  8,000 results. With the `random_test.go` of that fix, `RESULTS_START=1728283090850475170` does it
  again. The likely cure: `obeyed()` tries a unit a million times smaller too. To close before the
  random results of the sentence.
- **For piece 7 to decide: a mean of whole runs can be refused where whole levels would do.** The
  means of 10, 10, 10, 11 and 12, 12, 12, 13 are 10.25 and 12.25: one decimal is not enough to say
  "+20%", and the refusal asks for two, though 10 and 12 say it too. Nothing false is said, and the
  way out is good. The general test met it twice in 184,000 results.
- **That the first series claimed changes most is seen by the verdict alone:** a trend that says it
  falsely, with `most`, is read, and `Judge()` refuses it. All that is written or drawn passes
  through there. That its marks stand in order no check can say, since they are words: a person
  reads them.
- **No member says that a trend leaves zero,** which `.ai-docs/topics/design/data.md` lets it do in
  words: `README.md` and the schema say "from zero", as the signed drawings do. The drawing of a
  trend adds one or drops the exception.
- **Which series the title of a trend names is not read:** it speaks of the first one claimed. The
  words of a trend read it, as piece 8 reads the title of two things.
- **What a title names is not read yet:** "monados is [faster|slower] than Debian" passes over a
  difference of anything. The sentence, piece 8, refuses a title about a thing that the difference
  is not of: before the pair only that thing, after it only the first one. So a title that starts
  with its pair can name the first thing alone, as "[More|Less] time goes by with Debian". In
  `taken.jsonl` the title in capitals names its thing before the pair for this reason.
- **A verb can turn the two words round:** "monados saves [more|less] time" says the contrary of the
  runs, and no list sees it. `README.md` asks to read a title with each of its words.
- **A time per time counts as a rate,** as `min per month` of silence, where a higher value is not
  faster. No published result has one, and `README.md` sends it to a share, in %.
- **A letter can touch a place:** `{word}{unit}` reads "lessms". Piece 9 is the first to show it.
- The words `half`, `all`, `every` and `most` pass in a name, as "the most used": a person reads it.
