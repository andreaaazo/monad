<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of three more kinds of a result, 2026-12-25

- Skill: /implementa
- Commit: `feat(armorer): add three more kinds of a result`, on the branch `feat/add-three-more-kinds-of-a-result`. It was written over `cf24566b`, piece 3, and then the two were moved over `68d898e4` of main, with no conflict: piece 3 is `af0f5f1a` now, with the same content.
- Answers: increment 4 of `.ai-docs/reports/designs/2026-12-24-result-contract-2.md`, but for the trend, with the draft `source/4-kinds.diff` of `.ai-docs/reports/reviews/2026-12-25-implementation-result-words.md`.

Words used here: a *piece* is one of the pull requests of the plan. A *fault* is a small change made on purpose, to see whether a test fails. The *reader* is `internal/result`, which refuses a broken result by name. A *kind* is what a result holds: `things`, `outcomes`, `pairs`, `answers`, and later `trend`.

## Agreed

- Increment 4 adds four kinds. **It is cut in two:** this piece has `outcomes`, `pairs` and `answers`; the trend is piece 4b, with its own file and its own schema. **The plan has eleven pieces now,** 1 to 10 with 4b after 4; the design is closed and is not written again. Decided by `manager-sessioni-claude` on the user's delegation, 2026-12-25.
- Level: full. Three kinds join a published interface, so the door is one-way from 1.0.0. The same session started the run, on the user's delegation.
- The limit is 1,000 changed lines to read, pure data and documents apart. **It has 725**: 374 of the schema, 140 of the reader, 211 of tests. The names of a thing, 60 lines that the schema loses in one place and gains in another, and the helpers of the words, which moved, are among them.

## Points

| # | Point | Files | Proof |
| --- | --- | --- | --- |
| 1 | Done. The three kinds in the schema, each a closed record | `results/result.schema.json` | the faults of the schema, `source/faults.txt` |
| 2 | Done. The same in the reader: a result with no `each`, with no `rule`, with its one thing in `thing`; as many runs of each thing of a pair, which the schema cannot write | `internal/result/{contract,read,words}.go` | the faults of the reader, the same file |
| 3 | Done. An example of each, 81 broken results, 15 that only look broken, the signed title of an outcome | `results/testdata/` | `TestContractTakesEverySignedTitle` and the tests of the cases |
| 4 | Done. The four kinds in `README.md` and in the changelog | `README.md`, `CHANGELOG.md` | `TestDocsNameEachKindOfAResult`: red before them |
| 5 | Done. A title that compares is refused where there is one thing | `results/result.schema.json`, `internal/result/words.go` | M2, below: three faults, red each |
| 6 | Done. The words that no text may hold are tried in the texts of every kind | `results/text_test.go` | M1 and M3, below |
| 7 | Done. The docs of the paths; the row 4 of "The lines of each piece" is now that of 4b | `.ai-docs/` | read |

**What differs from the draft, and why.**

- **What a thing is called is written once.** The draft wrote the name, the short name, the said name and the runs in three records, with the same rules, 56 lines each time. They are five definitions now, and the records point there.
- **A kind is a row of data in the reader too:** its members, what each of its things holds, how many things it has. The draft had the last two in the conditions of the checks, which each kind to come would have made longer.
- **A refusal says what this kind takes.** "Give it one of these alone: answer", where the draft told a person to write "one of runs, missing and answer" of a kind that takes one of the three. A thing of another kind is refused at the member that is wrong, and no longer at the whole thing. The empty list of runs is refused at `runs`.
- **More broken results than the draft:** each member of another kind, each member that a thing may not hold, each `kind` changed to another. A member that the schema and the reader both take by mistake is seen by those alone.
- **One thing has no title that compares.** Nothing is compared there, so a title that `holds` would be taken and never said. It is refused by name in an outcome, and in a result of one thing, and the refusal says to write `unclear`, which a case takes. `pairs` and `answers` have no title. **One case is left, on purpose:** a result of two or three things whose others are `missing` keeps both titles, since who writes them does not know yet how the measurement ends.
- The test of the refusals wants the count that a refusal shows to be the one of the case. It took any before.

