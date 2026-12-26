<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the fixes of the sentence of a result, 2026-12-25

- Skill: /implementa
- Commit: `fix(armorer): hold what a sentence says to the values that it prints`, on the branch `feat/write-the-sentence-of-a-result`, over `feat(armorer): write the sentence of a page` and its review. The three ship as one.
- Answers: the findings 1, 2, 3, 6, 7, 9, 10, 11 and 12 of `.ai-docs/reports/reviews/2026-12-25-result-sentence.md`, "ready with fixes". Its findings 4, 5 and 8 were closed there.

Words used here: as in that review. A *level* is the median or the mean of the runs of a thing. A difference *holds* when it reaches the *rule* of the study, and is a *miss* when it does not. The *general test* is `FuzzEveryWordIsTrue`, which reads 8,000 random results at each run.

## Agreed

- The nine findings, as one run. The code of 1, 2, 3 and 6 was tried by the review, in its `source/fix.diff`: it is taken as it was, but for what the lint asked and what stands under the table.
- Level: full, that of the work. The review of that level is made, and these are its fixes: the skill sends them to `/consegna`.
- `manager-sessioni-claude` started the run and answers for the user by delegation. Decided there:
  1. "Before rounding" is said in points and in the unit too, where the rule is a percent, as 18.1% and 20.1%: said, and not refused. Under a `least` it cannot be, and a test holds it.
  2. "Write N" says the fewest decimals that really do, none too. Where "write 0" reads as strange advice, the line says why.
  3. Asked during this run, of what the trial found: the reader never goes back, by itself, to decimals that make another difference than the one that was measured. It refuses, "write 2", in points as in the unit, in this same pull request. The other choices were to leave it as an open point, or to give it a pull request of its own.

## Points

| # | Point | Files | Proof |
| --- | --- | --- | --- |
| 1 | Done. Whole levels are no longer taken where they give less than the rule: 21 and 23 for 20.83 and 23 are refused, "write 2" | `internal/result/digits.go`, `finest()` | "a rise that whole levels write under what the rule asks"; `found.jsonl` |
| 2 | Done. A share that holds is held by the two levels as they are written, as points and the unit were, in the decimals of the percent of the rule and one at least: for a tenth, 9.99% passes and 9.9% does not. The one that no decimals write stays, and the sentence says "before rounding" | `digits.go`, `finest()` and `neverReaches()`; `page.go`, `rounding()` | "a rise of a hundredth, that decimals typed write as half of one"; the three rows "holds, … a hair less …" and "… no decimals write …"; two rows of a `least`, refused before and after |
| 3 | Done. The general test lets half a percent pass only where no decimals do | `results/levels_test.go`, `reached()` and `slack()` | red by itself on the code of before, in 4 rounds of 4 |
| 6 | Done, and not as the review tried it: see below. A refusal says the fewest decimals that do, first of those that give the difference that was measured, and of none why: "write 0: whole numbers do not hide it" | `digits.go`, `hidden()`, `blurs()` and `toWrite()`; `levels_test.go`, `best()` | the rows of `verdicts.jsonl` that are refused with a number; the general test asks the judge every number of decimals, and wants the one told to be the best of them: red in 59 rounds of 80 on the search of before |
| 7 | Done. "Reaches" in the refusal of a trend | `internal/result/trend.go` | the case "a claim whose two ends may mix" holds the line now, and held two words of it |
| 9 | Done. The refusal of a kind says to leave the sentence out, and that of no phrase gives an example. `README.md` says what `phrase` is | `page.go`, `README.md` | the rows of a trend, of a yes and a no, and of no phrase |
| 10 | Done. "Only one run each of one and two"; "each 5 ms", "each +2" | `page.go`, `alone()` and `span()` | the rows of three things, and three new ones. Values are one where they are written alike |
| 11 | Done. A first word that has a capital keeps its letters | `page.go`, `upper()` | "mW drawn at rest"; and "On eMMC at rest", whose first word takes its capital |
| 3 of "Agreed" | Done. By themselves the levels go back only to decimals that give the difference that was measured | `digits.go`, `setDigits()` and `fewer()`; `judge.go`; `levels_test.go`, `sharp()` | "means of whole points, a seventh of a point apart" and "means of whole runs, one the double of the other", both taken before; eight results of `found.jsonl`, 1.45 and 1.60% as medians and as means, with none, 0, 1 and 2 `digits`: one is red without it |
| 12 | Done. What is not judged is never said to hold: "Nothing is claimed." | `page.go`, `reason()` | `TestWhatIsNotJudgedIsNotClaimed` |

