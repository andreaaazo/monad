<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the verdict of a result, 2026-12-25

- Skill: /implementa
- Commit: `feat(armorer): judge the difference of a result`, on the branch `feat/add-the-verdict-of-a-result`, over `a364c37f`, piece 4b with the default branch inside.
- Answers: increment 5 of `.ai-docs/reports/designs/2026-12-24-result-contract-2.md`, with its draft `source/5-verdicts.diff`.

Words used here: a *piece* is one of the pull requests of the plan. A *fault* is a small change made on purpose, to see whether a test fails. The *reader* is `internal/result`. A *verdict* is what a difference was found to be, by the rule of its study: holds, mixed, too little, one run, missing. A *level* is the median or the mean of the runs of one thing. The *signed reading* is the one that the user signed with the foundations, `result.mjs`.

## Agreed

- Increment 5: the levels of a result, a verdict for each thing after the first, how each difference is written, and with how many decimals.
- Level: full. What it writes is what a page will claim, and the contract it reads is a published interface. `manager-sessioni-claude` started the run, on the user's delegation, and asked for piece 5b right after it, with one review for both.
- The limit is 1,000 changed lines to read, pure data and documents apart. **It has 958**: 652 of the reader and 306 of its test.

## Points

| # | Point | Files | Proof |
| --- | --- | --- | --- |
| 1 | Done. `Judge()`: the groups of runs and their levels, the verdicts, the one that leads | `internal/result/judge.go`, `number.go` | `TestReadingSaysWhatIsListed`, `TestExactlyTenPercentHoldsAtEveryScale` |
| 2 | Done. The decimals of the levels, so that who subtracts them finds the difference | `internal/result/digits.go` | the same, and the refusals in `TestRefusalOfAVerdictSaysAllInOneLine` |
| 3 | Done. The claim, for a page and for a table | `internal/result/claim.go` | the same list, word for word |
| 4 | Done. 114 results in short, each with what the reading says | `internal/result/testdata/` | read against the signed reading, below |
| 5 | Done. The docs of the paths; `Details:` of ADRs 0110 and 0111 name their test; the row of piece 5 leaves "The lines of each piece" | `.ai-docs/`, `CLAUDE.md`, `AGENTS.md` | read |

**What differs from the draft, and why.**

- **What nobody reads yet is left out:** `by`, `left`, `number` and `share` of a verdict, `figure()`, `amount()` and `pointed()`. Their first readers, pieces 7 and 9, bring them, as `.ai-docs/code/results.md` says. With them put back, the drafts of 6 to 10 apply and pass.
- **An outcome that does not fall in two groups is told what to write:** the thing alone, as the kind `things`. The draft said only that it does not. Its runs are measured, so nobody may write others.
- **The refusal of the digits shows them only where a person typed them,** and where none of 0 to 4 would do says to leave them out, or to write the runs in a smaller unit.
- **A trend is refused by name,** "no verdict yet for this kind", with a case. The draft called it a kind with no words. Piece 5b takes the refusal away.
- **An outcome is sorted once.** The check of the digits sorted its two groups again.
- `noPlus` is `plus`.

Doors: two-way. No program calls the reader, and nothing is published; the words of the claims are the ones the user signed.

## Mutation trial

A subagent in its own copy. It was told what the script does, and to look for what a tired engineer gets wrong and no change of one word gives. **It made eight faults, and all eight survived. All eight are red now,** each planted again on the finished piece by `source/faults.py`, by a row of `verdicts.jsonl`.

| # | Fault | Row that sees it now |
| --- | --- | --- |
| M1 | a pair is the difference of its two medians, not the median of its differences | `1,5,6` against `4,6,16`: 3, not 1 |
| M2 | runs that mix are asked before a single run | `1,3` against `2`: one run, not mixed |
| M3 | an outcome is cut in the order its runs were taken | `1,9,2,8,3,10` falls in two groups |
| M4 | a miss of a share stays under the 10 of the rule, not under the points it asks | 38% to 41.7%: "+3.7 points", not "+4 points", which is more than the 3.8 asked |
| M5 | runs around those of the other thing count as apart | `6,7,8` against `1,5,9`: mixed. The list had the two the other way round alone |
| M6 | the six letters of a unit are counted in bytes | `µs/req` keeps its unit in the claim |
| M7 | the first verdict alone is looked at for the decimals | three things, where the third is a miss that the levels hide |
| M8 | the last of two verdicts as strong leads, not the first | three things, where both later ones hold |

