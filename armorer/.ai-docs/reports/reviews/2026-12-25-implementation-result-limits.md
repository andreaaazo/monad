<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the limits of a result, 2026-12-25

- Skill: /implementa
- Commit: `fix(armorer): take the decimals at the limit of a rule`, on the branch `fix/take-the-decimals-at-the-limit-of-a-rule`, from main at d146086f.
- Answers: a fault that piece 7, the sentence, found on main, and one that its trial found in the contract. Both were put to `manager-sessioni-claude`, which answers for the user by delegation: it asked for one small work of the two, before every other piece.

Words used here: a *level* is the median or the mean of the runs of a thing. The *rule* of a study says how large a difference must be, as 10%. The *general test* is `FuzzEveryWordIsTrue`, which reads 8,000 random results at each run, other ones each time. Its *tolerance* is how far under the percent of the rule the share of two written levels may read.

## Agreed

- **The decimals at the limit.** With a measure in `%` that stands exactly at the limit of its rule, some `digits` typed by hand were refused though they would do. Nothing false was said, but the general test meets such a result now and then, and then CI is red by chance. The reader is corrected; the test changes in two points, which are below with their direction.
- **The full stop.** A reason, a `basis` and a condition that end with a full stop are refused by name, each with its case: the sentence that they end has its own, and would print "it stopped.."
- Level: normal. It is a two-way door, no release holds the contract and no program calls the reader. Said to `manager-sessioni-claude`, which agreed, on one condition: full, if the critic finds that the reader now accepts something false.

## Points

| # | Point | Files | Proof |
| --- | --- | --- | --- |
| 1 | Done. What holds in points or in the unit is held to the percent of the rule in the decimals of that percent, one at least | `internal/result/digits.go`, `finest()` | "points at the limit of a percent with a decimal", "points at the limit, whose whole levels say it" and the two of 0.25% in `verdicts.jsonl`; two results of `found.jsonl`. All but the refused one are red on the reader of main |
| 2 | Done. Where the levels give a share with a decimal alone, fewer decimals are looked for too, as long as each level shows two significant figures or is exact | `digits.go`, `goBack()` and `figures()` | "a whole share, by fewer decimals than the levels ask", three neighbours that differ in the third level alone: 1.923 gives "−37%", 0.90, which is exact, "−37%", and 0.923 "−37.5%"; and 21.25 and 16.25, which only no decimals say whole, "−24%" |
| 3 | Done. The tolerance of the general test follows the percent, at four decimals of the levels too | `results/levels_test.go`, `slack()` | "a percent of two decimals, that one decimal of the levels falls under", red with 0.05; "a percent with a decimal, that four decimals of the levels fall under", red with half a point |
| 3b | Done. The general test asks for a whole share one decimal past the runs always, and with fewer only of levels that show two figures or are exact: the rule of the reader, which it works out by itself | `levels_test.go`, `owes()` and `shows()` | the same three neighbours in `found.jsonl`: without the rule the one of 0.923 is red. "a whole share, by one more decimal that shows one figure of a third level" stops a reader that drops that decimal |
| 4 | Done. A text that ends a sentence ends with no full stop, `ErrStop` | `results/result.schema.json`, `internal/result/words.go`, `refusal.go` | four cases refused and four taken, red before the reader had it; "zz." typed in every member of every example, where the schema and the reader must agree; a condition of the random results |
| 5 | Done. `README.md`, the changelog and the docs of the two folders | `README.md`, `CHANGELOG.md`, `.ai-docs/code/` | read |

**The cause of the first.** The reader rounds the share of the two written levels before it holds it to the percent of the rule. It took the decimals of the share that was measured, and one more. That share takes a decimal by itself where the levels give it alone, so at the very limit it was asked with two more. Now they are the decimals of the percent: from 6.933 to 6.067% who subtracts finds 12.49%, which is 12.5 in the decimals of the rule.

**The second was not asked, and is of the same sort.** On the first draft one run in 600 was still red: 395.103 and 345.715 per second were "−12.5%", where 395.10 and 345.72 say "−12%". It said the truth, and not in the simplest form, which is what the doc promises.

**The general test changes in two points, and these are their directions.**

- **The tolerance: narrower on what it accepts.** It allowed 0.05 under the percent of any rule, and half a point where the levels have four decimals. For a rule of 0.25% 0.05 is a fifth of it: it asked the reader to take 659.0 and 660.6, which are 0.243% apart. Now it allows half of the last decimal of the percent, and of one decimal at least unless the levels have four: 0.05 as before for 10 and 12.5, 0.005 for 0.25. It no longer reports a refusal that is right.
- **The whole share: wider.** It asked for a whole share wherever any number of decimals gives one. Now, with fewer decimals than one past those of the runs, it asks only where each level still shows two significant figures, or is exact. 7.637, 4.773 and 0.923 were asked to read 7.6, 4.8 and 0.9 so that a share could be "−37%"; with "−37.5%" they keep 0.923. Such a result was red on main too, and no random run has met one.

