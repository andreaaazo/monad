<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the verdict of a trend, 2026-12-25

- Skill: /implementa
- Commit: `feat(armorer): judge what a trend claims`, on the branch `feat/add-the-verdict-of-a-trend`, over piece 5, `feat(armorer): judge the difference of a result`.
- Answers: piece 5b, asked by `.ai-docs/reports/reviews/2026-12-25-result-trend.md`, with its draft `source/5b-trend-verdict.diff`, and the row 5b of "The lines of each piece" of `.ai-docs/code/results.md`.

Words used here: as in `.ai-docs/reports/reviews/2026-12-25-implementation-result-verdict.md`, the report of piece 5. A *trend* holds *series*, each with a value for each *mark*, as a year. It *claims* that some of them change from one end to the other, and may say with `most` that the first one claimed changes most of all.

## Agreed

- Piece 5b: a verdict for each series that a trend claims, by its first and its last `ends` values, and the refusal of a `most` that is not true.
- Level: full, as piece 5: it decides what a page will claim. `manager-sessioni-claude` started the run, on the user's delegation, as a second commit with a pull request of its own.
- **It has 163 lines to read**, pure data and documents apart, of about 200 expected.

## Points

| # | Point | Files | Proof |
| --- | --- | --- | --- |
| 1 | Done. The two ends of each series claimed; a value that is missing is passed over | `internal/result/ends.go`, `number.go` | the rows "one series, with values that are missing" and "and the values between its ends" |
| 2 | Done. Their verdicts, by the code of piece 5 | `internal/result/judge.go` | the signed ice, its miss by 10%, and the signed moves of ten days |
| 3 | Done. `most` is true, or refused by name, with what to write | `internal/result/ends.go` | the signed ice with March first, and ten small rows |
| 4 | Done. The decimals are those of every series, which stand on one scale | `internal/result/digits.go` | "two series, and the decimals of the one that is not claimed" |
| 5 | Done. A trend with no claims has no verdict, and needs no rule | the same | the signed ice, with no claims |
| 6 | Done. `README.md` and the schema no longer say that nobody checks `most`; `Details:` of ADR 0112 names its test; the row 5b and its open point leave `results.md` | `README.md`, `results/result.schema.json`, `.ai-docs/` | read |

**What differs from the draft, and why.**

- **The refusal says what to write,** as every other: leave `most` out, or claim first the series that changes most, in the unit and in percent. The draft gave a name alone.
- **A series is found among the things of the result,** where the checks of its name already look. The draft made it a second time.
- **The title is not judged here.** The row 5b said that the title of a trend speaks of the first claim while the node stands on the strongest. Both are given, `Verdicts[0]` and `Lead`; who writes the words takes them, and row 7 says so.

Doors: two-way. No program calls the reader. The meaning of `most` is part of the contract, so it is one-way from 1.0.0, with its way back by `oneOf`, as the design says of every member.

## Mutation trial

A second subagent in its own copy, told what the script does and which faults were already planted by hand. **It made six faults, and all six survived. All six are red now,** each planted again on the finished piece by `source/faults.py`, by a row of `verdicts.jsonl`. It also tried sixteen more inputs by hand, and found none where the code says something wrong or stops.

| # | Fault | Row that sees it now |
| --- | --- | --- |
| T1 | a gap inside an end counts as one of its values | a null within each end of one series |
| T2 | the decimals are read from the two ends, not from the values between | `2,2,2,3.25,4,4,4`: 2.00 and 4.00 |
| T3 | the least value of every series stands for the least level | a series of 2.25 beside one from 20 to 40, which keeps no decimals |
| T4 | where one of two series starts from none, `most` is not asked in the unit either | from 0 to 9, and another from 2 to 20: refused |
| T5 | the refusal names the first series of the data, not the first claimed | `most` of the second series, where the first changes more |
| T6 | of a measure in %, `most` is asked in points alone | 50% to 60%, and another from 2% to 5%: refused |

