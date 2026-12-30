<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Incident decimals of pairs, 2026-12-30

- Skill: `/sre-indaga`
- Commit: `c897ed62`, in the worktree `decimals-of-a-quoted-difference`
- Severity: SEV 2. The fault is on the default branch, and turns its unit tests red by chance: it stopped a check before a push on 2026-12-30.

Asked of the session `manager-sessioni-claude`, which answers on the user's delegation:

| Asked on 2026-12-30 | Recommended | Answer |
| --- | --- | --- |
| The fix: A, the reader counts the decimals of the runs; B, the test counts as the reader does; C, wait for the user's decision on `internal/result` | A | **A** |
| The tests: three rows of data; or also the check of the general test for too few decimals, asked of pairs | the rows alone | **The rows alone:** the check is other code, in a package that the user may remove |
| An ADR | none | **None** |
| The line for the bar of a skill, in "Root cause" | add it | **Waiting for the user:** the session brings it to them |

Words used here. *The reader*: `internal/result`, which reads a result and writes its words. *The general test*: `FuzzEveryWordIsTrue` of `results/`, which gives the reader 8,000 random results at each run and works out by itself what is true. *Pairs*: the kind of a result that measures two things together, run by run; what it says is the difference of each pair. *Red*: failed. *Seed*: the number that a random result is made from.

## Summary

- The reader wrote "−1.3 hours, the mean of 4 pairs, from −2.0 to −1.0" where the mean is −1.25. Who subtracts 1.0 from 1.3 finds 0.3, and 0.25 was measured: a fifth more. The rule allows less than a tenth (ADR 0153).
- The reader is wrong, and the test is right. Of pairs, the reader counts the decimals of the differences, −2, −1, −1 and −1, which have none. The runs, as 10.9 and 8.9, have one.
- No published result is wrong: none is of pairs. The harm is a red by chance, about one run of the general test in 160.
- The fix is written and tried in a scratch copy, and nothing in the code has changed yet. A nearby fault stays open: a run typed "10.0" is read as 10.
- **For the user, who has still to decide on `internal/result`:** to keep, this fix costs five lines more in one file of it, 16 written and 11 taken away, and three rows of data. If the package goes, it goes with it, and nothing else changes.

## Impact

- **The checks:** each run of the unit tests can go red with no fault in its change, on a pull request, on the default branch or before a push. Measured: 9 random results of 11,806,417, beside the one that began this, so 0.0008 in a thousand. A run tries 8,000, so one run in about 160 is red (between 87 and 359, at 95%). "The count" of the sources has each range and each red seed.
- **The words:** a result of pairs says fewer decimals than its runs allow when each difference is by chance simpler than the runs. That is so with `digits` typed and without. About 1 result of pairs in 50 has such differences (1,256 of 65,889), and most of them still pass the rule of the tenth.
- **Published results:** none. The 856 of `published.jsonl`, the 92 of `drawn.jsonl` and `results/monados.json` hold no pairs. Of the 45 signed ones one is of pairs, and it says the same with the fix.
- **Since when:** the cause since 2026-12-25, the red since 2026-12-29. Nothing was lost.

## Way back

None needed: no system runs this code. Until the fix is in, a red of the general test is this fault when three things are true together: its result is of kind `pairs`; it says "others tell more of the difference" or "two values side by side that give another difference"; and each second run less its first has fewer decimals than the runs, as 8.9 less 10.9. Then run the tests again, and they try other results. Any other red is another fault.

## Timeline

Times are those of the commits and of the files, at +01:00.

| When | What | Source |
| --- | --- | --- |
| 2026-12-25 13:07 | The reader is written. Its limit is one decimal past "those of the runs", and of pairs it takes the differences for the runs | `5163b24f`, `mostPlaces(runs)` in `internal/result/digits.go` |
| 2026-12-25 17:30 | The general test is written. It counts the decimals of the runs as they were given, `places()`. Nothing compares the two yet | `f35276bb`, `results/levels_test.go` |
| 2026-12-29 18:56 | The rule of the tenth comes in (ADR 0153), and with it the check "others tell more of the difference". From here the fault can turn a run red | `2481a2a8` |
| 2026-12-30 06:38 | A check before a push goes red, on a commit that does not touch Armorer, and again with the same start | two logs that the session `manager-sessioni-claude` keeps, not in the repository. Their line: `FuzzEveryWordIsTrue/seed#6417`, "others tell more of the difference at "1 decimals"" |
| 2026-12-30 06:41 | Done again in a scratch copy of `c897ed62` | this run |

