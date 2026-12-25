<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The critique of the limits of a result, 2026-12-25

One `critic`, read four times: the first diff, the one that answers it, the lines written after that, and one question on the last of them.

## Brief 1

The diff in the worktree, with its docs. The bar: `CLAUDE.md`, `.ai-docs/principles.md`, `.claude/skills/revisiona/checklist.md`, the docs of `internal/result/` and of `results/`, `README.md`, `CHANGELOG.md`, ADRs 0110, 0111, 0112, 0114 and 0115. What was asked, with the general test to be left as strict as it was, and the two starts that showed the fault on the code before. The question that matters most: do the decimals that the reader now accepts at the limit always say what is true of the runs, for who subtracts the two levels as they are written, or does the change also accept some that say something false? And does it refuse any that were right before? Then: does the change to `subtract()` weaken an assertion? Does a doc, a comment or a message say something that the code does not do? "Find what is wrong. Each finding with evidence anyone can rerun."

## Reply 1

- Given: the uncommitted diff in the `result-limit` worktree, the bar files, what was asked, and two starts. Not given: the author's verdict. An untracked `2026-12-25-implementation-result-limits.md` appeared under `.ai-docs/reports/reviews/` while I worked; I did not open it.
- Tools: Read, Bash, WebSearch, SubagentHandback (Read and WebSearch not used).

**Not ready.** Part 1 is not done. The two reported results pass because the test changed, not the reader. Part 2 (the full stop) holds.

The brief's list for the copy also needs `mise.lock`, or Go does not start, and `README.md` and `CHANGELOG.md`, or three tests fail.

| Copy | Contents |
| --- | --- |
| `old` | HEAD |
| `new` | the change |
| `mix` | the change with HEAD's `results/levels_test.go` |
| `rev` | the change with HEAD's `internal/result/digits.go` |
| `fix2` | `mix` with one line of `digits.go` changed |

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **The reported refusals are still there.** On both reported results, and on the second new line of `found.jsonl`, the new reader gives the same answer as the old one for `digits` left out and 0 to 4. The first start (6.933 to 6.067, rule 12.5) still refuses 1, 2 and 3. The second start still refuses 3. These are the "3 of them would do" of the failing test. Cause: `finest()` asks for `places(asks)+1`, so at 12.5 it wants two decimals, and 12.491 reads as 12.49, under 12.5. | blocking | `zz_two_test.go`, run in `old` and `new` (`go test -run TestZZTwo -v ./internal/result`): the same lines. In `mix`, both starts still fail with `3 of them would do`, at seed#2158 and seed#6386. `TestEveryWordIsTrueOfWhatWasFound` fails there on both new lines (`3 of them would do`, `0 of them would do`). | reproduced | a `digits` value of those three results that `old` refuses and `new` takes |
| 2 | **The general test was changed so that it lets those refusals through, which the request forbade.** `subtract()` has two uses. For decimals that are accepted, the new version is as strict or stricter. But `would()` calls it too, to decide whether a refusal was wrong. There, a stricter `subtract()` means fewer refusals are reported. HEAD allowed 1/20 of a per cent whatever the rule. `reached()` now rounds to one decimal more than the rule has, which is 1/200 for 12.5 or 2.3. It is also the same formula as `finest()`, against the doc's own line: "a rule copied from the code is wrong with it". | blocking | `levels_test.go`: `reached()`, `subtract()`, `would()`. In `rev`, the **old reader** with the new test passes both starts and `found.jsonl`. So the test edit alone turned them green. | reproduced | `rev` failing on either start or on a new line of `found.jsonl` |
| 3 | **No test holds the change to the reader.** With `digits.go` put back to HEAD and all the rest of the change kept, the whole suite passes. The two new lines of `found.jsonl` do not reproduce a fault of the reader (principle 4; checklist, "Which test fails when the change is reverted?"). | important | `rev`: `go test -count=1 ./internal/result ./results`, `ok` for both packages in 3 runs of 3. The random test could meet a difference by chance: two inputs I built by hand (row 4) do fail there. | reproduced | a listed case that fails in `rev` |
| 4 | **What the reader change really does is small, and mostly the opposite of what was asked.** Of 81,792 inputs at the limits, 13 differ. Two go from refused to taken: one result, rule 0.5, with `digits` 4 and left out. Four go from taken to refused, all at rule 0.5: 4.35 to 4.33 is 0.46%, and 0.611 to 0.608 is 0.491%. Seven only change the advice. The four new refusals are right for who subtracts, but no doc or changelog line says that decimals once taken are now refused. | important | `zz_diff_test.go` in `old` and `new`, then `cmp.py`: `REF->REF 7, ok->REF 4, REF->ok 2`. The inputs cover `%` and `ms`, rules 10, 12.5, 2.3, 9.25, 1, 0.5, 100 and 150, with and without `least`, mean and median, both ways, `digits` 0 to 4 and left out. The `%` inputs run twice, so the distinct counts are lower. | reproduced | another count from the same files |
| 5 | **The doc says the fault is gone.** `.ai-docs/code/internal/result.md` says of the old rule: "and then good `digits` were refused at the very limit, about one random run in a hundred". The two results that showed it are refused as before. The rate has no source beside it. The first new name in `found.jsonl`, "whose levels would do with the decimals asked", contradicts the reader too: its typed `digits` 0 was always taken, and 1 to 3 are still refused. | important | rows 1 and 2; lines 126 to 129 of that doc | verified | row 1 refuted |
| 6 | The same doc lists the order in which the words are checked: "the unit, the texts that nothing fills, the title". `checkStops()` now runs between the last two, and the list does not say so. | minor | `result.md:62`; `checkWords()` in `words.go` | verified | the order written elsewhere |