Doors: two-way, all. The full stop becomes one-way from 1.0.0, as every rule of the contract.

## Surface

None: no program calls the reader, and nothing listens.

## Rollout

- It takes effect at the merge, and changes nothing for anyone: no program calls the reader.
- After it, from `armorer/`: `task test:unit`.
- The signal to go back: that task red on the default branch, with "would do" or "give each share whole".
- **The text of the pull request:** "Take the decimals that stand at the limit of a rule. Of a measure in %, the reader refused some `digits` that would do when a difference was exactly as large as the rule asks: 6.933 and 6.067 are 12.49% apart, which is 12.5 in the decimals of a rule of 12.5%. It now rounds to the decimals of the rule, one at least, as it already did for 10%.

  Nothing false was said, but the test on random results met such a result now and then, and turned the CI red by chance: 5 runs of 600 before, none of 600 after, each run on 8,000 results; and none of 450,000 results made to stand at the limit.

  Another red by chance is left, which the default branch has too: two means 9.99999997% apart with a rule of 10% are refused, and a unit a thousand times smaller, which is what the test tries, does not tell them apart either. Nothing false is said. It came once in 2,400 runs.

  Where a share could be said whole with fewer decimals, the levels now take them, as long as each shows two significant figures or is exact: "−12%" in place of "−12.5%".

  The test on random results changes in two points. It let the written levels fall short of any percent by 0.05, which is a fifth of a rule of 0.25%. Now it allows half of the last decimal of the percent, and of one decimal at least unless the levels have four. Here it accepts less than before, and it no longer reports refusals that are right, as that of 659.0 and 660.6 for 0.25%.

  It also asked for a whole share wherever some decimals give one. Now, with fewer decimals than one past those of the runs, it asks only where each level still shows two significant figures, or is exact. Here it asks for less than before: 7.637, 4.773 and 0.923 may say "−37.5%", since "−37%" would write the last as 0.9.

  A reason, a basis and a condition that end with a full stop are refused by name, in the schema and in the reader: the sentence that they end has its own."

## Checks

- The fast checks of the whole repository, `task --dir .. check`, and `task test:unit`: green on the finished files. The first was red once, for the format of `source/faults.py`, corrected.
- Only CI shows: the tests of every module of the repository together.

## Verified

- **How often the general test is red by chance:** 5 runs of 600 on main, 0 of 600 on the final code, each on 8,000 random results of its own.
- **At the limit alone,** where the faults are thick: random results made to stand close to their rule, `digits` typed or not. With the percents that the random results have, 454 of 150,000 are red on main, and 126 with the reader corrected and the tolerance of main: the five printed are all of 0.25%. With the whole fix none of 450,000 is, with eleven percents, one of three decimals, and a small third thing at times.
- **Nothing published changes:** each listed answer is as it was, those of the published results and of the signed drawings included.
- Tools: Go 1.27.5, golangci-lint and the formatters of `tools/checks`, Python 3, all from the machine. Each random run had a ceiling of 4 GB and of 120 s, two at a time.

Not verified:

- **A red by chance is left, of another cause.** Two means 9.99999997% apart with a rule of 10%: the refusal asks for a smaller unit, and the thousand times smaller that the general test tries is not enough. It came once in 2,400 runs, 600 of main and 1,800 of the three versions of this fix, not in those of the final code. The same start, `RESULTS_START=1728283090850475170`, is red on main and here. It is an open point of `.ai-docs/code/results.md`, with its likely cure, and the row of the random results of the sentence there says to close it first.
- What no test sees, of the 123 faults of `source/faults.py`, 25 of which do not build. Ten are missed:
  - two are words, letters added in the two messages of the full stop, and one a schema that refuses a comma at the end of a text too, which nobody writes there;
  - five change nothing: the search of fewer decimals that starts one try earlier or ends one later, on tries that already failed; the one point of a number taken out twice; more letters among the zeros at its start; and the list of the texts read from its second, since the first is the phrase, which ends no sentence;
  - two make the general test ask for less, which only a faulty reader shows. With that reader planted beside each, the general test takes what it stopped: so both lines are alive.
- Two faults at once: the script tries each alone, and those two pairs were tried by hand.

## Way back

`git revert` of the one commit. The random reds come back with it, about one run in a hundred and twenty.

## Independent critique

- Level: normal, by the rule above.
- Critic: one `critic`, four readings: the first diff, the one that answers it, the lines written after that, and one question on the last of them: which wrong result passes now and did not before.
- Count: 16 findings: 16 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 312,096 tokens for the first two readings, 192,796 for the third and 230,850 for the fourth; 44 minutes in all.
- After the fourth nobody but the author read the diff again, as `manager-sessioni-claude` decided: the three lines that answer it are those of the critic, read one by one by the author, and they make the test narrower.

### Brief

Whole in `2026-12-25-implementation-result-limits/critique.md`, "Brief 1" to "Brief 4".

### Reply

Whole in the same file, "Reply 1" to "Reply 4".

### Verdicts