On T6 it asked which reading is right. Both are asked, as `README.md` and the schema say and as the signed reading does: "most" is said only where no other series passes the first in either.

### The faults, seeded by script

`source/faults.py` is the script of piece 5 on the lines that this one adds, with twelve faults planted by hand: each a rule of a trend asked of the wrong values, of the wrong series, or not asked.

Each run has a ceiling of 4 GB and of 120 s, two at a time. To run it again: `python3 -B -I faults.py <armorer> <an empty folder> <go> <the commit of piece 5>`.

`source/faults.txt` is one round on the finished piece: **178 faults, 118 seen, 57 that do not build, 3 not seen**; then 1 pairs of those, 1 not seen. The 3 change nothing: a name that a signature gives to what it returns, a loop read to its first two where there are never more, a kind with one group sent where two are compared. The rounds before found three rules that no row held, now held: the decimals of the first and of the last series, and `most` asked of a change that does not hold.

## Surface

None: nothing listens, runs with a privilege, trusts a key or keeps data.

## Rollout

- It takes effect at the merge, and changes nothing for anyone: no program calls the reader.
- After it, from `armorer/`: `task test:unit`, green here.
- The signal to go back: that task red on the default branch.
- **The text of the pull request:** "Judge what a trend claims. Each series that it names is compared with itself: the level of its last values against that of its first ones, by the rule of the study.

  A trend that says its first series changes most is refused when another changes as much, in the unit or in percent. `README.md` no longer says that nobody checks it.

  With no claims, a trend has no verdict."

## Checks

- The fast checks: exit 0, with the strict lint, the formats, the licences and the generated files in line.
- The unit tests, `task test:unit`: exit 0, green.
- Only CI shows: the tests of every module of the repository together.

## Verified

- **The six signed trends say what the signed reading says of them,** figure by figure: the ice by its months, with March first (refused), by 10% too, with March first by 10%, with no claims, and the moves of ten days.
- **On 7,850 random trends the verdicts, their signs and the lead are the same** in the 5,972 that both judge; 1,767 more both refuse. Go alone refuses 111, whose digits hide the difference, row 5 of "What differs" of the design. The writing differs in 291: more decimals, so that the difference is found (169); points in place of per cent for a miss of a share (52); fewer decimals (70), where the signed reading counts the levels of the series that `most` compares and nobody writes.
- **The drafts of pieces 6 to 10 stand on this piece.** Without the rows of a trend one test fails, on the five rows of piece 9 already named. With them the draft of 7 stops the program: it has to refuse a trend by name, as its row says, and the row now says what happens otherwise.
- Tools: Go 1.27.5, golangci-lint and the formatters of `tools/checks`, Node 26.15.1, Python 3, all from the machine.

Not verified:

- That the marks of a trend stand in order: no check can say, since they are words. `README.md` says so.
- The words of a trend and its drawing: they are increment 7 of the foundations.

## Way back

`git revert` of the one commit. A trend is then refused by name again, as in piece 5.

## Independent critique

- Level: full, by the rule above. By the rule of that level the critics are those of `/revisiona`, one review for this piece and for 5.
- Critic: none in this run.
- Trial: T1 to T6, above. Count T: 6 faults, 6 survived; all now caught. Cost: 123,197 tokens, 4 minutes.

### Brief

Whole in `2026-12-25-implementation-result-trend-verdict/critique.md`.

### Reply

Whole in the same file.

### Verdicts

The table of the trial, above: every row accepted. The question on T6 is answered under it.

### Rebuttal

None.

### To decide

None.

## Sources

Read on 2026-12-25:

- The review of piece 4b, with its draft; the row 5b of `.ai-docs/code/results.md`; `CLAUDE.md`, `.ai-docs/principles.md`, the checklist, `.ai-docs/critique.md`; ADRs 0108, 0111, 0112 and 0118.
- The signed reading and its data, `.ai-docs/reports/systems/2026-12-24-data-foundations-3/source/src/`: `result.mjs`, `cases.json`.
- No option of a dependency joins: nothing was read for one.