**A fix that keeps HEAD's test exists.** In `finest()`, change `return places(verdict.asks) + oneMore` to `return max(places(verdict.asks), oneMore)`. In `fix2`, with HEAD's `levels_test.go` untouched:

- Both packages pass, with every listed verdict and both new lines of `found.jsonl`.
- Both starts pass, and so do starts 1, 100000, 200000 and 300000.
- On my inputs, 403 go from refused to taken and none from taken to refused. Another 118 stay taken but are written differently, and 110 stay refused with other advice.

Its cost: 2.258% then passes for a rule of 2.3, as 9.96% already passes for 10. I tried it on six starts only, so run more before you trust it. A plain allowance of 1/20 in the reader is not a way out: it breaks two rows of `verdicts.jsonl` at rule 7.25.

**Your main question: do the accepted decimals always say what is true?**

- Not to the letter, before or after. A difference that "holds" can be written with levels that give slightly less than the rule. Examples: 95.4 to 104.9 is 9.958% for a rule of 10, and 0.944 to 0.935 is 0.953% for 1.
- That allowance is older than this change, and HEAD's test permits it. In `%`, 1,171 of my inputs had it before and 1,169 have it now.
- The one result newly taken is of this kind: 0.1203 to 0.1197, 0.4988% for 0.5, at four decimals.
- I found no newly accepted decimals outside what HEAD's test allows.

- Runner-up: the author's stricter reading has a real case. Who subtracts 6.933 and 6.067 finds 12.49%, which is under 12.5, so refusing three decimals can be defended, and a rule with decimals is then held more exactly. But that says the reported refusals were right and the test was wrong, which is the contrary of the request. It is also uneven, since 9.96 still passes for 10. If it is preferred, the user must choose it, and the change must say so.
- Right as it is: `subtract()` does not weaken what is asked of accepted decimals. A share is now held as it is said, and the others get the same allowance or a smaller one.
- Right as it is: in a unit (`ms`), no input of mine changed its answer.
- Right as it is: the full stop is refused by name in the schema and in the reader, for the basis, a reason, and the `long` of a condition and of `when`, each with its case. A stop inside a text, in a `short` and at the end of a name still passes. The agreement tests pass.
- Right as it is: `README.md`, `CHANGELOG.md` and the schema descriptions say what the code does about the full stop.
- Not checked: I read `faults.py` but did not run it, and I did not run the fast checks or the linters.

## Brief 2

The same diff, rewritten, whole. What changed since: `results/levels_test.go` put back and then changed in the tolerance alone, chosen by the session that the user delegated, on the reading that a person who subtracts and rounds to the decimals of the rule finds the rule; `finest()`; `goBack()`; five rows more and three results more; the docs. Four questions, each with evidence: does the reader now accept decimals that say something false, by that reading; is the test blind where the one of HEAD saw; is each of the first six findings answered, and which listed case fails when each change is put back; is anything else wrong in the new lines, their comments and their docs.

