<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the trend of a result, 2026-12-25

- Skill: /implementa
- Commit: `feat(armorer): add the trend of a result`, on the branch `feat/add-the-trend-of-a-result`, over `5806dd23`, piece 4.
- Answers: increment 4b of `.ai-docs/reports/designs/2026-12-24-result-contract-2.md`, with the draft `source/4b-trend.diff` of `.ai-docs/reports/reviews/2026-12-25-result-words-and-kinds.md`.

Words used here: a *piece* is one of the pull requests of the plan. A *fault* is a small change made on purpose, to see whether a test fails. The *reader* is `internal/result`, which refuses a broken result by name. A *trend* holds *series*, each with a value for each *mark*, as a year; it *claims* that some of them change from one end to the other.

## Agreed

- Increment 4b adds the fifth and last kind, `trend`, with the one known defect of its draft: a mark took a word that compares.
- Level: full. The kind joins a published interface, so the door is one-way from 1.0.0. `manager-sessioni-claude` started the run, on the user's delegation.
- The limit is 1,000 changed lines to read, pure data and documents apart. **It has 559**: 221 of the schema, 283 of the reader, 55 of tests.

## Points

| # | Point | Files | Proof |
| --- | --- | --- | --- |
| 1 | Done. The trend in the schema, a closed record with those of a series, of a mark and of the claims | `results/result.schema.json` | the faults of the schema, `source/faults.txt` |
| 2 | Done. The same in the reader; a value for each mark and a claim of a series that is there, which the schema cannot write | `internal/result/{contract,read,trend,words}.go` | the faults of the reader, the same file |
| 3 | Done. The known defect: `full` and `mark` of a mark refuse the words that compare, in both | the same | "both, full of a mark may compare" and "both, mark of a mark may compare" are red in `TestEachTextRefusesTheWordsThatTheDataSays` |
| 4 | Done. An example with real values, 76 broken results, 19 that only look broken, the four signed titles of a trend | `results/testdata/` | `TestContractTakesEverySignedTitle` and the tests of the cases |
| 5 | Done. The five kinds in `README.md` and in the changelog | `README.md`, `CHANGELOG.md` | `TestDocsNameEachKindOfAResult` |
| 6 | Done. A number that a refusal shows is the one of the case | `results/agree_test.go` | `ends` shown with no decimals: red now, taken before |
| 7 | Done. A gap is read as no value, never as a zero | `results/refusal_test.go` | M5, below |
| 8 | Done. The docs of the paths; the row 4b leaves "The lines of each piece" | `.ai-docs/` | read |

**What differs from the draft, and why.**

- **A series goes through the rules of the things, not through a copy of them.** `all()` gives each series as a thing. So its name, its backquotes, a name that two have, the words that judge, the number of series and the figures that a title may type are the checks that were there. The draft wrote most of them a second time, and had left out the figures.
- **A series with no value at all is refused:** a list of nulls draws nothing. The draft took it.
- **A title that compares asks for `claims`.** A trend with none has `unclear` alone, as one thing has. This follows the answer of `manager-sessioni-claude` to M2 of piece 4, "refused, and so in every other kind where it happens, with a message that says what to write in its place". Every signed title of a trend that holds stands in a result that claims. A trend of one series may compare, since it compares its two ends.
- **A figure of a mark, or of the name of a series, may stand in a title,** as "Since 1979, …". The draft refused both.
- **`ends` is refused by its own words,** "write a whole number, 3 or more". Of 3.5 the draft said to write a whole number "from 0 to 4", the words of the digits. Its upper limit is that of every number, in the schema too, so one rule that only the reader kept is gone.
- **A claim that is not whole is refused as what it is:** no `ends` or no `series` is absent, where the draft read a count of 0; a series named twice is a name twice, which the draft took; an unknown one is answered with the names that are there.
- **Two descriptions promised what nothing does.** `most` said "refused when another changes more". It says now what it means, and that no check reads it. That a claimed series has twice as many values as `ends` is said the same way. The verdict of a trend, which none of the eleven pieces brings, will refuse both; `README.md` says so until then.
- **The example has real values:** 1984 to 1991 of the signed trend of the sea ice, with the December of 1987 that nobody measured. The draft had a gap made up in a month that was measured. Its `ends` are 3 in place of 10, so that eight years are enough; its `basis`, its condition and its title that is not clear were written for it.

