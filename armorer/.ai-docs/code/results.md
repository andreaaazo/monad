<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# results

The contract of a result: what a comparison, a trend, a row of a table and a canvas are given, as a
schema, with the cases it takes and refuses (ADRs 0110, 0116, 0118 and 0152), and the register of what
the results of monados do not say of themselves. It holds the five kinds, `things`, `outcomes`, `pairs`,
`trend` and `answers`, with their words and titles. Its reader is `internal/result/`
(`.ai-docs/code/internal/result.md`), which no program calls yet.

Its parts: `.ai-docs/code/results/random.md` has the random results and the general test, and
`.ai-docs/code/results/unheld.md` what no test holds.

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
| `false_test.go` | gives the general test false sentences, titles, feet, images, slides, sheets and covers, which it must see |
| `given_test.go` | reads a result apart from the reader, and says which rule it breaks of those that no schema can say |
| `truth_test.go`, `scan_test.go`, `levels_test.go`, `page_test.go`, `title_test.go`, `canvas_test.go`, `slide_test.go` | the general test: what is true of a result, what a text says, what its levels say, and what the sentence of a page, its title, its foot, an image, and a slide, a sheet or a cover say |
| `testdata/examples.json` | whole results, which the schema takes |
| `testdata/refused.jsonl` | results that leave the contract |
| `testdata/taken.jsonl` | results that only look as if they did |
| `testdata/found.jsonl` | the results that a fault, real or planted, was seen on, whole, each with its fault |
| `testdata/titles.jsonl` | the titles that the user signed with the pages, each in a whole result of its unit |
| `monados.json`, `monados.schema.json` | the register of monados and its schema, written by hand: the rule, the statistic and the systems of every study, the conditions of each table, the words and the phrase of each measure |
| `monados_test.go` | lays the register over the results of monados, and holds what comes out to the contract |
| `testdata/monados/<study>.jsonl` | the newest entry of each of the six studies on 2026-12-29, as `monados/benchmarks/results/` holds it |
| `testdata/monados/says.json` | 72 of their pieces, whole, each read against the documents of monados |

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
- **Nothing around the pair of a title turns it round** (ADR 0152). `denies` holds the words that deny
  or multiply, and those of an amount, as "a third" and "percent". `holds` refuses them, with `phrase`
  and the three phrases of `words`; `unclear` has no pair. "Without" is no word of that list, since a
  signed title has it: before the pair a comma closes it, which the schema writes as "without" with no
  comma up to the bracket; a comma that "or" or "and" follows closes nothing. That it names no thing of
  the result only the reader sees. "Rather than"
  stands in the list since "than" alone may follow the pair. A hyphen joins a word to the one beside
  it, so "no-cache" passes; "ten-times" and "two-thirds" have a rule of their own. A thing that a title
  compares with before its two words, as after "unlike", is refused by `Title()` alone.
- **A phrase names no thing,** which only the reader sees, since the reading says the names. The schema
  refuses its two spaces (`spaced`) and its full stop (`unstopped`), as the sentence goes on after it.
- **A number of times is no unit:** times, x, × and a word that ends in fold or in "-times", since a
  canvas would say "3 times more" of what doubled.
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
- **The places of a phrase:** it starts with `{word}` and a space, so nothing stands before the word of the
  data (ADR 0152); `{word}` once, `{unit}` in `difference` alone, between two spaces or
  at the end, since "{word}{unit}" was printed "lessms"; and no other brace or bracket. A text that a
  sentence takes as it is has none (`filled`), nor has `unclear`: a pair moved there from `holds` would
  be printed with its brackets.
  With `%` as the unit, `difference` has its `{unit}`, which the reading fills with points, and
  none of the three holds `shares`. `when` is no phrase: it is a condition, and follows its rules.
- **A text that ends a sentence has no full stop** (`unstopped`): the basis, a reason, and the `long`
  of a condition and of `when`. The sentence has its own, and would print two. A name may end with
  one, as "Acme Inc.", and so may what a cover shows alone: the reading then writes no other. A
  question mark and "…" pass.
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
  `README.md` and of `text_test.go`. The test has sixteen, each with the unit it is tried with and
  the places that refuse it, and tries each word in each text: at both ends, in capitals and in
  brackets, and with a space that does not break. `TestALetterBesideAWordJoinsIt` holds what joins a word, once for each pattern: a new
  pattern gets a line there. A word that denies a title joins `denies` and `denying` the same way, and
  its false title is a case of `refused.jsonl`.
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
  takes for an s, and the rules between members: a thing named in a phrase, or without which a title says
  that something is done, and six more: a figure of a phrase or of a title that nobody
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