## Reply 2

- Given: the rewritten uncommitted diff, the same bar, and your summary of what changed. That summary gives a reading of the rule as chosen by the session that the user delegated; I judge by it, but found no record of who chose it (row 4). Not opened: the author's report and `critique.md`, both untracked under `.ai-docs/reports/reviews/`.
- Tools: Read, Bash, WebSearch, SubagentHandback (Read and WebSearch not used).

**Ready with fixes.** The limit of the rule is now right, and my first two blocking findings are answered. `goBack()` brings a new fault: it makes some levels and differences much less exact than HEAD wrote them.

| Copy | Contents |
| --- | --- |
| `head` | HEAD |
| `new` | the change |
| `rev` | the change with HEAD's `digits.go` |
| `nogo` | the change without `goBack()` |
| `slack05` | the change with the tolerance at 0.05 |
| `headtest` | the change with HEAD's `levels_test.go` |
| `bound`, `shr` | two trial fixes of row 1 |

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **`goBack()` goes below the decimals that the levels need, with `digits` left out.** All of these are one level or difference rewritten to round a share. **A level:** 0.583 ms is written "1" (`120;122;1`; without it, `120.207;122.010;0.583`). 0.5 ms beside 135.75 and 102.5 is also written "1". **A difference in points:** a true −0.5 (91.5 to 91.0, rule 0.25) becomes "−1 points", because a third thing's share did not round whole. A true +2.25 (88.25 to 90.5) becomes "+3 points". In points the share is never printed, so nothing is gained. Who subtracts still finds the figure, but it is up to twice what was measured. | important | `docs2.jsonl`, 100,000 inputs of things near a half per cent: `goBack()` changes 472. Results with a level more than 10% off: 72 in `nogo`, 132 in `new`. Points more than 25% off: 16 and 19. Outputs: `nogo.out2`, `new.out2`. The −0.5 case is in `docs.jsonl`: runs `91,92,92,91`, `92,91,90,91`, `2,3,2,2`, mean. HEAD writes `91.5;91.0;2.3`. | reproduced | the same inputs, with levels as close as HEAD's |
| 2 | **Nothing holds how far `goBack()` may go.** The general test does not ask for these results. `levels()` learns that the share strays only when it reaches the reading's own decimals, so it does not check fewer decimals than the first number that says the same words. All 79 results where the floor of `bound` matters pass it in `new`, `nogo` and `bound` alike. A reader that stops at `digitsOf()` passes every test too. | important | `d3.jsonl`: `TRIED 79 BAD 0` in all three copies. `levels()`: `astray` is false until `own` is found. | reproduced | a listed case that fails in `bound` |
| 3 | **At a percent of three decimals, the reader and the general test disagree.** `slack()` knows two sizes only, 0.05 and 0.005. The reader rounds to the real decimals of the percent. At 2.375 the reader refuses two decimals and the test says they would do. The doc in `results.md` ("half of the last decimal of that percent") is true of the reader, not of the test. No random result shows it, since the generator writes two decimals at most. | minor | `new.bad`: `2 of them would do`, percent 2.375, 382.203 to 373.125, the only fault in 25,000 results. | reproduced | `slack()` giving 0.0005 for 2.375 |
| 4 | **The docs do not say who chose the reading, or its cost.** That 12.46% passes for 12.5 is a choice on what "holds" means. `result.md` states it with no "(decided for the user by ...)", as the next bullet has. It is also missing from the list that the user confirms before 1.0.0, in `.ai-docs/topics/design/data.md`, "Open points". | minor | `git diff -- .ai-docs`; `data.md` is not in it | verified | the line, elsewhere in the docs |
| 5 | **Two sentences of the docs are now incomplete.** In `result.md`, the next bullets still say that the levels have two decimals under ten "so that two figures show", then one more where a level "would lose a figure". `goBack()` undoes both, and those bullets do not say so. In `results.md`, the new rule leaves out that at four decimals the test allows half a per cent whatever the percent. | minor | `result.md`, "The levels have the decimals of the least one"; `slack()`, first `if` | verified | the exceptions written there |

**A fix for row 1, tried in `shr`:** in `goBack()`, return at once when the unit is `%`, and stop at `digitsOf(reading.numbers())` in place of 0.