### The faults, seeded by script

`source/faults.py` takes each line that the piece adds. To the faults of the pieces before (a value, a condition, a message, a line left out) it adds those of arithmetic: each limit, sign and operation turned round, each pair of names that a hand can cross, each verdict taken for the next, each loop cut short, each kind let into the branch of another. Then it lays together each two that no test has seen.

Each run has a ceiling of 4 GB and of 120 s, two at a time. To run it again: `python3 -B -I faults.py <armorer> <an empty folder> <go> a364c37f`.

`source/faults.txt` is one round on the finished piece: **1,076 faults, 712 seen, 336 that do not build, 28 not seen**; then 170 pairs of those 28, 169 not seen and one that does not build.

The first round had 60 not seen: 15 rows more hold what could be held. The 28 change nothing:

- an empty `default`, and a `case` with nothing to do;
- names that a signature gives to what it returns;
- fewer decimals than none, which write a whole number as none do;
- which of two gaps as wide as each other an outcome is cut at, whether its first and its last gap are looked at, and where the cut starts when all the runs are one: a group that holds a gap as wide as its cut is refused either way;
- the room that a list is given before it is filled;
- a loop over the verdicts read to its first two, since there are never more;
- a kind with no verdicts sent where verdicts are made, and one that `Read` has refused already.

Two of them together change nothing either, so none hides another.

## Surface

None: nothing listens, runs with a privilege, trusts a key or keeps data.

## Rollout

- It takes effect at the merge, and changes nothing for anyone: no program calls the reader.
- After it, from `armorer/`: `task test:unit`, green here.
- The signal to go back: that task red on the default branch.
- **The text of the pull request:** "Judge the difference of a measured result by the rule of its study: whether it holds, how it is written, and with how many decimals.

  The numbers are exact fractions, so 10% holds at every scale. A difference of nothing says '0 ms', where the first reading said '0.000000 ms'. The two levels are written with one more decimal when who subtracts them would not find the difference that is said, or the result is refused with the number of decimals to write.

  The listed cases hold each verdict here. The general test, which reads the claims of random results, is the next one but one. A trend is refused by name until the next one."

## Checks

- The fast checks: exit 0, with the strict lint, the formats, the licences and the generated files in line.
- The unit tests, `task test:unit`: exit 0, green.
- Only CI shows: the tests of every module of the repository together.

## Verified

- **The signed reading gives the same verdict and the same lead** on 11,214 random results of 12,000 that both judge; 604 more both refuse. Go alone refuses 182: 180 whose digits hide the difference, which is row 5 of "What differs" of the design, and two outcomes whose two widest gaps are equal, where the floats of the signed reading saw one wider. How a verdict is written differs in 937 places, all of them decided: one more decimal, so that the difference is found (586), points in place of per cent for a miss of a share (179), "0" for "0.000000" (171). One level, 4.043 against 4.042, is an error of its floats.
- **The drafts of pieces 6 to 10 stand on this piece,** with what waits for them put back. One test fails, `TestReadingSaysWhatTheSignedOneSays`, on the five rows of piece 9 that `.ai-docs/code/results.md` already names.
- Tools: Go 1.27.5, golangci-lint and the formatters of `tools/checks`, Node 26.15.1, Python 3, all from the machine.

Not verified:

- How a person takes the messages. Nobody has judged a result by hand yet.

## Way back

`git revert` of the one commit. Piece 5b stands on it, and goes first.

## Independent critique

- Level: full, by the rule above. By the rule of that level the critics are those of `/revisiona`.
- Critic: none in this run.
- Trial: M1 to M8, above. Count M: 8 faults, 8 survived; all now caught. Cost: 99,557 tokens, 4 minutes.

### Brief

Whole in `2026-12-25-implementation-result-verdict/critique.md`.

### Reply

Whole in the same file.

### Verdicts

The table of the trial, above: every row accepted.

### Rebuttal

None.

### To decide

None.

## Sources

Read on 2026-12-25:

- The design, with its draft and its review; `CLAUDE.md`, `.ai-docs/principles.md`, the checklist, `.ai-docs/critique.md`; ADRs 0103, 0110, 0111 and 0118.
- The signed reading, `.ai-docs/reports/systems/2026-12-24-data-foundations-3/source/src/result.mjs`.
- `math/big` of Go 1.27.5, from the toolchain that the project pins: `Rat.FloatPrec`, `Rat.FloatString`.