Doors: one-way from 1.0.0, as the design says, with its way back by `oneOf`; until then two-way, and nothing outside reads it. The confirmation of the user is due before 1.0.0 on the closed rules of ADR 0118, on the title of one thing and, from this piece, on that of a trend with no claims (`.ai-docs/topics/design/data.md`, "Open points").

## Mutation trial

A subagent in its own copy. It was told what the script does, and to look for what such a script would not think of. **Six faults, six survived. All six are red now,** each planted again on the finished piece by `source/faults.py`.

| # | Fault | Now |
| --- | --- | --- |
| M1 | a series needs as many values as the first series, not as many as the marks | red: a case where the only series has one value less |
| M2 | a gap is taken at the first ten marks alone, in the reader | red: a trend of twelve marks with a gap at the eleventh. No list of the cases had more than nine values |
| M3 | a trend may have no `least`, in both | red: a trend whose ends lie a least apart. The signed reading asks `least` of the two ends of a series, so the code was right and the description, which seemed to forbid it, was not |
| M4 | an outcome takes a gap, in both, and loses the short name of its thing in the schema | red: a null among the runs of an outcome, one of a pair, a null for an answer; a thing of an outcome with a short name |
| M5 | a gap is read as a zero | red: `TestReaderKeepsAGapAsNoValue`. No test looked at the values of a trend after `Read` |
| M6 | a phrase may type the figure of a mark | red: a case for a mark, and one for the name of a series |

It also read the sentences of this change against the code:

| Sentence | Answer |
| --- | --- |
| "Two things of a trend are checked by nobody yet", and nobody checks the order of the marks either | the sentence was wrong: three, in `README.md`. A mark is words, so a person reads the order |
| "twice as many values" | mended: "at least twice" |
| the source "may hold any word", and one with an accent apart is refused | mended: "a word that compares may stand in it" |
| a title that is not clear is the only one "of one thing alone", and a trend of one series may compare | mended, in the description and in `README.md`: "`things` with one thing" |
| the names of a series "follow the rules of the names of things", and it has no `short` | mended: the description says so |
| "after them only the first", which the title of the example breaks | mended: "Where it compares two things" |
| "A limit between two dates is no such rule", of `least` | mended: it never judges two things, and in a trend `least` stands between the two ends of a series |
| two marks at least, which nothing said | `README.md` and the description say it |
| the title says "most" with `most` false | no check reads it: `README.md` says to write it only where `most` is true |
| "Only these are drawn", "it is said with \"for\"" | kept: they say what the signed drawings do, and nothing draws yet |

### The faults, seeded by script

`source/faults.py` takes the faults of one place from the scripts of pieces 3 and 4. Then it changes **two places together**, the schema and the reader in the same way, so that the two still agree. Three groups of these are new:

- each limit of a trend, one narrower and one wider;
- each rule that only a trend has, taken out;
- **each rule of the contract lifted from each of the five kinds, one kind at a time:** thirteen rules, 65 faults. This is the lesson of M1, M3 and M5 of piece 4.

Each run has a ceiling of 4 GB and of 120 s, two at a time. To run it again: `python3 -B -I faults.py <armorer> <an empty folder> <go> 5806dd23`.

`source/faults.txt` is one round on the finished piece: **614 faults, 454 seen, 98 that do not build, 62 not seen.** One of the 454 was tried again alone after that round, once a case held its message. Ten of the 614 are pairs of a fault that only the agreement of the two sees with one of the other side; all ten are seen. The 62:

- 17 descriptions of the schema, 13 names of the refusals and 11 pieces of what they tell to write, which the review reads;
- 14 rules lifted from a kind that has not what they judge: answers have no unit, no phrase, no rule and no title, pairs have no title and no rule, an outcome has one thing and no rule;
- five that repeat another rule: the `type` beside a `not`, twice, the `type` and the `kind` of the record of a trend, and `kind` no longer asked for in both;
- two of the reader that change nothing: the empty `default` that the lint asks for, and a precision of -2 where -1 says the same.