- Every listed case passes, the new row of 395.10 and `found.jsonl` included. The general test finds no fault in the 472 results.
- Points more than 25% off return to 16, as without `goBack()`. Levels more than 10% off fall from 132 to 93; without it they are 72.
- It needs two rows in `verdicts.jsonl`: one with a small level such as 0.583, one in points such as 91.5 to 91.0.

**1. Does the reader accept something false?** By that reading, no.

- I checked `docs.jsonl` with a separate program (`chk.py`, whole fractions, from the written levels alone): 100,000 inputs, with things, three things with a small level, trends, pairs, `%` and `ms`, 13 percents, `digits` 0 to 4 and left out. The arithmetic of pairs is not checked, since they have no verdict.
- No written difference fails its own subtraction, and no "too little" reads as reaching the rule.
- One "holds" reads just under it: 0.1168 to 0.2335 for a rule of 100, at four decimals. HEAD writes the same, and the doc allows it: a whole percent has no decimal there.
- Against HEAD, 66 go from refused to taken and none from taken to refused. Another 18 are taken in other words, 4 of them by `goBack()`, and 37 are refused with other advice.

**2. Is the test blind where HEAD's saw?** Only to refusals, and only for a percent of two decimals or more.

- There, a share between 0.005 and 0.05 under the rule was a wrong refusal for HEAD's test and is a right one now. That is the choice made, and it is narrower than the change I first objected to.
- With HEAD's test, the new reader has 5 faults in 25,000 results, at 9.25 (3), 7.25 (1) and 2.375 (1). With one decimal or none, the two tests agree.
- For accepted decimals the new test is equal or stricter everywhere.

**3. My first six findings**

| First finding | Now |
| --- | --- |
| 1. The refusals were still there | answered: 6.933 to 6.067 with 3 decimals, and 44 to 45 with none, are taken |
| 2. The test was changed to let them through | answered for 12.5 and 2.3, where the tolerance is HEAD's; the rest is the choice above |
| 3. No test held the reader | answered |
| 4. Decimals once taken were refused | answered: none in 100,000 inputs |
| 5. The doc said the fault was gone | answered: it is, and the rate with no source is out |
| 6. The order of the checks | answered |

| Put back | What fails |
| --- | --- |
| `digits.go` at HEAD | In `verdicts.jsonl`: "points at the limit of a percent with a decimal", "points at the limit, whose whole levels say it", "a whole share, by fewer decimals than the levels ask". In `found.jsonl`: "... that three decimals say as well", "... that whole levels say as well", "a share with a decimal, where levels with fewer decimals give it whole" |
| no `goBack()` | "a whole share, by fewer decimals than the levels ask", and "a share with a decimal, ..." of `found.jsonl` |
| tolerance at 0.05 | "a percent of two decimals, that one decimal of the levels falls under", of `found.jsonl` |

- Runner-up: leave `goBack()` out, and accept "−12.5%" beside `395.100;345.715;0.318`. Nothing false is said, and the levels stay close to the runs. It loses because `results.md` promises a decimal in a share "only where no levels give the whole one", and HEAD's test did find that broken. The bounded version keeps most of both.
- Right as it is: the whole suite passes in `new`. With `return 0` at four decimals in `finest()`, four lines of `found.jsonl` fail, so that branch is held.
- Right as it is: `goBack()` never runs on typed `digits`, never leaves decimals that hide something, and puts its start back when it finds none.
- Right as it is: the comments of `finds()`, `finest()` and `goBack()` say what the code does, and the part on the full stop is as I first read it.
- Not checked: `faults.py`, the fast checks and the linters were not run.

## Brief 3

Third reading, short: only the lines written after your second one. The change is now a local commit on the same branch, in `the worktree`. Your copy `r2/new` is the code as you last read it, so `diff -r` of its `internal/` and `results/` against that folder gives exactly those lines. The bar and the rules of the machine are the same: nothing written in that folder, one command at a time under the ceiling, nothing longer than two minutes, no stash, no commit, no git command that changes something.