Doors: two-way. No program calls the reader. The words are one-way from 1.0.0, and the user confirms them before, below.

**What differs from what the review wrote, and why.**

- **"Write 0" says why.** Eleven refusals were printed and read as who publishes a result reads them. Ten are clear. "/digits: write 0", to who wrote no `digits` at all, reads as a slip. The reason uses the words of the name of the refusal, "digits that hide what was measured", and is always true, since it is what the code has just asked.
- **The refusal of a kind is one line for both kinds:** "only things, outcomes and pairs have one: leave the sentence out: a yes or a no is a row of a table, and a trend has none yet". The review gave the advice for a yes or a no, and a trend needs it too.
- **"Write N" passes over the decimals that make another difference.** The search that the review tried takes the first number that is not refused. For 1.45 and 1.6% with one decimal it said "write 0", and who obeyed read "+1 point", 2% and 1%, where 0.15 points were measured; for 1.25 and 2.5 ms, 3 and 1. Before the review it said "write 2", and it does again. The trial found it.
- **The general test asks for the best decimals too.** The review held it by rows alone.
- **The comment of `finds()`** told the rule of before finding 2, and is written again.

## The words for the user to confirm

They stay whole in one place, "The words for the user to confirm" of the review, with 17 rows, and `.ai-docs/topics/design/data.md` sends there. Its rows 11, 16 and 17 came with this work, as they are written there. The 73 signed results were read again by the code of now: none of the 57 sentences changed, and of the 16 refusals nine have the words of finding 9, one line for the kind and eight for the phrase.

## Mutation trial

One subagent, in its own copy, made six faults that the script does not make. Its brief and its reply stand whole in `2026-12-25-implementation-result-sentence-2/critique.md`. Five survived, each in three runs.

| # | Fault | Result | Verdict |
| --- | --- | --- | --- |
| M1 | "Before rounding" asked of the difference, and not of its share | survived | accepted: "holds at the limit as it is written, and past it as it was measured", and "points that give a hair less than a percent of one decimal" |
| M2 | "Each" for two values that differ in their sign alone | survived | accepted: "pairs that differ by as much on both sides" |
| M3 | A byte taken for a letter in `upper()` | survived | accepted: "µW drawn at rest", "openSUSE at rest" |
| M4 | The decimal more that the percent of the rule is asked with, dropped from the most that the levels take by themselves | seen by the listed rows and by the general test | |
| M5 | "10% of 80%", the level of the thing that leads in place of the first | survived | accepted: "a third share that misses, after one run of a larger second", "three shares, led by the third" |
| M6 | "Before rounding" lost where a `least` asks more | survived | accepted: "points that give a hair less than a percent of one decimal, and the least" |

The five were planted again in `source/faults.py`, and the listed rows see each.

It also read forty sentences of the code as it was:

- **"+1 point" where 0.15 was measured:** accepted. The advice "write 0" came with this work, and is fixed under finding 6. The choice of the reader stood in main since the judge was written; it was asked, and is the third decision of "Agreed".
- **"Ms spent waiting", from "ms spent waiting":** not agreed here. It is under "Not verified".
- **"Each 100 ms" for 100.1, 100.2 and 100.4:** kept. Every number of a page is rounded, and "from 100 to 100 ms" was worse. Finding 10 asked it of the values as they are written.
- **"+15 ms", 25 and 10, for 14.1:** kept. The two values that the reader sees give 15, and each shows two figures. To take one decimal more wherever the difference is not the one measured was tried: it changes a signed sentence, 591.0 to 590.95, and signed drawings, 31 and 75 to 30.7 and 75.4.

### The faults, seeded by script

`source/faults.py` is the script of the sentence on the lines of the fixes, with 17 faults planted by hand: each a rule as it was before this work, one a little too wide, or a survivor of the trial. Each run has a ceiling of 4 GB and of 120 s, two at a time. To run it again: `python3 -B -I faults.py <armorer> <an empty folder> <go> <the commit of the sentence>`.

| What | How many |
| --- | --- |
| Faults | 262 |
| Do not build | 76 |
| Seen by the listed rows, or by the tests beside them | 181 |
| Seen by a test that the script does not run | 1: the words of the refusal of a trend, by `TestReaderRefusesByName` |
| Unseen, and nothing changes | 4: the capital of `upper()` looked for from the second letter on, three times, since a phrase that starts with a capital gets the one that it has; and a list of two items cut to its first two |

