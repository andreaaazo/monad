<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the general test, 2026-12-25

- Skill: /implementa
- Commit: `test(armorer): read the claims of random results`, on the branch `test/read-the-claims-of-random-results`, over piece 6, `8ed0a11c`, `test(armorer): try the schema and the reader on random results`.
- Answers: piece 6b, the second half of piece 6 of `.ai-docs/reports/designs/2026-12-24-result-contract-2.md`, "Plan". The first is `.ai-docs/reports/reviews/2026-12-25-implementation-random-results.md`.

Words used here: as in the report of the first half. A *level* is the median or the mean of a group of runs. A *verdict* says whether a difference holds, by the rule of the study. A *share* is a difference in per cent of the first level.

## Agreed

- Piece 6b: a test that stops a false verdict, on random results, and does not repeat the rules of the code. Tried with faults planted in the verdict and in the reader, the decimal of a share ("+12.5%", decided on 2026-12-25) among them, and the report says which survive.
- Level: full, with one review for both halves, as the report of the first says.
- **It has 883 lines to read**, documents and data apart.

## Points

| # | Point | Files | Proof |
| --- | --- | --- | --- |
| 1 | Done. `FuzzEveryWordIsTrue`: each level, difference and verdict worked out again from the numbers alone, and what the reading says read against them | `results/truth_test.go`, `results/scan_test.go` | of the 866 faults of one word in the verdict that build, 731 fall on it alone, and the other 135 say nothing false in what a verdict reads; below |
| 2 | Done. The levels: who rounds the two and subtracts them finds what is said, with each number of decimals | `results/levels_test.go` | the faults of `digits.go`, below |
| 3 | Done. The decimal of a share | `results/levels_test.go` | without it, 51 of 8,000 results fall; with it wherever it can stand, 9; each is a line of the fixed list too |
| 4 | Done. A refusal is right and has a way out: the test does what it says | `results/levels_test.go` | "no way out" falls on 148 faults, "decimals that would do" on 26 of the verdict |
| 5 | Done. The fixed list, 34 results more | `results/testdata/found.jsonl` | each line falls on the fault it is named after |
| 6 | Done. "The general test", what it does not see | `.ai-docs/code/results.md`, `internal/result.md` | read |

**What differs from the draft, and why.**

- **It works out whose each level is.** The trial gave the difference of a pair to its first thing, and nothing fell.
- **It reads the levels.** The draft read the words alone, so a share that the two levels do not give passed: the decimal of a share, decided after the draft, had no general test.
- **It reads a trend,** its two ends, its missing values and "most". The verdict of a trend, piece 5b, came after the draft.
- **It reads the refusals.** The draft counted them and went on. Now the test does what the refusal says and wants a verdict, and where the study asked for no decimals it wants none of those that the reading tries last to do.
- **It wants the form that the contract promises:** a share where there is one, the thousands parted. A difference said in the unit in place of a share is true and still not what a page may expect.
- **It gives no name to the texts that nobody reads yet:** the draft decoded the title, the words and the conditions for pieces 7 to 9. They come with their readers, and "The lines of each piece" says so.

Doors: two-way. No code that ships changes.

## Mutation trial

A subagent in its own copy, on a form of the test that passed everything I had planted. It was asked for what a tired engineer gets wrong and no change of one word gives. **It made six faults, and all six survived the random results on three starts.** The listed cases see all six. **All six are red now on the random results alone,** each planted again by `source/faults.py` of the first half, and each is a line of the fixed list.

| # | Fault | Why it passed | What changed | Results of 8,000 that see it now |
| --- | --- | --- | --- | --- |
| 1 | the ends of a trend are of three values, whatever the claims say: "+20 ms" where it is mixed | every random trend had three | `ends` of three or four | 50 |
| 2 | a phrase with the place of its unit is refused as having none | the test believed the name of the refusal | `breaks()` works the rule out | 1,055 |
| 3 | marks with no value count as values of the ends: too few are taken, and `Judge()` can stop the program | one missing value at most | up to two, on fewer marks; `hasEnds()` | 55 |
| 4 | what hides asks for no decimal more: a right result refused, "write 1" | any refusal with a way out passed | `hopeless()`: the decimals that the reading tries last must not do | 21 |
| 5 | the difference of a pair is given to its first thing | nobody read whose a level is | `measured()` wants the name and the runs | 410 |
| 6 | a share stops at four decimals: "+10.0000%" of an unclear 9.99999% | almost no difference so near the rule | `around()` goes to a hundred thousandth | 4, on one of the two starts tried |