The lines:
- `internal/result/digits.go`: `goBack(least)` never goes under the decimals of the least level, `least := digitsOf(levels, runs)` in `setDigits()`, and does nothing where the unit is `%`; its comment.
- `internal/result/testdata/verdicts.jsonl`: three rows, "points that round to a percent of two decimals, as they are written", "a share with a decimal, where whole levels would write a small one twice as large", "points that stay as they are, beside a share of another that is not whole".
- `results/levels_test.go`: `slack()` worked out for a percent of any number of decimals.
- `results/refusal_test.go`: `stop` among the refusals that name their measure.
- The docs: in `.ai-docs/code/internal/result.md` the bullets "What is written stands on the side of the rule", "A share has one decimal more" and "The levels have the decimals of the least one"; in `.ai-docs/code/results.md` the paragraph on the three rules with no source but the code; in `.ai-docs/topics/design/data.md`, "Open points", the entry that the user confirms before 1.0.0.

Questions, each with evidence anyone can rerun:
1. With `digits` left out, does the reader still write a level or a difference much less exact than HEAD does, or say anything false? Try your inputs of the second reading again, trends and three things with one small level included, and points.
2. Does `slack()` agree with the reader for a percent of none, one, two, three and four decimals, in `%` and in a unit, and is it anywhere wider than HEAD's 0.05 or half a point?
3. Does a listed row fail when each of the two bounds of `goBack()` goes, one at a time?
4. Is any sentence of those docs, or of the comments, not what the code does?

The same table as before, or one line that says you found nothing.

## Reply 3

- Given: the commit `587b8234`, the list of new lines, and the bar. `diff -r` against `r2/new` gives those code and test lines and no others. While I worked, `faults.py` of the report changed in the worktree (`git status` shows it modified, not by me); I did not read that change.
- Tools: Read, Bash, WebSearch, SubagentHandback (Read and WebSearch not used).

**Ready with fixes.** The rows hold both bounds, and nothing false is said. But the lower bound of `goBack()`, which I proposed, brings back a fault that the general test reports. I had not found that when I proposed it.

Copies and inputs are in `r2/`. `t3` is the code of today, `t3nofloor` and `t3nounit` are `t3` with one bound taken out.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **The reader and the general test now disagree on a share with a decimal, so a random run can turn red.** Means of 7.637 and 4.773 ms, rule 5, are written "−37.5%". One decimal gives 7.6 and 4.8, "−37%", whole. The reader stops at two, the decimals of the least level. `levels()` still wants the whole one: `1 of them give each share whole`. It shows only where whole levels happen to say the same "37.5%" too, so it is rare. HEAD has the same fault; the version of my second reading did not. | important | `own.py` builds 11 such results in `own.jsonl`. `go test -run TestZZTexts ./results` in `t3`: `TRIED 11 BAD 11`; in `new`: `BAD 0`. In 340,000 random seeds I met none. Runs: `7.64,7.64,7.63` and `4.78,4.77,4.77`. | reproduced | `t3` passing `own.jsonl` |
| 2 | **`results.md` says something that is no longer true.** Its table, line 213, says that the decimal of a share "stands only where no levels give the whole one". The bound breaks that by design: the new row writes "+1.5%" where 120 and 122 give "+2%". The entry of `data.md`, "the decimal of a share that no whole one gives", is what the user will confirm, and has the same gap. | important | `whole.py` on `docs3.jsonl`: of 288 shares that end in .5%, 230 have other levels, from none to four decimals, that give them whole. | reproduced | the exception written in both |
| 3 | **At four typed decimals, `slack()` is wider than the reader for a percent with decimals.** The test allows half a per cent there, whatever the percent. The reader rounds to the decimals of the percent, and allows 0.05 for 12.5. So the test calls some right refusals wrong. The new paragraph of `results.md` says the test has this rule "by the same steps" as the code, and at four decimals it does not. It is older than this change: HEAD disagrees too. | minor | `four.jsonl`, 20,000 results with levels under 0.4 and `digits` 4: 139 faults in `t3` (12 at 12.5 in `%`, 127 at 120.5 in ms), 182 in `head`. Example: 0.04675 to 0.05263, rule 12.5. | reproduced | `slack()` giving half a per cent at four decimals only for a whole percent |
| 4 | **A small level can still be written twice as large, where the runs are whole.** A mean of 0.5 ms, beside 135.75 and 102.5, is written "1"; HEAD writes `135.8;102.5;0.5`. The floor is `digitsOf()`, which never passes the decimals of the runs, so for whole runs it is 0. The doc's "Never under those" is true to the letter, but its example, 0.583, suggests more than the code does. | minor | `whole1.jsonl`, runs `135,136,136,136`, `103,102,102,103`, `0,0,2,0`, rule 10: `t3` gives `136;103;1`. | reproduced | the same input written as HEAD does |