A first run, before the trial, missed eight more: nothing held where the search of the digits ends, on either side, nor which of three things "before rounding" is asked of. Three rows, "a tenth that …", and the sentence "holds, by the third of three, whose second is no larger than the first" hold them now.

## Surface

None: nothing listens, runs with a privilege, trusts a key or keeps data.

## Rollout

- It takes effect at the merge, and changes nothing for anyone: no program calls the reader.
- After it, from `armorer/`: `task test:unit`.
- The signal to go back: that task red on the default branch.
- **The text of the pull request,** for the three commits together, takes the place of the one of the first report: "Write the sentence of a page from a result: the two values, how many runs, the conditions, and why the difference holds or not.

  Every number in it can be checked by who reads it. "It does not hold: 4.365 GiB, and the rule asks 5 GiB" is what the two values of the same sentence give. A result whose two values give less than the rule is refused, with the decimals to write. Where no decimals can write it, as 66.7 and 73.3 for a tenth, the sentence says "before rounding".

  A trend and a table of yes and no have no sentence, and are refused by name."

## Checks

- The fast checks, `cmp AGENTS.md CLAUDE.md`, `git diff --check` and `task check`: exit 0, with the strict lint, the formats, the licences and the generated files in line.
- The unit tests, `task test:unit`: exit 0, green.
- Both ran on this commit, but for these three lines.
- Only CI shows: the tests of every module of the repository together.

## Verified

- **Which cases are red without the fixes:** the 42 rows added or changed in `sentences.jsonl` and `verdicts.jsonl` ran on the code of the sentence as it was, and 26 are red there. The other 16 were right already, and nothing held them. Fifteen of them are red on a fault planted by hand: the trial's, those of `source/faults.py`, or one of two more, a miss held by the percent alone and typed decimals refused where they blur. The last, "means of whole points, a seventh of a point apart, with two decimals", is what who obeys "write 2" reads.
- `TestWhatIsNotJudgedIsNotClaimed` and the words of the refusal of a trend are red there too.
- **Random results:** 200 rounds in a row of the general test of this commit are green, 1.6 million results, and 2,000 of the one that the next pull request brings, 16 million, with no red by chance. They ran on this code.
- **What was published does not change:** the 856 results of `published.jsonl` and the 92 of `drawn.jsonl` keep their levels and their verdicts, by the listed test; the 73 signed ones keep their sentences, read again after the last change.
- Tools: Go 1.27.5, golangci-lint and the formatters of `tools/checks`, Python 3, all from the machine.

Not verified:

- How the sentence looks on a page: it has no drawing yet, and pieces 8 and 9 bring it.
- A phrase that starts with a unit in small letters, "ms", takes a capital, "Ms". None of the phrases of `examples.json` does, and `README.md` asks for what was measured, not for its unit.

## Way back

`git revert` of the one commit that the pull request leaves. No page has a sentence then.

## Independent critique

- Level: full, by the rule above. The critics are those of the review that this run answers, two, whose briefs and replies stand whole beside it.
- Critic: none in this run, since these are the fixes of a review "ready with fixes".
- Trial: M1 to M6 and its four remarks, above. Count M: 6 faults, 5 survived; all now caught. 4 remarks: 1 accepted and fixed, 1 an open point, 2 kept as they are.

### Brief

Whole in `2026-12-25-implementation-result-sentence-2/critique.md`, "Brief M".

### Reply

Whole in the same file, "Reply M".

### Verdicts

The table of the trial, above.

### Rebuttal

None.

### To decide

Asked of `manager-sessioni-claude`, which decides for the user by delegation, before this report:

1. **Whether the reader may go back, by itself, to decimals that make another difference than the one that was measured.** It did since `feat(armorer): judge the difference of a result`: means of 1.45 and 1.60%, by a rule of a tenth, were "+1 point", 2% and 1%, where the same means in ms are refused. Decided: it refuses, "write 2", here. The published and the signed results had to be read again first, below, and 1.45 and 1.60 join those that each run reads.

## Sources

Read on 2026-12-25:

- The review and its `source/fix.diff`; `CLAUDE.md`, `.ai-docs/principles.md`, the checklist, `.ai-docs/critique.md`; `.ai-docs/code/results.md` and `.ai-docs/code/internal/result.md`; ADRs 0110, 0111, 0114 and 0115.
- The options agreed are the project's own code: nothing was read upstream for one.