## The register of monados

- **What an entry says, the register never repeats:** an entry has the measure, the unit, which way is
  better and every run of every system. The register has the rest, once for all: a result of the contract
  is an entry with the register over it (`publishedResults()`), and nothing else writes one yet.
- **The rule is one for every study,** runs apart and 10%, and the `least` of an entry never enters it:
  it says when a result moved between two dates (ADR 0119). `TestPublishedResultsFollowTheContract`
  counts each verdict, and one more or one less is red: so the clock an hour ahead, 5.23 s against 0.33,
  holds, where its limit of 5 s would hide it.
- **The first system that an entry has is what the others are compared with,** in the order of `things`.
- **What a study measured apart is left out, by `aside`:** the disks of a server have "One NVMe" or "One
  HDD" beside the two systems of a table, a disk alone and not in that server, of which the study takes a
  share and claims nothing. Left in, it had the first difference that holds, so that most images of those
  four tables spoke of the disk and not of monados, and the conditions of the server were said of it. In
  the table "One NVMe" it is what monados is compared with, and stays.
- **A measure can have a condition of its own, by `limits`,** where its document names one that the table
  does not have: "with the memory still free", and that the cache of a disk is emptied in no time there,
  which makes the synced writes look better than on a real one.
- **A phrase names what its measure names:** the page of the wait on data that shrinks said it of any
  data, 102 µs against 289, where that of data that does not shrink is 264 against 297. "A third" it
  cannot say (ADR 0152).
- **Words stand for two systems with runs enough:** no canvas says three, and none says one run of each.
  A measure with words that no result asks for, and a result that lacks them, are both red
  (`TestRegisterHasTheWordsOfEachResultAndNoMore`).
- **Each piece is told apart by its conditions,** in their long form and in their short one: the disks
  have one measure in ten tables (`TestPublishedResultsAreToldApart`).
- **Each table and each measure has a piece in `says.json`** on each of the media that write it, slide,
  cover and page, whole, read against the documents of monados: a word that changes in the register is
  red until its piece is read again (`TestEachTableAndEachMeasureHasAListedPiece`).
- **The entries are copies with a date, and not the files of monados:** a robot adds an entry there with
  a pull request of its own, and a new measure would turn that one red for want of words here. To take
  the newest ones: the last line of each file of `monados/benchmarks/results/` over its copy, then the
  counts, `says.json` read again piece by piece, and the words that the test asks for. A new table asks
  for its conditions, a new system for its name, or for a place in `aside`.
- A refusal says the measure only once the types are read, so who calls the reader adds which result of
  the file it was, as the test does.

## The lines of each piece

The contract comes in sixteen pull requests: the ten of
`.ai-docs/reports/designs/2026-12-24-result-contract-2.md`, "Plan", with 4b, the trend, 5b, its
verdict, 6b, the general test, the fix of the limits, 7b, the random results of the sentence, and
the last, on "at once". A reader with an empty context found what their drafts leave out, each
planted again. Who writes a piece takes its line, and then the line goes. The draft that is left is in
the design.

| With | It takes |
| --- | --- |
| next, before 1.0.0 | the title that says "at once" of a value that is not written as none, refused with the word to use: "Open points" |
| before 1.0.0 | the choice between the closed list of a title and a title that the data puts together: "Open points" |
| each | the test that confirms ADRs 0110, 0111, 0114, 0115, 0116, 0118 and 0119, named here or in the doc of its path. all have it whole; 0119 has its own in `monados_test.go`. In the ADR only the `Details:` line changes, to send there: its "Confirmation" stays as it was signed (`.ai-docs/README.md`, "Order") |

## Open points

- **That the first series claimed changes most is seen by the verdict alone:** a trend that says it
  falsely, with `most`, is read, and `Judge()` refuses it. All that is written or drawn passes
  through there. That its marks stand in order no check can say, since they are words: a person
  reads them.
- **No member says that a trend leaves zero,** which `.ai-docs/topics/design/data.md` lets it do in
  words: `README.md` and the schema say "from zero", as the signed drawings do. The drawing of a
  trend adds one or drops the exception.
- **Which series the title of a trend names is not read:** it speaks of the first one claimed. The
  words of a trend read it, as `Title()` reads the title of two things.
- **A title that names the wrong thing is read by `Read()`, and refused by `Title()` alone:** which
  thing the difference is of is known only after `Judge()`. So a title that starts with its pair can
  name no thing: "[More|Less] time goes by with Debian" is refused where it is asked for, since the
  first thing stands there alone.