It named five things more, and each is answered:

| What | Answer |
| --- | --- |
| "+12 mw" passes for MW: the unit was compared in any case | in its own letters: 95 results see it |
| a miss always told as a share passes | told as the larger of the two that the rule asks: 41 results |
| a thing whose `said` is its own `name` is refused, unseen | `isNamed()` works the rule out: 49 results |
| the test refused what is right with runs of five decimals | it tries one decimal more than the runs have |
| the test refused a right refusal, and an Arabic name with a vowel mark | `breaks()` has five rules, not two; the vowel marks of Arabic pass |

**Four more of mine came from looking for each check that no fault had ever made fail.** A thing with no value given a level of none stopped the test instead of failing it: said by name now (181 results). A pair with a level too many: the same. And no random difference started from none, since none times anything is none: `after()` makes them, and "from none, any change is enough" falls on 2. The check of the levels of such a difference is the fourth, below.

### The faults, seeded by script

`source/faults.py` of the first half plants each fault in a copy, and runs the random tests alone with no listed case, always on the results of the same start. `source/faults.txt` has the lines of this section.

**What it sees**, on the 8,000 results of start 1:

| Round | Faults | Do not build | Seen | Not seen |
| --- | --- | --- | --- | --- |
| planted by hand: those of the pieces before, their reviews and trials, and this one | 215 | 5 | 173 | 37 |
| each word of the verdict changed alone (`judge.go`, `digits.go`, `claim.go`, `ends.go`, `number.go`) | 1,277 | 411 | 731 | 135 |

**The 37 of the first row that survive.** One is a hole in every test, of the reader and older than this piece: only the first figure of a text is looked for, in the report of the first half. Three change nothing that is said, and no test at all sees them:

- "Stands equal" tells apart two values that are the same.
- "A share takes the digit more where neither is found" writes a share that the levels do not give, and such a result is refused in any case.
- "The thing of a trend keeps its name alone" loses its short name, which no verdict writes: piece 7 is the first to.

**One the fixed list alone sees,** and no listed case: the levels of a difference that starts from none, not held to the `least`. "+12 ms" would hold where 12.3 is asked. The check that sees it had never been made to fail, so it has a line now.

The listed cases of `internal/result/testdata/` see the other 32, one by one:

- **Nine on how many decimals a level has,** one more or one fewer, where what is said stays true.
- **Thirteen that a random result meets too rarely.** Three of them are lines of the fixed list, which falls on them: a trend that takes no decimal past those of its values, and the first two claims alone that give or ask the decimals. The others: "most" where another series ties in per cent alone; a miss held to what is asked as it is said; a share, points or a whole percent held to the rule in the wrong form, and one near a hundred; the percent or the `least` asked only where it is the larger; two groups of an outcome that nearly touch; a unit whose letters take more than one byte.
- **Five that no random result shows:** five digits asked, a number of 41 characters, an outcome whose runs read as none, a figure in the words, a word put in the wrong place.
- **Two on which part a refusal shows.**
- **Three on words:** "best" taken out, "shorter" for a rate, "faster" where the unit is neither a time nor a rate. A run meets each of them a few times or never: of three starts more, far apart, one sees all three, one sees two and one sees one.

**The 135 of the second row:** by name they are 129. The listed cases see 102; no test saw the other 27 in the round of the review of the verdict, which goes through them: they change nothing that a reader can see, but for one or two that have a row since (`.ai-docs/reports/reviews/2026-12-25-result-verdict.md`, "The faults that no test sees"). They are how many decimals a level has, the space before a unit, a number under none, and the words and the name of a refusal: nothing false in what a verdict says.

**Each check of the test was made to fail by a fault.** `source/faults.txt` counts by how many, but for "it has one group", which "two runs make a group" makes fail.

**The fixed list:** each of its 54 lines falls on the fault that it is named after, with no random result: `faults.py … found`.

## Surface

