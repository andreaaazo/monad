<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the fixes of the random results of the sentence, 2026-12-26

- Skill: /implementa
- Commit: `test(armorer): hold the decimals and the parts of a random sentence`, on the branch `test/read-the-sentences-of-random-results`, over `docs(armorer): review the random results of the sentence`.
- Answers: findings 1 to 11 of `.ai-docs/reports/reviews/2026-12-25-random-sentences.md`, which says "ready with fixes".

Words used here: as in that review. The *random results* are the 8,000 that `FuzzEveryWordIsTrue` makes and reads at each run; the *listed cases* are those of `internal/result/testdata/`; *those found* are the whole results of `results/testdata/found.jsonl`.

## Agreed

- Findings 1 to 11, by the fix that the review tried, `source/fix.diff` of its folder, with the lines of `.ai-docs/code/results.md` that findings 2 and 3 name.
- The 997 faults of `.ai-docs/reports/reviews/2026-12-25-implementation-random-sentences/source/faults.py` again, since the generator changes: none of the 527 seen may be lost.
- In the folder of the review, the paths of the machine that it ran on become "the lab" and "the worktree", since the repository is public; and the script `gt`, that the others call, joins them.
- Level: full, that of the review whose findings these are (`.ai-docs/critique.md`, "The level of a run").
- `manager-sessioni-claude` answers for the user by delegation. Decided there on 2026-12-26: no second review of these fixes, if each planted fault is shown red.

## Points

| # | Point | Files | Proof |
| --- | --- | --- | --- |
| 1 | Done. All the numbers of a sentence have as many decimals, those typed where they are typed, and none writes as none what was measured. With no difference told, of any thing, they are no fewer than the least level needs and one more than those of the runs at most | `results/page_test.go`, `level()` and `decimals()`; `scan_test.go`, `digits`; a row of `sentences.jsonl` | seven faults of the levels, red on random results; "runs that mix: levels whole", seen by no test before, red in the row too |
| 2 | Done. The line of the doc says between which decimals a level is held, and where it is not | `.ai-docs/code/results.md`, "What no test holds" and "The general test" | read beside `decimals()` |
| 3 | Done. Twelve runs in place of ten, and a percent of 12.345 in place of 12.5; "more than twelve" and "more than three decimals" in the doc | `results/random_test.go`, `things()` and `rule()`; three rows of `sentences.jsonl` | "10" for twelve runs, and two decimals of three in a percent met and in one missed: green in every test before, red on random results and in the rows |
| 4 | Done. The plural of a run is not always the singular and an "s": "pass" and "passes", "run" and "results" | `random_test.go`, `each()`; a row of `sentences.jsonl` | the plural made of the singular: red in both |
| 5 | Done. The test fails when the generator no longer reaches one of twelve parts of a sentence; two means exactly a tenth apart bring "before rounding" at each run | `page_test.go`, `parts()`; `truth_test.go`, `seen()`; `random_test.go`, `means()`, `thirds()` and `sums()` | nine parts taken out of the generator one by one, each red |
| 6 | Done, with 1. Decimals are compared in pairs, in outcomes and in "10% of 91%" too | `page_test.go`, `level()` | three faults, red on random results |
| 7 | Done. A second reason of what is missing | `random_test.go`, `things()` | the reason of one given to another: red on random results |
| 8 | Done. A phrase with a capital past its first word | `random_test.go`, `result()` | "a capital anywhere keeps the small letter": red on random results |
| 9 | Done. A unit that ends in a digit, and a word that a hyphen joins to a time or to a speed, are no longer called false | `page_test.go`, `compared()`, `ofTimes` and `ofSpeeds`; three results of `found.jsonl` | the three results, red with the reader of before |
| 10 | Done. The way back to fewer decimals in points | a result of `found.jsonl` | the fault, red there. On random results alone it stays green, as the review says |
| 11 | Done. The comment of `met()` is whole | `page_test.go` | read |
| 12 | Done. The folder of the review names no path of a machine, and has `gt`: `LAB` is the folder of the lab, `GO` the Go of the project. Its scripts were run as they are now | the folder of the review | the 28 faults below ran by them |