The rounds before it found two rules that no case held, now held: that "better" and "worse" follow `better` in the title of a trend, and that the number shown by a refusal of `ends` is the one written.

## Surface

None: nothing listens, runs with a privilege, trusts a key or keeps data.

## Rollout

- It takes effect at the merge, and changes nothing for anyone: no program calls the reader, and no file follows the schema yet.
- After it, from `armorer/`: `task test:unit`, green here.
- The signal to go back: that task red on the default branch.
- **The text of the pull request:** "The trend, the fifth and last kind of a result, in its schema and in its reader: values in the order of time or of load, one to four series, with a value for each mark or null where nobody measured one.

  A trend may claim that some of its series change from one end to the other. Then it has a phrase, a rule and a statistic, and its title may compare. With no claims, it takes the title that is not clear alone.

  Two things are checked by nobody yet, and `README.md` says so: that a claimed series has twice as many values as each end takes, and that the first one claimed is the one that changes most. The verdict of a trend, which has no pull request planned, will refuse both."

## Checks

- The fast checks: exit 0, with the strict lint, the formats, the licences and the generated files in line.
- The unit tests, `task test:unit`: green.
- Only CI shows: the tests of every module of the repository together.

## Verified

- **Go, Ajv 8.20.0 and Python agree** on 11,937 cases: the refused, the taken, and each member of each example with each wrong value. Ajv takes the schema as it comes and differs on none. Python differs on one, a unit that starts with a figure of another script, which it refuses as the reader does.
- **Each refusal was obeyed on the text that it refused,** until the reader took it. One was mended for it: a title that compares in a trend with no claims was told only to write `unclear`, and is told now that claims may be added too.
- **The drafts of pieces 5 to 10 stand on this piece.** With all six laid over it, one test fails, `TestReadingSaysWhatTheSignedOneSays`, on the five rows of piece 9 that `.ai-docs/code/results.md` already names.
- **The next two pieces do not fit in one pull request:** the draft of 5 has 920 lines to read and that of 6 has 953, 1,873 together. They can go in two pull requests with one review, as 3 and 4 did with 1,900.
- Tools: Go 1.27.5, golangci-lint and the formatters of `tools/checks`, Node 26.15.1 with Ajv 8.20.0, Python 3 with jsonschema 4.19.2, all from the machine.

Not verified:

- Validators in Java, .NET and Rust.
- How a person takes the messages. Nobody has written a trend by hand yet.

## Way back

`git revert` of the one commit. The schema and the reader go back to four kinds; nothing calls them.

## Independent critique

- Level: full, by the rule above. By the rule of that level the critics are those of `/revisiona`.
- Critic: none in this run.
- Trials: M1 to M6, above. Count M: 6 faults, 6 survived; all now caught. Ten sentences read against the code: nine mended the words, one is kept. Cost: 175,652 tokens, 9 minutes.

### Brief

Whole in `2026-12-25-implementation-result-trend/critique.md`.

### Reply

Whole in the same file.

### Verdicts

The two tables of the trial, above, are the verdicts of M: every row accepted, but for "Only these are drawn", with its reason there. The trial left M3 to decide; the signed reading answers it, `source/src/result.mjs` of `.ai-docs/reports/systems/2026-12-24-data-foundations-3/`, where the rule of a trend judges the two ends of each claimed series.

### Rebuttal

None.

### To decide

None. That a trend with no claims has no title that compares follows the answer to M2 of piece 4, and waits with it for the user, before 1.0.0.

## Sources

Read on 2026-12-25:

- The design and the review of pieces 3 and 4, with their `source/`; `CLAUDE.md`, `.ai-docs/principles.md`, the checklist, `.ai-docs/critique.md`; ADRs 0108, 0110, 0112, 0116 and 0118.
- The signed reading and its data, `.ai-docs/reports/systems/2026-12-24-data-foundations-3/source/src/`.
- No option of a dependency joins: nothing was read for one.