Those of the first reading are 1 to 6, of the second 7 to 11, of the third 12 to 15, of the fourth 16, in the order of the reply.

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted: `finest()` asks for the decimals of the percent, one at least | with the test of main put back whole, the two results were red on the first draft and are green now | `held:` `.claude/skills/implementa/SKILL.md`, "revert the change it covers and see it fail for the reason it names": the reader and the test were put back together, never one alone |
| 2 | Accepted: the test was put back to main, line by line. Then its tolerance alone changed, for a percent of two decimals, asked of `manager-sessioni-claude` with the figures | below, "To decide" | `held:` the same file, "A check whose code changes: run the old and the new on the same faults" |
| 3 | Accepted: rows of `verdicts.jsonl` hold the reader by themselves | with `digits.go` of main four rows fail, and three results of `found.jsonl` | `held:` as 1 |
| 4 | Accepted: nothing once taken is refused now | the second reading: 66 from refused to taken, none the other way, of 100,000 | `work:` it was the cost of the first draft, which is gone |
| 5 | Accepted: the doc says the rule, with its examples, and no rate; the names in `found.jsonl` say what is true | read | `held:` `CLAUDE.md`, "A change to the code rewrites the doc of its path" |
| 6 | Accepted | the list of the doc names the check | minor |
| 7 | Accepted: `goBack()` has a lower limit, and leaves points alone. The limit is another since the third reading, 12 below | "a share with a decimal, where whole levels would write a small one twice as large": 0.583 again; "points that stay as they are, beside a share of another that is not whole": 91.5 and 91.0 again | `held:` `.claude/skills/implementa/SKILL.md`, "Replace each with a near one too, narrower and wider" |
| 8 | Accepted: each of the two bounds has its row | both planted by `source/faults.py`, and seen | `held:` as 7 |
| 9 | Accepted: the tolerance of the test is worked out for any percent | 2.375 is among the percents tried at the limits, with no fault | minor |
| 10 | Accepted: the doc says who decided, and the list that the user confirms before 1.0.0 has it | `.ai-docs/topics/design/data.md`, "Open points" | minor |
| 11 | Accepted: both sentences completed | read | minor |
| 12 | Accepted: the lower limit of `goBack()` is no longer the decimals of the least level. It is two significant figures of each level, or the whole of it | the 11 results of the critic, 0 red; "a whole share, by the fewest decimals that show two figures of each level" | `held:` as 7: the limit was the critic's own, and its near ones were not tried |
| 13 | Accepted: the exception is written, once, in `.ai-docs/code/internal/result.md`; the others send there | read | `held:` as 5 |
| 14 | Accepted: at four decimals the test allows half of the last decimal of the percent too | "a percent with a decimal, that four decimals of the levels fall under"; the 20,000 results of the critic, 0 red | `held:` as 7 |
| 15 | Accepted: 0.5 stays 0.5, by the limit of 12 | "a share with a decimal, where whole levels would write a half as one" | minor |
| 16 | Accepted: the test asks again for the decimal past those of the runs, whatever it shows of a level | the planted reader of the critic is red on "a whole share, by one more decimal that shows one figure of a third level", in both lists. With that line of the test taken out, the general test takes it again | `held:` `.claude/skills/implementa/SKILL.md`, "What only the old one refuses is refused again" |

### To decide

Asked of `manager-sessioni-claude`, which decides for the user by delegation, before this report:

1. **Whether 12.46% for a rule of 12.5% is false.** Decided: it is not. The rule is of the true values; who subtracts the two written ones and rounds to the decimals of the rule finds the rule, as already 9.96% for 10. The user confirms it before 1.0.0, with the rest of the contract.
2. **The tolerance of the general test at 0.25%.** Decided: half of the last decimal of the percent, of one decimal at least, with a listed case refused, one just over it taken, and a fault that brings back 0.05 seen by a listed case. Not chosen: the reader taking 0.243%, where the page would say "0.25% or more" of 0.24; and a rare red left in the open points.

3. **How far the general test asks for a whole share.** Decided: only where each level shows two significant figures or is exact, the rule that the reader has, written once in its doc and worked out by the test on its own. Not chosen: the reader writing 0.9 for 0.923, which would let 0.583 be 0.6; and a rare red left in the open points. The last reading found that the test had become wider than that rule, and the session decided to make it as narrow as the rule: verdict 16. Not chosen there: the listed case alone, which stops one faulty reader and not its kind.
4. **Other rare reds that main has too.** Decided: they go to the open points, since this fix exists for the red that really comes. One did, below, "Not verified".

The critic of the second reading found the same by itself: "By that reading, no", nothing false is accepted. So the level stays normal.

No proposal: each lesson was held by a line that stands.

## Sources

Read on 2026-12-25:

- `CLAUDE.md`, `.ai-docs/principles.md`, the checklist of `/revisiona`, `.ai-docs/critique.md`; the docs of `internal/result/` and of `results/`; ADRs 0110, 0111, 0112, 0114 and 0115.
- No option of a dependency joins: nothing was read for one.