None: nothing listens, runs with a privilege, trusts a key or keeps data.

## Rollout

- It takes effect at the merge, and changes nothing for anyone: it is a test.
- After it, from `armorer/`: `task test:unit`.
- **A new kind of red**, as the report of the first half says: a start can find an old fault in the pull request of someone else, and the message says so.
- The signal to go back: a red of `FuzzEveryWordIsTrue` whose verdict is right, which means that the test is wrong.
- **The text of the pull request:** "Read the claims of 8,000 random results at each run, as a person with the numbers at hand would.

  The test works out each level, difference and verdict by itself, then reads what the reading says from the left. It rounds the two levels and subtracts them, does what a refusal asks for, and never asks the reading what is true.

  Tests alone: they hold the code of the ones before. The title, the words and the conditions are not read yet: they wait for the sentence and the canvases, which say them."

## Checks

- `task check` of the whole repo: green. `task test:unit` of `armorer/`: green, `results` 4.6 s and `tokens`, the slowest, 10.2 s.
- `golangci-lint`, ruff and biome of `tools/checks` on `armorer`: no issue.
- Only CI can show how a start of its own goes: the job of the unit tests of `armorer`, and its red prints the start.

## Verified

- **The code of today says nothing false on 392,000 random results**, 49 rounds in 100 s, on the final form of the test. On the form before it, 744,000 more.
- **The test had one false alarm of its own, corrected.** The first form of "decimals that would do" asked for any number of decimals, and fell 25 times in 192,000 results on refusals that are right by the contract. It asks now for those that the reading tries last. What it met on the way is an open point of `.ai-docs/code/results.md`: 10, 10, 10, 11 against 12, 12, 12, 13, by the mean, is refused with "write 2", though whole levels, 10 and 12, say "+20%" as well. Nothing false, and the way out is good: whether to say it without asking is a choice for the piece that writes the levels, 7.
- Time: the two random tests and the fixed list take 1.35 s, three times out of three, 0.15 s more than the first half alone; the whole package 4.7 s.
- **The drafts of the next pieces** were laid over the test before the trial changed it: 7 and 9 fail on the list of `seen()` alone, 8 on its own `title()` and `things()` too. "The lines of each piece" of `.ai-docs/code/results.md` says what each brings by hand. They were not laid again since.
- Tools: Go 1.27.5, golangci-lint and the formatters of `tools/checks`, Python 3, all from the machine.

Not verified:

- **That a person who reads the general test finds it clear.** The design left this open too.
- **That the reading of the test is right where it agrees with the code and both are wrong.** The same author wrote both. The signed reading and one in another language agreed with the code before (`.ai-docs/reports/reviews/2026-12-25-result-verdict.md`), and the review of this piece reads the test.

## Way back

`git revert` of the one commit. The first half stands without it.

## Independent critique

- Level: full, by the rule above. By the rule of that level the critics are those of `/revisiona`, one review for both halves.
- Critic: none in this run.
- Trial: one subagent in a copy, 8.5 minutes and 148,470 tokens: six faults, six survivors, five notes more. All eleven accepted.

### Brief

Whole in `2026-12-25-implementation-general-test/critique.md`.

### Reply

Whole in the same file.

### Verdicts

| Finding | Verdict | Evidence |
| --- | --- | --- |
| Faults 1 to 6 survive | accepted, all six | planted again: red, "Mutation trial" |
| Units compared in any case; a miss always told as a share; `owner != thing` | accepted, all three | planted again: red |
| Runs of five decimals; a right refusal and an Arabic name refused by the test | accepted, both | its concrete results pass |

### Rebuttal

None.

### To decide

None.

## Sources

Read on 2026-12-25:

- The design of piece 6 with its draft `source/6-general-test.diff`; the reports of pieces 5 and 5b and their review; `.ai-docs/code/results.md` and `.ai-docs/code/internal/result.md`; `CLAUDE.md`, `.ai-docs/principles.md`, the checklist, `.ai-docs/critique.md`; ADRs 0111, 0112 and 0118; the section "A result as data" of `README.md`.
- `math/big` and `regexp` of Go 1.27.5, in the standard library of the pinned toolchain.
- No option of a dependency joins: nothing was read for one.
