<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the random results of the sentence, 2026-12-25

- Skill: /implementa
- Commit: `test(armorer): read the sentences of random results`, on the branch `test/read-the-sentences-of-random-results`, over `fix(armorer): hold what a sentence says to the values that it prints`, which is not on main yet.
- Answers: piece 7 of `.ai-docs/reports/designs/2026-12-24-result-contract-2.md`, its second pull request, and the row "7b, the random results of the sentence" of `.ai-docs/code/results.md`.

Words used here: as in `.ai-docs/reports/reviews/2026-12-25-implementation-result-sentence.md`, the report of the first one. The *general test* is `FuzzEveryWordIsTrue`: it makes 8,000 results at random at each run, and reads all that is said of them.

## Agreed

- The part of piece 7 that reads the sentences of random results, on its own since the whole is over 1,000 lines: 613 lines added and 47 removed outside `.ai-docs/`.
- Level: full, that of the piece. It adds tests, and weakens none.
- `manager-sessioni-claude` answers for the user by delegation. Asked there of this part: a long run of random results with no red by chance.

## Points

| # | Point | Files | Proof |
| --- | --- | --- | --- |
| 1 | Done. Both sentences of each random result are read from the left, each character understood, in the form that the data asks for | `results/page_test.go` | the faults, below |
| 2 | Done. Each number of a sentence is worked out again from the runs, or from the numbers that stand beside it: the levels, the difference, what the rule asks, how many runs | the same | the faults |
| 3 | Done. The refusals with no sentence, of a kind and of no phrase, are wanted where they belong and nowhere else | the same | the faults |
| 4 | Done. A refusal of decimals is wrong too where fewer than those of the runs would do, down to the fewest that the least level needs | `results/levels_test.go`, `fewest()` and `wouldAny()` | the faults of `setDigits()` |
| 5 | Done. The words that the review of the sentence changed: "before rounding" where the two written values give less than the percent of the rule and nowhere else; "each" for a span of one value; "one run each of"; a first word that keeps its capital | `results/page_test.go`, `met()`, `span()`, `missing()`, `opens()`; `results/random_test.go`, for the phrases | the faults; over a hundred rounds "before rounding" comes 163 times, the others at every round |
| 6 | Done. The test fails when no random result reaches one of the forms of a sentence | `results/truth_test.go`, `seen()` | read |
| 7 | Done. A single run is a "result" in one random result of four, no longer always a "run" | `results/random_test.go` | the fault "the runs of the other are always runs", missed before and seen now |
| 8 | Done, and found by the faults: two rows for the judge, which was right and held by nothing | `internal/result/testdata/verdicts.jsonl` | each red on its fault |
| 9 | Done. A unit in small letters at the start of a sentence, which `manager-sessioni-claude` decided for the user on 2026-12-25: a unit never changes its letters. Written among the open points, and as the first thing of piece 8 | `.ai-docs/code/internal/result.md`, `.ai-docs/code/results.md` | read |
| 10 | Done. What the test reads and what it does not | `.ai-docs/code/results.md` | read |

Door: two-way. Tests alone, and nothing that ships changes.

## Mutation trial

The trial of the sentence tried the whole piece, this part with it: six faults, three survived, all red now. It is in the report of the sentence, with its brief and its reply. That of the fixes, in `2026-12-25-implementation-result-sentence-2.md`, tried the first pull request alone, and its five survivors meet the random results below. Of this part it said that the first letter of a phrase was read as one byte, so that right code would be red at "État": `opens()` reads letters now.

### The faults, seeded by script

`source/faults.py` gives each fault of the scripts of the sentence and of its fixes to random results alone, with no listed case: 8,000 of one start, always the same, read by the general test as the first pull request leaves it, and then as this one does. Each run has a ceiling of 4 GB and of 120 s, two at a time. To run it again: `python3 -B -I faults.py <armorer> <an empty folder> <go> <the commit of the fix> <the commit of the sentence>`. `source/faults.txt` is what it said.

| What | How many |
| --- | --- |
| Faults, of the sentence and of its fixes together | 997 |
| Do not build | 380 |
| Seen by random results alone, before this change | 80 |
| Seen by them now, those 80 with them | 527 |
| Missed by them | 90 |

One start is 8,000 results, so what is rare is missed there: "before rounding" comes about twice in ten thousand. The 90 were given to the listed cases, which see 73 of them, and two more now:

- **"−1 points"**, for one point less: the row "one point less, a tenth of ten".
- **The four decimals that alone write a tenth,** no longer looked for: the row "a tenth that four decimals alone write".

`TestReaderRefusesByName` sees one more. The other 14 change nothing: ten are named in the first report, and four in that of the fixes.

## Surface

None: nothing listens, runs with a privilege, trusts a key or keeps data.

## Rollout

- It takes effect at the merge, for who runs the tests and in CI. The general test takes as long as before, 0.4 to 0.5 s a round on this machine.
- After it, from `armorer/`: `task test:unit`.
- The signal to go back: that task red on the default branch on a result that is right. A red names the start that repeats it.
- **The text of the pull request:** "Read the sentence of a page on 8,000 random results at each run: each word in its place, and each number worked out again from the runs.

  It found a sentence that no listed case had: "1 point, and the rule asks 10% of 10%", which is one point. The pull request before this one has its fix."

## Checks

- The fast checks, `cmp AGENTS.md CLAUDE.md`, `git diff --check` and `task check`: exit 0, with the strict lint, the formats, the licences and the generated files in line.
- The unit tests, `task test:unit`: exit 0, green.
- Both ran on this commit, but for these three lines.
- Only CI shows: the tests of every module of the repository together.

## Verified

- **2,000 rounds in a row are green, 16 million random results, with no red by chance.** They ran on the code and the tests of this commit. Of the rounds before them, 600 on the first writing had two reds, one of the code and one of the test, and a hundred after the fixes had nine, all of one slip of the test: it compared a fall, with its sign, to a size. All are fixed in the first pull request, and each has its result in `found.jsonl`.
- Tools: Go 1.27.5, golangci-lint and the formatters of `tools/checks`, Python 3, all from the machine.

Not verified:

- What the generator never makes: "Open points" of `.ai-docs/code/results.md` lists it.

## Way back

`git revert` of the one commit. The sentence is then held by its listed cases alone.

## Independent critique

- Level: full, by the rule above. By the rule of that level the critics are those of `/revisiona`.
- Critic: none in this run.
- Trial: that of the sentence, on the whole piece. Nothing new was tried here.

### Brief

Whole in `2026-12-25-implementation-result-sentence/critique.md`, "Brief T".

### Reply

Whole in the same file, "Reply T".

### Verdicts

In the report of the sentence, "Mutation trial".

### Rebuttal

None.

### To decide

None.

## Sources

Read on 2026-12-25:

- The report of the sentence, and that of the general test, `2026-12-25-implementation-random-results.md`; the review of the sentence and the report of its fixes; `.ai-docs/code/results.md` and `.ai-docs/code/internal/result.md`; `CLAUDE.md`, `.ai-docs/principles.md`, the checklist, `.ai-docs/critique.md`.
- No option of a dependency joins: nothing was read for one.