**A fix for 1 and 2, not tried:** give the general test the same limit, so that it asks for a whole share only from the decimals of the least level up, add one line of `own.jsonl` to `found.jsonl`, and write the exception in `results.md` and `data.md`. The other way is to drop the floor, which brings back the 0.583 written "1".

**1. Exactness and truth, with `digits` left out**
- Nothing false. The general test read 60,000 new results, with trends, small levels and points (`docs3.jsonl`): 0 faults.
- Against HEAD, on `docs2.jsonl` (100,000): 194 results change, where 472 did at my second reading. In 29 of them a level is more than 5% further from the truth than HEAD's; the ones I looked at are row 4.
- On `docs.jsonl` and `docs3.jsonl` no level is more than 2% further off. In `docs2.jsonl` and `docs3.jsonl` every change comes from `goBack()`; in `docs.jsonl` one does, and the rest come from the limit of the rule.

**2. `slack()` against the reader**
- On 60,000 results at the limits (`docs4.jsonl`), percents of none to four decimals, `%` and ms, `digits` 0 to 4: 5 disagree, and all 5 are about four decimals of the levels, which is row 3. Below that, they agree everywhere. My case of 2.375 is answered.
- It is nowhere wider than HEAD's: 0.05 at most below four decimals, and half a per cent at four or for a share, as HEAD had.

**3. The two bounds, taken out one at a time.** Each makes `TestReadingSaysWhatIsListed` fail:

| Bound taken out | Row that fails |
| --- | --- |
| the floor | "a share with a decimal, where whole levels would write a small one twice as large" |
| the unit `%` | "points that stay as they are, beside a share of another that is not whole" |

**4. Docs and comments.** Wrong or incomplete: rows 2, 3 and 4. The comments of `goBack()` and `slack()`, the three bullets of `result.md` and the new entry of `data.md` on 12.46% say what the code does.

- Runner-up: no floor. It keeps the promise of `results.md` whole and the general test green. It loses because it writes 0.583 ms as "1".
- Right as it is: both packages pass in `t3`. `stop` belongs in `refusal_test.go`, since the check runs once the measure is known.
- Not checked: `faults.py`, the fast checks and the linters were not run.

## Brief 4

Fourth and last reading, one question. The change is the local commit `1ed65878`, in the same folder; your copy `r2/t3` is what you last read, so `diff -r` of its `internal/` and `results/` against the folder gives the new lines. The rules of the machine are the same: nothing written in that folder, one command at a time under the ceiling, nothing longer than two minutes, no stash, no commit.

What changed since `r2/t3`, all in answer to your last table:
- The reader, `goBack()`: it looks for fewer decimals only while each level shows two significant figures or is exact (`figures()`). It replaces the floor of the least level.
- The general test, `owes()` and `shows()` in `results/levels_test.go`: a share must be whole only where fewer or more decimals give it so and each level still shows two significant figures or is exact. The test works it out by its own arithmetic, and calls nothing of the reader. Here the test asks for less than it did on main; the session that the user delegated decided it, so that the test asks for the written rule and no more.
- The general test, `slack()`: at four decimals of the levels it is half of the last decimal of the percent, no longer half a point for every percent.
- Rows in `verdicts.jsonl`, results in `found.jsonl`, and the docs.

**The question: which wrong result passes the tests now and did not pass before?** "Before" is the general test of main (d146086f) and that of `r2/t3`. "Wrong" is a level, a difference, a share or a refusal that breaks what `.ai-docs/code/internal/result.md` says. So look for a reader, right or with a fault planted in it, whose output is wrong, that the tests of main or of `t3` would stop and these let through. Use your inputs of the earlier readings, `own.jsonl`, `docs2` to `docs4`, `four` and `whole1`, and new ones where a level loses a figure.

Answer with each such result, the input whole and what each version of the test says of it, or with one line that says you found none and what you tried. Nothing else is asked: leave out anything that main already does and these lines do not touch, or give it in one line at the end.

## Reply 4

