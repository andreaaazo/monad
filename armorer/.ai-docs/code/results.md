<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# results

The contract of a result: what a comparison, a trend, a row of a table and a canvas are given,
as a schema, with the cases it takes and refuses (ADRs 0110, 0116 and 0118). It arrives in
parts, by what a result can say. Today it holds the shape of a result of things. Its reader is
`internal/result/` (`.ai-docs/code/internal/result.md`), which no program calls yet.

Words used here: a *thing* is what is measured, as a system or a setting. A *run* is one
execution of a measurement. A *text* is a member that a person types in words.

## Files

| File | What it holds |
| --- | --- |
| `result.schema.json` | the contract, written by hand |
| `schema_test.go` | holds the schema to its examples and to its cases, and has the helpers that edit a result |
| `text_test.go` | tries each word and each character that a text refuses, a value of another type at each place, and that the examples hold every member and the docs every kind |
| `agree_test.go`, `refusal_test.go` | hold the reader to the same examples and cases, and to the schema |
| `testdata/examples.json` | whole results, which the schema takes |
| `testdata/refused.jsonl` | results that leave the contract |
| `testdata/taken.jsonl` | results that only look as if they did |

## How it works

- **The dialect is draft-07,** as every schema of the project. Its patterns are read by the
  regular expressions of Go too, which do not look ahead and have no switch for the case: so a
  word is written `[Ff][Aa][Ss]…`, and what a text must not hold stands under `not`.
- **`definitions` holds each member once.** `line` is every text: one line, no space at its
  ends, no character that nobody sees, each accent joined to its letter. `judges` are the words
  that compare; `claims` are those and the words that count, "half", "all", "every" and "most".
  A phrase, a condition and the basis refuse `claims`. A measure, a name, a unit, a reason and
  the names of a run refuse `judges` alone: "All files, read" is an honest measure.
- **A word counts whole, and a letter or a hyphen beside it joins:** `faster-whisper`, "Thanos"
  and "Allée" pass, "the faster one" and "2×faster" do not. Neither JavaScript nor Go counts an
  accented letter as part of a word, so the pattern names those of Latin, Greek and Cyrillic, and
  the two hyphens of print. Beside a letter of any other script a word is still refused.
- **The patterns ask for whole characters of Unicode,** since the row of what nobody sees goes
  past U+FFFF. Tried on 2026-12-25: Ajv 8.20.0 takes the schema, and so do the JSON service of VS
  Code, which sets the flag `u`, and `jsonschema` of Python; Ajv 6.15.0, and Ajv 8 with
  `unicodeRegExp` off, refuse it whole. `README.md` says so to who writes a result. In Python a
  text may end with one line break, since its `$` stands before it.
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
  `taken.jsonl`. A word that compares joins the list of `text_test.go`, which tries it in each
  text, in capitals, in brackets, and joined to other letters.
- **To add a member:** an example holds it, or `TestExamplesHoldEachMemberOfTheContract` fails.
  Then every test that walks the examples reads it: absent, of another type. A text goes into
  the example `memory`, where the words are tried, and its place into the list of
  `TestEachTextRefusesTheWordsThatTheDataSays`.
- The `least` of the example `clock` is made up: no study of monados sets one between two systems,
  and its 5 s are a limit between two dates (ADR 0119).
- `says` is a part of what the refusal tells to write.
- `alone` marks what draft-07 cannot say: two names that are one, a number of more than 40
  characters, a zero written with an exponent, a unit that starts with a figure of another script,
  a word with the long s of old print, ſ, which Go takes for an s.

## What no test holds

Each value of the schema was changed alone, 584 faults made from the schema itself: taken out,
a step narrower and wider, and one value, member or bound more
(`.ai-docs/reports/reviews/2026-12-25-implementation-result-contract/source/faults.py`). These
pass every test:

- **The words of a title and of a description.** `TestEveryPartOfTheContractIsDescribed` holds
  that each stands, and the review reads what it says. So for the section "A result as data" of
  `README.md` and the entry of the changelog, but for the kinds they name and the two lists of
  words. The numbers they repeat are words too: three things, 40 characters, 1e-12 and 1e15. That
  a program needs the flag `u` is one of those sentences: no test runs JavaScript.
- **Which record a member stands in.** `TestExamplesHoldEachMemberOfTheContract` compares the last
  name alone: `short` of a condition stands for `short` of a thing.
- **What repeats another rule:** `type` beside a `not`, which already refuses every value that is
  no text; `kind` at the top, and in the `required` of its record.

## The lines of each piece

The contract comes in ten pull requests
(`.ai-docs/reports/designs/2026-12-24-result-contract-2.md`, "Plan"). A reader with an empty
context found what their drafts leave out, each planted again. Who writes a piece takes its line,
and then the line goes. The drafts of 3 and 4 that stand on the reader of today are in
`.ai-docs/reports/reviews/2026-12-25-result-contract/source/`; the other six of the design apply
over them as they are.

| With | It takes |
| --- | --- |
| 3, the words | a line of the changelog for `title`, `words` and the phrases it refuses; the limit of `README.md` on a figure in a phrase goes. `TestEachTextRefusesTheWordsThatTheDataSays` leaves out `/title`, whose words have lists of their own, and `README.md` says so; `wrote`, of `agree_test.go`, takes the words that a refusal joins with a comma, as "slower, faster" |
| 4, the kinds | in the reader, what lets pass a result with no `rule` and one with no `each`, which no kind needed before: its draft has it. The five kinds after `kind` in `README.md` and in the changelog. The description of `most` says "refused when another changes more", and nothing in the ten refuses it: it says so only once the verdict of a trend does |
| 5, the verdicts | two rows of `verdicts.jsonl` with the levels of a pair: turned round, they pass every test until 7. One row for a trend, which the verdict refuses by name. The comment of the package adds that it judges |
| 7, the sentence | `count()` for the pairs alone: its other branches and `even()` come with 8, their first caller. The comment of the package adds that it writes |
| 6, 8 | what waits for the next one is named in the text of the pull request: the texts that `given` does not read yet, and `Piece.Zero` |
| 10, the published results | the register of monados in the rows of `results/` in `CLAUDE.md`, `AGENTS.md` and the overview. A refusal says the measure only once the types are read, so who calls the reader adds which result of the file it was |
| each | the test that confirms ADRs 0110, 0111, 0114, 0115, 0116, 0118 and 0119, named here or in the doc of its path. In the ADR only the `Details:` line changes, to send there: its "Confirmation" stays as it was signed (`.ai-docs/README.md`, "Order") |

## Open points

- A phrase may hold a figure, and a word of a time or of a speed that is not of its unit: "the
  time to read" with the unit `%`. The descriptions of `phrase` and of `unit` say more than the
  schema refuses. The words and the titles, which come after the reader, close it.
- The words `half`, `all`, `every` and `most` pass in a name: "the most used" can stand as one.
  A person reads the names.