- **"At once" is said of any fall:** `[later|at once]` is a pair of a time, which a signed title says
  of 0 ms, and from 10 to 5 seconds the data writes "answers at once", which is false. No published
  result does. A piece of its own, before 1.0.0: `Title()` refuses it unless the
  level is written as none, and says which word to use (decided by the session
  `manager-sessioni-claude`, delegated by the user, 2026-12-26).
- **A title that names something the result does not hold passes,** as "beside Debian" where no thing
  is Debian: no list has every name. A person reads it.
- **An image does not say what one run is made of:** the waits by Wi-Fi are medians of 100 packets, of 40
  during an upload, of 20 connections and of 3 moves, kept as one number each, and their image says "one
  run each" under a measure whose name ends in "median". A page, a slide and a sheet say the `basis`; the
  first image that is drawn of one of these asks whether it must too, and then the register takes the
  `basis` of each.
- **Nor does any piece say that a run of the disks of a server reads the large file three times:** their
  document does, and the register has one phrase and one `basis` for a measure, whatever its study, while
  that of the other disks says nothing of the kind. "Medians of 3 runs each" is true, and says less than
  was done. The first study whose basis differs from another's of the same measure asks for a place by
  study.
- **A table that was measured again has nine runs, and monados judges it another way:** it takes the
  middle of its three differences, one not clear counted as none, where the contract looks at the nine
  runs together, as at any others. Of the 19 differences of the entry of 2026-12-26 with nine runs two
  held there and mix here, so of that entry the contract claimed less, and nothing more. The entries
  copied here have three runs each. The first one with nine that is drawn asks which of the two its page
  says.
- **A verb can turn the two words round:** "monados saves [more|less] time" says the contrary of the
  runs, and no list sees it. `README.md` asks to read a title with each of its words.
- **A name that the two words split is not found,** and `README.md` says not to write one: of "disko
  default with LUKS2" and "disko default", the title "disko default is [slower|faster] with LUKS2"
  passes, and gives to the one the difference of the other. A person reads it.
- **To decide before 1.0.0: whether a title is put together by the data.** The list of words that deny or
  multiply is English and closed (ADR 0152), and each reading of it found another way round it: today
  "far from", "by a factor of ten", "much" and "in every run" pass, and so do a thing after "before" or
  "next to", and one inside a list or at its end, "Without a cache, cargo, or a network" and "Without a
  network, a cache, or cargo", since the first comma closes it; `README.md` asks to read each title with
  its numbers in front. The review of the canvases found more, and what turns them round is the name of a
  thing and where it stands, never a word of the list. Of make, 39 s, and cargo, 25, these were printed,
  each the contrary of the data: "Compared with cargo, the image is built faster", "Unlike cargo, the
  image is built faster", "Before cargo, the image was built faster", "Without a network, or cargo, the
  image is built faster"; and on a cover, from a phrase typed by hand, "36% less time with make", "36%
  less time that make takes" and "36% less time to build without cargo"
  (`.ai-docs/reports/reviews/2026-12-26-result-canvas.md`, findings 1 and 3, closed since, all but
  "Before"). The other form has the thing that was measured in a field of its own, a verb of a short
  list, and the title written by the data, so nobody can deny or multiply. It could not say 38 of the 82
  honest titles tried, which begin with no thing, as "The battery of monados runs out [later|sooner]"; or
  29, if a complement may stand first (`source/two_ways.txt` of the report that ADR 0152 names). After
  1.0.0 it cannot be chosen without a major version, so the session `manager-sessioni-claude`, delegated
  by the user, asks for the decision before it (2026-12-26). To start it: `/progetta the title of a
  result put together by the data: the thing in a field of its own, a verb from a short list, the two
  words and a complement, against the closed list of ADR 0152; say what becomes of the 38 honest titles
  that begin with no thing, of trends, and of "Without AES in the processor"`.
- **A time per time counts as a rate,** as `min per month` of silence, where a higher value is not
  faster. No published result has one, and `README.md` sends it to a share, in %.
- **The noun of a run is read after "a",** "Each line is a run", "no run of one reaches a run of the
  other": one that starts with a vowel sound, as "attempt", would read "a attempt". No study has one:
  they say run, result, pass, year, step, value and login. The first that does mends the words, or says
  "each" and "any".
- The words `half`, `all`, `every` and `most` pass in a name, as "the most used": a person reads it.