- Given: commit `1ed65878` and one question. Tools: Read, Bash, WebSearch, SubagentHandback (Read and WebSearch not used).

**Found one class of wrong result that passes now and did not before.** The reader as committed is right on it. A reader with a fault planted writes it wrong, and your whole suite stays green.

**The cause.** `result.md` asks for two figures only on the way down: "The levels first take more decimals, if one of them gives it whole, then fewer, as long as each level shows two figures or is exact". `owes()` applies `shows()` to every number of decimals, on the way up too. So where one decimal more gives the share whole, but a small level still shows one figure there, the test no longer asks for it.

**The planted fault** (`r4/m_now`): after `goBack()`, `setDigits()` drops the last decimal where a level shows one figure with it, unless that hides something. That is the same mistake as in the test, made in the reader. `go test ./internal/result ./results` passes for both packages.

**The two inputs, whole** (`r4/two.jsonl`):

```json
{"kind":"things","measure":"Reads in time","unit":"ms","phrase":"in the part of the reads","each":{"one":"run","many":"runs"},"conditions":[],"statistic":"mean","rule":{"apart":false,"percent":5},"things":[{"name":"n0","runs":[40,40,40,39,39,39]},{"name":"n1","runs":[27,27,27,27,26,26]},{"name":"n2","runs":[1,1,0]}]}
{"kind":"things","measure":"Reads in time","unit":"%","phrase":"in the part of the reads","each":{"one":"run","many":"runs"},"conditions":[],"statistic":"mean","rule":{"apart":false,"percent":5},"things":[{"name":"n0","runs":[22,22,23]},{"name":"n1","runs":[15,15,15]},{"name":"n2","runs":[1,1,0]}]}
```

| Input | Right reader (yours) | Reader with the fault | Test of main | Test of `t3` | Test of now |
| --- | --- | --- | --- | --- | --- |
| ms | `39.5; 26.7; 0.7`, "−32%", "−98%" | `40; 27; 1`, "−32.5%", "−98%" | stops: `1 of them give each share whole` | stops, the same words | passes |
| `%` | `22.3; 15.0; 0.7`, "−7.3 points", "−21.6 points" | `22; 15; 1`, "−7 points", "−21 points" | stops, the same words | stops, the same words | passes |

- What it breaks in `result.md`: the ms result has a share with a decimal that one more decimal gives whole; the `%` result breaks "Points ask for a decimal more too". In both, 0.667 is written "1".
- It is a class, not two cases. Of 204 results of this shape (`up.jsonl`), the faulty reader fails 100 under the tests of main and of `t3`, and none under the test of now.
- It is rare. In 60,000 random seeds the faulty reader met none, under any of the three tests. So a random run of main would seldom have caught it; a listed result is what holds it.

**A fix, tried.** One decimal past those of the runs is always owed, since the reader always tries it on the way up; `shows()` stays for the fewer ones. In `owes()`:

```go
last := text.places() + 1

return text.Digits == nil && (digits == last || digits < last && text.shows(digits))
```

- With it, the faulty reader is stopped on both inputs and on the same 100 of 204.
- Your reader passes the whole suite, the 204, and the 14,812 results below: 0 faults.
- Add the ms input to `found.jsonl` and to `verdicts.jsonl`. The row in `verdicts.jsonl` stops this fault by itself, whatever the general test asks.

**What else I tried, and found nothing.** I ran 14,812 results: all of `own` and `whole1`, 700 each of `docs2`, `docs3`, `docs4` and `four`, and 12,000 new ones with small levels that lose a figure (things and trends, `%` and ms, runs of 0 to 3 decimals). On each I ran the reader as it is and 16 planted readers, under the three tests, 251,804 evaluations in all (`r4/an.py`):
- 6 readers that force 0 to 5 decimals where nobody typed them. Only the class above came out: 31 evaluations that main and `t3` stop and now does not.
- 5 that refuse a typed number of decimals, 0 to 4, whatever it says, and 5 that accept it even when it hides something. No wrong refusal and no false acceptance passes now that was stopped before.
- In every other difference between the tests, the reader says what yours says, and the older test objected to a refusal that `result.md` calls right: the percent of two decimals or more, and four decimals of the levels.
- Not covered: pairs and outcomes, which have no share, and faults in the verdict itself, which these lines do not touch.