Door: two-way. Tests and docs alone, and nothing that ships changes.

**What differs from the tried fix:**

- **The tried check of the decimals called a true sentence false,** and is mended: point 13. It would have turned any pull request red by chance, though rarely: neither the review, in its 1.5 million random results on that fix, nor this run met it. The trial found it by hand.
- A word that an underscore joins to a time or to a speed is another word, as the contract says and as it was before the tried fix; so is one joined by a hyphen of print.
- The names of `seen()` stay several on a line, as they were, where the diff wrote each on its own. "A least" is "a least alone", since the two means a tenth apart have one too now.

Points 13 to 16 answer the mutation trial, below:

| # | Point | Files | Proof |
| --- | --- | --- | --- |
| 13 | Done. The bounds of the decimals are asked only where no thing has a difference told: where the lead mixes and a third misses by a share, the levels may go back to fewer | `page_test.go`, `decimals()` | "a third that misses by a share, where the second mixes and leads" in `found.jsonl`, red with the tried check |
| 14 | Done. The generator writes a least of five decimals, twelve pairs, and "before rounding" beside a least; each part has its name in `seen()`, or its result | `random_test.go`, `rule()`, `moves()` and `means()`; three results of `found.jsonl`; two rows of `sentences.jsonl` | U1, U2 and U3 |
| 15 | Done. `TestAFalseSentenceIsSeen` gives the reader a right sentence with one part made false, seven times, and wants what it says of it. A sentence with no number read is a fault, but where nothing was measured | `results/false_test.go`; `page_test.go`, `decimals()` | U4 and U5 |
| 16 | Done. The names of `seen()` are asked once all the results that were added are tried, however many. A loop cut short turned the question off, and said nothing | `random_test.go`, `addRandomResults()` and `check()`; `agree_test.go`, which has the same guard | U6, and a loop of one result |

## Mutation trial

A subagent in its own copy, told what the scripts already do. **It made six faults, and five survived three runs of three; the sixth was seen by one listed row alone. It called four true sentences false too.** All six are red now, each planted again by `source/faults.py`. Its brief and its reply are whole in `2026-12-26-implementation-random-sentences-2/critique.md`.

| # | Fault | Verdict: accepted, and what sees it now |
| --- | --- | --- |
| U1, survived | a least of five decimals is written with four, "0.0000 s or more" | a result of `found.jsonl` and a listed row, at each run; the random results, at one run of two |
| U2, survived | ten pairs are written ":" | the random results, a result of `found.jsonl`, a listed row |
| U3, seen by one row | "before rounding" is said of the least | the random results too, and a result of `found.jsonl` |
| U4, survived | the decimals are read before the sentence is, so never | `TestAFalseSentenceIsSeen`, and every sentence with a number |
| U5, survived | another difference than the two values give is said to a text that nobody keeps | `TestAFalseSentenceIsSeen` |
| U6, survived | one random result less, and the names of `seen()` are never asked again | the random results: a part left out is red with it |

The true sentences that it saw called false:

| # | Sentence | Verdict |
| --- | --- | --- |
| 1 | the runs of the second mix, and a third misses by a share | Accepted, important, fixed: point 13 |
| 2, 3 | "real‑time" with the hyphen of print, "real_time" | Accepted, minor, fixed: one result of `found.jsonl` with each of the three signs, before a time and after it |
| 4 | "in the time to read a file", in ns | Accepted, minor, kept: a unit of time that the test does not know is red at once for who adds it, and `.ai-docs/code/results.md` says to give it its line in `lasts()` |

### The faults of the review

Each planted again with its own script, on the tests as they are now: 8,000 random results of the start 1, those found, and the listed cases. Whole in `source/planted.txt`. `LAB` is an empty folder with `gt` and `faults.py.txt` of the review, the second named `after.py`, and a copy of `armorer/` named `fixed`; `GO` is the Go of the project.

| What | How many |
| --- | --- |
| Faults of the sentence | 19 |
| Seen by the random results | 18 |
| Seen by those found alone, and by the listed cases: no way back to fewer decimals in points | 1 |
| Parts taken out of the generator, each seen | 9 |