Doors: one-way from 1.0.0, as the design says, with its way back by `oneOf`; until then two-way, and nothing outside reads it. The confirmation of the user is due before 1.0.0, on the closed rules of ADR 0118 and, from this piece, on the title of one thing (`.ai-docs/topics/design/data.md`, "Open points").

## Mutation trial

A subagent in its own copy. It was told what the script had done, and to look for faults that take two places together, or a rule that holds for one kind and is lost for another. **Six faults, six survived. All six are red now,** each planted again on the finished piece by `source/faults.py`.

| # | Fault | Now |
| --- | --- | --- |
| M1 | the words of time and of speed are refused in `things` alone, in the schema and in the reader | red: `TestEachTextRefusesTheWordsThatTheDataSays`, which walks the texts of the four kinds and no longer of one |
| M2 | an outcome may have no title that `holds`: no test said which was meant | decided below: it is the rule now. Taken away, in one of its two places or in both, it is red |
| M3 | the words that compare pass in `answers`, in both | red: the same test as M1 |
| M4 | the figures of a title forget the name of an outcome: "With wifi 7, …" is refused | red: the case "a title with a figure of the name of an outcome" |
| M5 | figures are looked for only beside the words of a canvas, which pairs and outcomes do not have | red: four cases, one of them of `things` |
| M6 | a name is compared with the one before alone: the third may be the first | red: two cases |

It also read the sentences of this change against the code:

| Sentence | Answer |
| --- | --- |
| "whose runs fall in two groups": 1, 2, 3 and 4 are taken | the sentence stays, since it says what to write; `README.md` says now that the schema does not see it. The verdicts, piece 5, refuse it by name |
| "`title` and `words` hold what a slide … say", after four kinds of which two have no title | the sentences were wrong: "where the kind has them", in `README.md` and in the changelog |
| "again and again", with one run each | the sentences were wrong: "one run of each at a time", in `README.md` and in the schema |
| a title that no data can choose | the code was wrong: M2 |
| the opening of the section, which gave a unit and a rule to every kind | the sentence was wrong: "by its kind" |
| what the schema does not see, without two rare spellings, older than this change | the list was not whole: it is |
| "All have their conditions", with an empty list | kept: an empty list says that nothing limits the result (ADR 0110) |

### The faults, seeded by script

`source/faults.py` takes the faults of one place from the script of piece 3, adds one for each name in a list of the reader, and then changes **two places together**, the schema and the reader in the same way, so that the two still agree: each kind takes each member of the others, no longer takes or asks for each of its own, has one thing more or fewer, or things that hold another member. Then it pairs each fault that only the agreement of the two has seen with each of the other side. Each run has a ceiling of 4 GB and of 120 s, two at a time. To run it again: `python3 -B -I faults.py <armorer> <an empty folder> <go> af0f5f1a`. It ends with the six of the trial, and with two near M2.

`source/faults.txt` has **540 faults: 460 seen, 41 that do not build, 39 not seen.** It is made of four rounds: the first on the code before what it and the trial asked for, then what passed there, each fault of a line that changed, and those of the trial. The 39:

- 17 descriptions of the schema and five words of refusals, which the review reads;
- 13 that repeat another rule: three `type` beside a `not` and three in the record of a kind, `kind` in what a kind asks for, in the schema three times and in both four times;
- two of how many things an outcome has: `thing` is asked for, and is one;
- two that let the rule of one thing ask for no `things`: a kind with a title has `thing` or `things` today, and the trend will need it.

The first round had 45 not seen. Beside those, it found what the draft had no case for: a kind whose `const` is taken out, the digits of pairs, a name that counts ("all cores"), and the numbers in a refusal. Each has its case now. Its pairs held one half that changes words alone, and were stopped; the round on the finished piece has none left to pair, since no fault is seen by the agreement alone.

**The old reader and the new, on the same broken results:** the cases of the four examples of before, and each of their members with each wrong value, 6,556 inputs. The new one refuses one more, the title that compares one thing; the others are refused, or taken, by both. Three refusals changed: an empty list of runs is refused at `runs`; an answer among things says the name of the thing; `pairs` is a kind, refused now for the members it does not have.

