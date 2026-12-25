<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the words of a result, 2026-12-25

- Skill: /implementa
- Commit: `feat(armorer): hold the words of a result to its unit`, on the branch `feat/hold-the-words-of-a-result-to-its-unit`. It was written over `4974c4e6` and then moved over `412d52b8`, with no conflict.
- Answers: increment 3 of `.ai-docs/reports/designs/2026-12-24-result-contract-2.md`, with the draft `source/3-words.diff` of `.ai-docs/reports/reviews/2026-12-25-result-contract.md`.

Words used here: a *piece* is one of the pull requests of the plan. A *fault* is a small change made on purpose, to see whether a test fails. The *reader* is `internal/result`, which refuses a broken result by name. A *pair* is the two words of a title, `[more|less]`, of which the data chooses one. The *three phrases* are `difference`, `percent` and `whole` of `words`.

## Agreed

- Increment 3: the words of a canvas and the title, in the schema and in the reader; the signed titles; the row "3" of "The lines of each piece" of `.ai-docs/code/results.md`; finding 23 of the design.
- Level: full. The members `title` and `words` join a published interface, so the door is one-way from 1.0.0. The session `manager-sessioni-claude` started the run, on the user's delegation.
- The limit is 1,000 changed lines to read, pure data and documents apart. **It has 1,071**: 394 of the reader, 377 of the schema, 300 of tests. The same session accepted it, with the reason in the pull request: the title and the words share the unit, the lists and the examples, and to part them would write those twice.

## Points

| # | Point | Files | Proof |
| --- | --- | --- | --- |
| 1 | Done. `title` and `words` in the schema: the pairs of a title and the two words of `words` by the unit, the places `{word}` and `{unit}`, shares, the words of time and of speed | `results/result.schema.json` | the faults of the schema, `source/faults.txt` |
| 2 | Done. The same in the reader, with the refusal `ErrPlace`, and the two rules that the schema cannot write: a figure that nobody measured, a phrase without its unit | `internal/result/{words,contract,refusal}.go` | the faults of the reader, the same file |
| 3 | Done. The eight signed titles of this shape | `results/testdata/titles.jsonl` | `TestContractTakesEverySignedTitle`: red with a title less, and in 95 faults |
| 4 | Done. Each word in each text, the letters beside a word, each pair with each unit, each unit of time | `results/text_test.go` | `TestEachTextRefusesTheWordsThatTheDataSays`, `TestALetterBesideAWordJoinsIt`, `TestReadmeListsThePairsThatATitleTakes`, `TestTitleKnowsATimeAndARateByTheUnit`: red in 61, 110, 7 and 47 faults |
| 5 | Done. `README.md` says the lists, the pairs and the units; two tests hold it to the code | `README.md`, `CHANGELOG.md` | a word, a unit, a share and a pair taken out, and a pair turned: red each |
| 6 | Done. The docs of the paths, with what a title can name (finding 23) | `.ai-docs/` | read |

**What differs from the draft, and why.**

- **The schema and the reader disagreed,** on inputs that the draft did not try. An accented letter or a hyphen of print beside a word of a title joins it now in the schema too. A word of time that stands in the unit itself is refused by the reader too.
- **A unit is read in its own letters.** The draft ignored capitals, so a phrase could say "mW" of a unit "MW".
- **A figure is read whole,** "99.100" and "1,000", in the digits of any script. The draft read digits in rows, so two figures of the measure made a third.
- **Rules written once.** The pattern of the shares stood three times, the condition of `when` was a copy of 40 lines, and each rule on the three phrases was written for each.
- **A refusal gives the list of its unit:** "write, of MiB/s, one of less|more with low|high, …". The draft gave the words of every unit.
- **Two names wait for their first caller,** `holds()` and `wordPlace`: nothing here uses them.

**Tests that changed.** `TestEachTextRefusesTheWordsThatTheDataSays` no longer tries a letter beside each word: `TestALetterBesideAWordJoinsIt` does, once for each pattern and with both ends of each row of letters. The 197 faults of the older patterns were tried on the tests of today: 179 seen, 16 that do not build, and two that change nothing. The tests of `results/` went from 7 s to 2 s here.

Doors: one-way from 1.0.0, as the design says, with its way back by `oneOf`; until then two-way, and nothing outside reads it. The confirmation of the user on the closed rules of ADR 0118 is still due before 1.0.0.

## Mutation trial

A subagent in its own copy. It was told that a script had changed each value alone, and to look for faults that take two places together. **Six faults, six survived. All six are red now,** each planted again on the finished piece.

| # | Fault | Now |
| --- | --- | --- |
| M1 | `{unit}` may stand before `{word}`, in the schema and in the reader: "MiB/s slower to read a file" | red: the case "the unit before the word" |
| M2 | a bracket after the pair, in both: a title prints "]" | red: three cases, for each side of the pair |
| M3 | short and long only of a time, in both: refuses what `README.md` allows of a unit that is neither | red: the case "short and long, of a unit that is neither" |
| M4 | the two checks of the figures made one: a phrase takes the figure of a condition | red: the case "a phrase with the figure of a condition" |
| M5 | "starts with per" read as "holds per": a cover compares "requests per second" with no unit | red: the case "a rate in words that a cover leaves out" |
| M6 | the unit is looked for at its first place alone: "clocks set in s" is refused | red: the case "a unit that stands after a word that holds it" |

It also read seven sentences against the code:

| Sentence | Answer |
| --- | --- |
| "Type no figure…", with "99.100" | the code was wrong: mended, two cases |
| the same, with a figure of another script | the code was wrong: mended, one case |
| "each of the three phrases says the unit", with "mW" for "MW" | the code was wrong: mended, one case |
| the figures of `when`; its words of time and of speed | the sentences were: `when` is a condition, and may hold "90%" or "at the time of a write". `README.md` and the schema say "the three phrases" |
| "no word of it compares", with "longer" outside the pair | the sentence was: it takes none of the words of the list. No word joins the list, since the round on words is closed (ADR 0118) |
| "no phrase has a %", with `phrase` | the sentence was: none of the three |

### The faults, seeded by script

`source/faults.py` lists them from the difference with a commit, in the schema and in the reader: each line, value, condition and message, each choice of a pattern, each row of its letters. Each run has a ceiling of 4 GB and of 120 s, two at a time. To run it again: `python3 -I faults.py <armorer> <an empty folder> <go> 4974c4e6`.

`source/faults.txt` has **1,131 faults: 941 seen, 137 that do not build, 53 not seen.** It is made of two rounds. The first was on the code before the changes that the trial asked for; what passed there, and each fault of a line that changed after it, was tried again on the finished piece. The 53:

- 16 descriptions of the schema and 18 words of refusals, which the review reads;
- five `type` beside a `not`, and one bracket in the pattern of a title: each repeats another rule;
- three empty `default`, which the linter asks of a `switch`;
- three that change which pair, or which part of it, a refusal shows: what it shows is always in the title;
- seven that change nothing.

The first round had 87 not seen. Beside the words, it found the rows of letters of three patterns, the words for a share, braces and brackets on each side, a list of one element that holds a bar, and a value more in the lists of `words`: each has its case or its test now.

## Surface

None: nothing listens, runs with a privilege, trusts a key or keeps data.

## Rollout

- It takes effect at the merge, and changes nothing for anyone: no program calls the reader, and no file follows the schema yet.
- After it, from `armorer/`: `task test:unit`, green here.
- The signal to go back: that task red on the default branch.
- **The text of the pull request:** "The words of a canvas and the title of a result, in its schema and in its reader. The unit says which words may compare: a time is longer or shorter, a rate faster or slower. From here a phrase holds no figure, and no word of a time or of a speed that is not of its unit: the two before let them pass.

  Three things differ from what was signed. Words, names, units and figures come from closed lists, with no comparison and no figure of their own. A slide that leaves a rate out, as "11 waits for a card", is refused, and says to write "per second": the slide was false. And a title is refused when it compares outside its two words, has them twice, uses a pair that is not of its unit, or a word of time or of speed that is not of its unit; the signed titles pass.

  It has 1,071 lines to read, over the limit of 1,000. The title and the words share the unit, the lists and the examples: parted, those would be written twice."

## Checks

- The fast checks: exit 0, with the strict lint, the formats, the licences and the generated files in line.
- The unit tests, `task test:unit`: green.
- Only CI shows: the tests of every module of the repository together.

## Verified

- **The drafts of 4 to 10 stand on this piece.** The one of 4 needed four parts drawn again, and is in `source/4-kinds.diff`; the other six of the design apply as they are. With all of them laid, and the names that `.ai-docs/code/results.md` gives to 7 and to 9, every test passes, the general one and the published results with them, but `TestDocsNameEachKindOfAResult`: piece 4 writes its kinds in `README.md` and in the changelog.
- **Piece 4 would have 888 lines to read,** before the cases of its own trial.
- Tools: Go 1.27.5, golangci-lint and the formatters of `tools/checks`, Python 3, all from the machine.

Not verified: how a person takes the messages. Nobody has written a title or the words of a result by hand yet.

## Way back

`git revert` of the one commit. The schema and the reader go back to the shape with no title and no words; nothing calls them.

## Independent critique

- Level: full, by the rule above. By the rule of that level the critics are those of `/revisiona`, which reads this piece with the one after, as the same session decided on 2026-12-25.
- Critic: none in this run.
- Trials: M1 to M6, above. Count M: 6 faults, 6 survived; all now caught. Seven sentences read against the code: three mended the code, four the words. Cost: 135,672 tokens, 3 minutes.

### Brief

Whole in `2026-12-25-implementation-result-words/critique.md`.

### Reply

Whole in the same file.

### Verdicts

The two tables of the trial, above, are the verdicts of M: every row accepted.

### Rebuttal

None.

### To decide

| Question | Answer |
| --- | --- |
| P3, a line for "A mutation trial" of `.ai-docs/critique.md`: "Where a script has already changed each value alone, its faults take two places together: a rule loosened the same way in each place that writes it, two checks made one, a condition moved to its neighbour." The case: M1 to M6, which 1,131 faults of a script had left standing | accepted as it is, for the one work on the skills, with P1 and P2; not written in this branch. Decided by `manager-sessioni-claude` on the user's delegation, 2026-12-25 |

The three go together, word for word:

- P1, in `.claude/skills/implementa/SKILL.md`, "Write and prove": "What a refusal tells to write is written once in its place, and is taken."
- P2, in `.claude/skills/revisiona/checklist.md`, "Design system": "A schema that others read is compiled once by a validator of another language, as its readers have it by default."
- P3, in `.ai-docs/critique.md`, "A mutation trial": "Where a script has already changed each value alone, its faults take two places together: a rule loosened the same way in each place that writes it, two checks made one, a condition moved to its neighbour."

## Sources

Read on 2026-12-25:

- The design and its `source/`; the review of pieces 1 and 2 and its `source/`; `CLAUDE.md`, `.ai-docs/principles.md`, the checklist, `.ai-docs/critique.md`; ADRs 0111, 0118 and 0119.
- `regexp/syntax` and `unicode/utf8` of Go 1.27.5, by what the faults showed: no page was read for them.