## Root cause

**The trigger:** the result at `RESULTS_START=6893268372970952666`, `seed#6417`. **By hand:**

| | Pair 1 | Pair 2 | Pair 3 | Pair 4 |
| --- | --- | --- | --- | --- |
| First thing, hours | 10.9 | 10.5 | 10.4 | 10.3 |
| Second thing, hours | 8.9 | 9.5 | 9.4 | 9.3 |
| Second less first | −2.0 | −1.0 | −1.0 | −1.0 |

The mean is −5 ÷ 4 = −1.25. The sentence says the mean, the least and the largest difference:

| Decimals | It says | From the mean to the largest | Off, of 0.25 measured |
| --- | --- | --- | --- |
| 1 | −1.3, −2.0, −1.0 | 0.3 | 20%: refused by the rule of the tenth |
| 2 | −1.25, −2.00, −1.00 | 0.25 | 0% |

**Why, one step at a time:**

1. Why "−1.3"? The reader stops at one decimal, and takes a typed `digits` of 1 too. *Reproduced.*
2. Why does it stop there? Its limit is one decimal past those of the runs (`takes()`, `setDigits()`), and it finds that the runs have none. *Verified:* `internal/result/digits.go:202`, `:298` and `:452`.
3. Why none? `numbers()` gives it the runs of the group, and of pairs those are the differences (`differences()`, `judge.go:165`). An exact fraction keeps no final zero: 8.9 − 10.9 is −2, not −2.0. *Verified.*
4. Why does that matter only at times? Most differences keep the decimal of their runs. With 9.4 in place of the last 9.3, the last difference is −0.9, and the reader says "−1.23, from −2.00 to −0.90": two decimals, from runs measured just as finely. *Reproduced.*
5. **The root:** the decimals that a study measured with are kept nowhere. The reader keeps the value of a run alone, and works its decimals out again from a value, wherever it needs them. Of pairs it does so from the differences, which were never measured: the word "runs" names both. The documents mean what was measured, "never more than the runs have" (`.ai-docs/code/internal/result/verdict.md`), and the schema says that typed `digits` are refused where a difference is "a tenth or more away where other decimals do better".

**How far the fix goes down.** It takes the decimals from the values of the runs, no longer from the differences. That removes every red that was counted, and the false sentence of this incident. One step is left: a run typed "10.0" is read as 10. Pairs of 10.0 and 8.0, 9.0, 9.0, 9.0 still say "−1.3" with the fix, *reproduced*, and the general test, which counts in the same way, sees nothing. "Fix" says why that step is not taken here.

**Is it all of the cause of the red?** This predicts that only pairs whose differences have fewer decimals than their runs are red. Tried: 1.2 million random results with no filter, 65,889 of them pairs that the reader took. Two were red, and both have the cause. That is shown for pairs alone: 16,000 results of every kind were green, which is too few to say that no other kind has a red as rare.

**Why the tests did not see it before:**

- The general test sees it only when the differences are all simpler than the runs, and the mean then rounds a tenth off: 10 in 11.8 million.
- Its check for too few decimals asks it of `things` alone (`page_test.go`, `decimals()`). Asked of pairs too, with the decimals that their level needs, it finds the cause in 12 of 100,000 results today, more than one run in two, and none with the fix.
- No row written by hand has pairs with decimals whose differences have none.

**The skill that let it pass:** `/implementa`, in the two works of 2026-12-25 and 2026-12-29. Its bar asks for inputs on both sides of each limit, and does not say that a limit may be taken from the wrong number.

**The proposal,** for the user: in `.claude/skills/revisiona/checklist.md`, section "Tests", which `/implementa` reads too. *Waiting for the user.* No case of an evaluation goes with it: `/revisiona eval` has none yet (`.ai-docs/evals/README.md`).

> - A limit taken from a value that the code worked out, as a difference or a mean, is tried with one simpler than what it was made from: 10.9 less 8.9 is 2, and has no decimal.

## Detection

- **What told the owner:** the general test, in a check before a push, five days after the cause and half a day after the check that can see it.
- **What should have:** a row by hand, on the first day.
- **No earlier red was found:** the 17 failed runs of `ci.yml` since the check came in, from 2026-12-29 18:02 to 2026-12-30 05:15 UTC, on the default branch and on pull requests, do not name this test in their failed jobs.

## Fix