## Surface

None: nothing listens, runs with a privilege, trusts a key or keeps data.

## Rollout

- It takes effect at the merge, and changes nothing for anyone: no program calls the reader, and no file follows the schema yet.
- After it, from `armorer/`: `task test:unit`, green here.
- The signal to go back: that task red on the default branch.
- **The text of the pull request:** "Three more kinds of a result, in its schema and in its reader: one thing whose runs fall in two groups, two things measured two by two, and a yes or a no for each thing. The trend, the last kind, comes in a pull request of its own.

  A title that compares, as [faster|slower], asks for two things: an outcome, and a result of one thing, take the title that is not clear alone. Before, such a title was taken and nothing would have said it.

  Nothing says yet whether the runs of an outcome do fall in two groups: the verdicts, which come after the trend, refuse one that does not."

## Checks

- The fast checks: exit 0, with the strict lint, the formats, the licences and the generated files in line.
- The unit tests, `task test:unit`: green.
- Only CI shows: the tests of every module of the repository together.

## Verified

- The plan in one line: 1, 2, 3, 4, 4b, 5, 6, 7, 8, 9, 10. 4 and 4b ship apart, in this order.
- **The drafts of 4b and of 5 to 10 stand on this piece.** `source/4b-trend.diff` is the rest of the draft, drawn again over it: 455 lines to read, before what its own trial asks for. The other six of the design apply as they are. With all of them laid, and the names that `.ai-docs/code/results.md` gives to 7 and to 9, every test passes, the general one and the published results with them.
- **One defect of the draft of the trend is known already:** a mark takes a word that compares, and `README.md` says that no text does. It is in the row 4b of "The lines of each piece".
- Tools: Go 1.27.5, golangci-lint and the formatters of `tools/checks`, Python 3, all from the machine.

Not verified:

- **The Figma file was not read again.** Its server is no longer there in this session. It was read whole on 2026-12-24 in this same session, before the work, and this piece takes nothing from it: no colour, no form, no image. `manager-sessioni-claude` was told at once, and said to go on, for 4 and for 4b.
- How a person takes the messages. Nobody has written a result of these kinds by hand yet.

## Way back

`git revert` of the one commit. The schema and the reader go back to one kind; nothing calls them.

## Independent critique

- Level: full, by the rule above. By the rule of that level the critics are those of `/revisiona`, which reads this piece with piece 3, as the same session decided on 2026-12-25.
- Critic: none in this run.
- Trials: M1 to M6, above. Count M: 6 faults, 6 survived; all now caught. Seven sentences read against the code: one mended the code, five the words, one is kept. Cost: 150,001 tokens, 5 minutes.

### Brief

Whole in `2026-12-25-implementation-result-kinds/critique.md`.

### Reply

Whole in the same file.

### Verdicts

The two tables of the trial, above, are the verdicts of M: every row accepted, but for "All have their conditions", with its reason there.

### Rebuttal

None.

### To decide

| Question | Answer |
| --- | --- |
| M2: an outcome with a title that `holds`, which no sentence will say: refuse it by name, or take it as the draft of the design does | refused, and so in every other kind where it happens, with a message that says what to write in its place. To be confirmed by the user before 1.0.0. Decided by `manager-sessioni-claude` on the user's delegation, 2026-12-25 |
| P4, a line for "A mutation trial" of `.ai-docs/critique.md`, after P3: "A new kind of a record is tried with each rule that the old ones keep: a rule lost for one kind alone, in every place that writes it, is seen only by a test that walks the kinds." The case: M1, M3 and M5, which 502 faults of a script had left standing | accepted as it is, for the one work on the skills, with P1, P2 and P3; not written in this branch. Decided by `manager-sessioni-claude` on the user's delegation, 2026-12-25 |

## Sources

Read on 2026-12-25:

- The design; the report of piece 3 and its `source/`; `CLAUDE.md`, `.ai-docs/principles.md`, the checklist, `.ai-docs/critique.md`; ADRs 0110, 0116 and 0118.
- No option of a dependency joins: nothing was read for one.