### The 997 faults of the random results

The 380 that do not build were left out. The other 617 met the 8,000 random results of the start 1, always the same, with no listed case; what these missed met those found, then the listed cases, then random results of seven starts more and every other test of `results/`. `source/faults.py` does it, with the planted ones first, and `source/faults.txt` says who sees each fault and why.

| What | Seen before, 527 | Missed before, 90 |
| --- | --- | --- |
| Seen by the random results of the start 1 | 524 | 26 |
| Seen by those found, at each run | 2 | 8 |
| Seen by the listed cases, at each run | 1 | 39 |
| Seen by nothing | none | 17 |

**None of the 527 is lost.** The three that the start 1 misses now are seen at every run by a fixed case. Two were counted over other starts, with the generator of before and with that of the tried fix: `digits.go:63`, "== is !=", in 9 of 12 and in 8; `digits.go:316` in 9 of 16 and in 11. The 17 are those that the review names: 14 that change nothing, two that only `go vet` sees, "redundant or", and letters added at the end of a refusal.

An earlier run of this script called a fault seen when the machine, at work on more than this, reached the limit of ten seconds: one that changes nothing was "seen" so. The script tries such a one again with sixty seconds now, and says why each is red; the figures are of that run alone.

## Surface

None: nothing listens, runs with a privilege, trusts a key or keeps data.

## Rollout

- It takes effect at the merge, for who runs the tests and in CI.
- After it, from `armorer/`: `task test:unit`.
- The signal to go back: that task red on the default branch on a result that is right. A red names the start that repeats it.
- It ships with the commit before it, in the pull request of the random results. Its text gains: "Hold the decimals of each sentence too, and fail when the generator no longer reaches a part of one."

## Checks

- The fast checks, `cmp AGENTS.md CLAUDE.md`, `git diff --check` and `task check`: exit 0, on this commit but for these three lines.
- The unit tests, `task test:unit`: exit 0, green, on the code and the tests of this commit. After them only this report and its folder changed.
- Only CI shows: the tests of every module of the repository together.

## Verified

- 500 rounds of the general test, of 8,000 random results each, on the code and the tests of this commit: no red by chance.
- How often a start reaches each name of `seen()`, over 12 starts: the rarest, "a share with a decimal", 12 times at least; of the names that came with this work, "two equal levels" 16, and "before rounding, and a least" 37.
- The scripts of the review, with `LAB` and `GO` in place of the paths of a machine: `faults.py.txt` and `gt` ran as they stand. The other six were changed in the same line, and not run.

Not verified:

- How often the tried check would have been red by chance: no run met it.

## Way back

`git revert` of the one commit.

## Independent critique

- Level: full, by the rule above. The critics are those of the review, whose findings these are; decided by `manager-sessioni-claude`, none reads the fixes again.
- Critic: none in this run.
- Trial: U1 to U6 and its four sentences, above. Count U: 6 faults, 5 survived and 1 was seen by one row; all now caught. 4 true sentences called false, all accepted: 3 fixed, 1 kept, as the doc says.

### Brief

Whole in `2026-12-26-implementation-random-sentences-2/critique.md`, "Brief U".

### Reply

Whole in the same file, "Reply U".

### Verdicts

In "Mutation trial", above.

### Rebuttal

None.

### To decide

None.

No proposal for a skill: "A test that never failed proves nothing" of `.claude/skills/implementa/SKILL.md` covers U4 to U6, and a test holds them now.

## Sources

Read on 2026-12-26:

- The review with its `source/`, whole; the report of the random results with its `source/faults.py` and `source/faults.txt`; `internal/result/` and `results/` at `5aae6684`; `.ai-docs/code/results.md` and `.ai-docs/code/internal/result.md`; `CLAUDE.md`, `.ai-docs/principles.md`, `.ai-docs/critique.md`, the checklist.
- Tools: Go 1.27.5, golangci-lint and the formatters of `tools/checks`, `task` and Python 3, from the machine. No option of a dependency joins.