Drivers, in order: a piece met alone is true (ADR 0103); the tests are red only for a fault (principle 14); the smallest change, since the user has still to decide whether all of `internal/result` stays (principle 10).

| Option | True | Red only for a fault | Size |
| --- | --- | --- | --- |
| Status quo | no: "−1.3" for −1.25 | no: one run in 160 | none |
| **A. The reader counts the decimals of the runs as they were given** (chosen) | yes: the ten red results are green, *reproduced* | yes | one function changed and three uses of it |
| B. The test counts those of the differences, as the reader does | no: "−1.3" stays, and nobody sees it | yes | one function of the test |
| C. Go back to before the rule of the tenth | no: the cause is older | yes | 56 files, and 220 published results lose the decimals that ADR 0153 gave them |
| D. The generator makes no such pairs | no: it hides it | yes | a few lines |
| E. Each run keeps its decimals as typed, "10.0" as one, and the limit is taken from those | yes, and of "10.0" too, if a final zero was measured | yes | a member of the public `Number`, its reading, the same function, and `places()` of the test. One published result would say "86,780.0" and "2.0" |

- **A wins** on the first driver, where B, C and D all lose. It is as small as B.
- **The case for B, the runner-up:** it changes no word that the reader writes, and pairs are published nowhere. If `internal/result` is cut down, A was work for nothing. It loses because it makes the test agree with a false number, which is worse than no test.
- **Why not E, which goes one step deeper:** a final zero does not prove a measure. The published result above is typed 86780.0 and 2.0, and it counts the fragments of a file: E would say "86,780.0 fragments" of whole things. It is also the larger change, in a package that may go. E wins if the contract comes to say that a final zero was measured. A does not stand in its way: E changes the same function.
- **Its door:** two ways. No version is released and no program calls the reader. Results of pairs may say one decimal more, as "−2.0" for "−2", and a typed `digits` that warps them is now refused, "write 2".
- **No ADR:** ADR 0153 and the schema already say this rule. The fix makes it hold of pairs too.

**Actions:**

1. **The reader.** In `internal/result/digits.go`, `mostPlaces()` reads the runs of the result as they were given, `reading.Result.all()`, and `takes()` and `setDigits()` use it in their three places. `digitsOf()` no longer takes the runs. The tried change: `source/fix.diff` in the folder of this report, `git apply --unidiff-zero -p1` from the root of Armorer.
2. **The rows** of "Regression test", which the same file holds.
3. **The document.** In `.ai-docs/code/internal/result/verdict.md`, "The levels have the decimals of the least one": say that the runs are those that were measured, and that the differences of pairs may have fewer decimals.

**Left open, on purpose:** whether a final zero counts as measured. It is now in "Open points" of `.ai-docs/code/internal/result.md`, with the row that settles it. Of the 856 published results 83 lose a zero so, and none of them breaks the rule of the tenth.

## Regression test

Three rows of data, in the unit tests. Each was seen red on `c897ed62` and green with the fix, and each is the only one that fails when one of the three uses is put back as it was:

| Row | File | It wants | Without its use of the fix |
| --- | --- | --- | --- |
| the decimals of pairs whose differences are whole | `results/testdata/found.jsonl` | the found result, whole: `digits` 1 refused | `takes()`: "others tell more of the difference" |
| pairs of one decimal, whose differences are whole | `internal/result/testdata/sentences.jsonl` | "−26.33 ms, the mean of 3 pairs, from −27.00 to −26.00" | the loop of `setDigits()`: "−26.3 ms … from −27.0 to −26.0" |
| pairs of one decimal, whose differences are one whole number | `internal/result/testdata/sentences.jsonl` | "−2.0 ms, the median of 3 pairs, each −2.0" | the start of `setDigits()`: "−2 ms … each −2" |

With the fix, all the tests of `results/`, `internal/result/`, `internal/register/` and `cmd/generate/` pass, those of `results/` from the start that was red. The count of `source/count_test.go`, run again on five million of the same results and on the five red seeds of the others, finds none red.

**What no row holds:** the general test still does not ask pairs for too few decimals. The three rows hold the three places that this fix changes, and not a new one.

## Lessons

- **Went well:** a red says how to do it again, and it was done again in a minute. The test works out what is true from the runs, and never asks the reader: a test that shared the reader's helper would have agreed with it.
- **Went badly:** the fault was seen by chance. A check that looks at `things` alone left the common form of the cause, too few decimals, out of sight. It is left so by the answer above.
- **Where test and reader agree, no test is red:** both read "10.0" as 10. The draft of this report put that aside as another matter, and the critic showed that the same false sentence is still written.
- **Luck:** no study publishes pairs yet.

## Independent critique

- Level: normal, because it is an incident of SEV 2, whose fix touches no part that `.ai-docs/overview.md` calls critical.
- Critic: `.claude/agents/critic.md`, once, with an empty context.
- Count: 9 findings: 9 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 167,689 tokens, 9.3 minutes.
- The brief and the reply, word for word but for the paths of the machine: `.ai-docs/reports/incidents/2026-12-30-decimals-of-pairs/critique.md`. **No critic read what changed after it.**

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted, important: the root is one step deeper than the draft said, and option E was missing. The root, the options and "Left open" say it now. A stays the choice | the critic's test run again: "−1.3 ms" for −1.25 with the fix. E tried in a scratch copy: one of the 856 published results changes its words | `held:` `.claude/skills/sre-indaga/SKILL.md`: "ask why until the answer is in the repo" and "every real option" |
| 2 | Accepted, important: the draft named the check and did not say why it is left out. The answer of the delegated session is in the report, and what stays unseen is in "Regression test" | its patch run again on 100,000 results: 12 red today, none with the fix | `work:` the choice was asked, and its answer came after the draft |
| 3 | Accepted, important: the number is 12 in 100,000. The draft had tried a weaker form of the check, which asked for one decimal, and did not say so | the same run | `held:` `.claude/skills/sre-indaga/SKILL.md`: "Evidence names its source" |
| 4 | Accepted, important: the line is in "Root cause", word for word | the report | `work:` it had been sent to the session and was not yet in the draft |
| 5 | Accepted: "Is it all of the cause of the red?" says that it is shown for pairs alone | its arithmetic | |
| 6 | Accepted: the ranges and the seeds are in "Sources", and the trial counts what the reader takes | run again: 21,996 taken of the first 400,000, and the same five red seeds of six million | |
| 7 | Accepted: every failed run since the check came in was read, on pull requests too | the logs of the failed jobs of the 17 runs, searched for the test and for its two messages | |
| 8 | Accepted: "Way back" asks for the sign of the cause too | the two messages are those of any wrong decimals | |
| 9 | Accepted: the timeline quotes the line, and says that the logs are not in the repository | the two logs | |

No new proposal comes from the two `held:`: each line is there, and the draft did not follow it.

### Rebuttal

None: no finding was rejected.

## Sources

Read or run on 2026-12-30:

- The code and the documents at `c897ed62`: `internal/result/digits.go`, `judge.go`, `read.go`, `contract.go`; `results/levels_test.go`, `page_test.go`, `truth_test.go`, `given_test.go`, `random_test.go` and `result.schema.json`; the documents of both folders; ADR 0153; the principles and the checklist. The history of both folders, `5163b24f`, `f35276bb` and `2481a2a8`.
- The Figma file, through its MCP server, read only: the pages match the inventory of `.ai-docs/topics/design.md`; Strategic Foundations, Visual Alignment and the five cards of Color Specification. Nothing in it speaks of this fault.
- **The count,** by `source/count_test.go`. Ranges of `START` and `MANY`, today's reader:

| From | Results | Read | Red seeds |
| --- | --- | --- | --- |
| 1 | 400,000 | every pair | none |
| 1,000,000 | 400,000 | every pair | none |
| 6893268372970946249 | 400,000 | every pair | 6893268372970959083, the one that began this, and 6893268372971028386 |
| 10,000,000 | 2,500,000 | those with the cause | 12365201 |
| 30,000,000 | 6,000,000 | those with the cause | 30586982, 31168059, 31669813, 31949080, 34525306 |
| 6893268372970952666 | 2,500,000 | those with the cause | the two above, 6893268372972655079 and 6893268372972850693 |

- The last range covers most of the third, so the distinct results are 11,806,417, and the red ones 10. The interval is that of Poisson for the 9 found by the count.
- The failed runs of `ci.yml`, through `gh`, read only.
- Tools: Go 1.27.5, as pinned; Python 3 and Git of the machine. Every trial ran in `<scratch>`, copies of the commit outside `<repo>`, with a limit on its memory and time.

Not verified: the whole unit tests and the lint of the repository with the fix, which `/implementa` runs, and the tests that need the browser. Whether a study will publish pairs is not known.
