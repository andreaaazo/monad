<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of structure-of-the-code-1, 2026-12-30

- Skill: /implementa
- Commit: `test(armorer): drop the answers of old code and the comments on tests`, over `6d19a6a8`, on the branch `worktree-structure-of-the-armorer-code`.
- Answers: proposal 1 of `.ai-docs/reports/plans/2026-12-30-structure-of-the-code.md`.

Words used here: the *reader* is `internal/result`. Its *lists* are the four of `testdata/` with cases chosen one by one: `verdicts`, `sentences`, `pieces`, `canvases`. A *fault* is a small change made on purpose in the code, to see whether a test fails; *seen* says that one does.

## Agreed

- Proposal 1: `internal/result/testdata/published.jsonl` goes, the answers that old code gave on 856 results, and so do the doc comments of 25 tests (ADR 0035, the user decided).
- The session `manager-sessioni-claude` started the run, delegated by the user, and answered on 2026-12-30:

| # | Question | Answer |
| --- | --- | --- |
| 1 | Proposals 2a, 2b, 2c, 2d and 2e of the plan? | **Yes, all five, one commit each:** the user asked for the files to be parted by topic |
| 2 | Do `feat/dim-disabled-edge` and `feat/veil-behind-a-dialog`, which change the same files of tests, hold 2b to 2e back? | **No.** Both wait on a local branch for the yes of the user, and realign themselves. 2b to 2e wait for `look-of-a-claim`, in `main` as `83291ca3`, and for `usage-rules-results-page` |
| 3 | Where do these answers go? | Here. The plan is not touched: its run has ended ("Reports" of `.ai-docs/README.md`) |

- Level: normal, as the plan says: a two-way door that reaches the pipeline, since tests go. One critic.

## Points

| # | Point | Files | Door | Proof |
| --- | --- | --- | --- | --- |
| 1 | Done. The 856 rows go, 210,378 bytes, with their licence file | `internal/result/testdata/`, `internal/result/says_test.go` | two-way: `git show d0678659:armorer/internal/result/testdata/published.jsonl` gives them back | "The faults", below. With the name left in the list, `TestReadingSaysWhatIsListed` is red: "no such file or directory" |
| 2 | Done. The comments of 25 tests go, 49 lines. Four files take the directive that ADR 0035 asks for, `godoclint` with its reason | `internal/result/check_test.go`, `signed_test.go`, `results/agree_test.go`, `false_test.go`, `text_test.go`, `texts_test.go`, `truth_test.go` | two-way | a script finds 25 before and none after; the linter, no issue |
| 3 | Done. The doc follows: the table, the number of the lists, what confirms ADR 0153 now. What three comments alone said is there too | `.ai-docs/code/internal/result.md` | two-way | read |

No ADR: 0035 is the decision, and `published.jsonl` is evidence, not a rule. The "Confirmation" of ADR 0153 still names the file: on the default branch only its status and its `Details:` line change, so `result.md` says it.

The report of 2026-12-26, `implementation-result-published`, had kept the file for its 702 older results, on which the rule of the decimals was measured. The rule has its rows in `verdicts.jsonl` now, on both sides of each limit, and the count can be made again from the history.

**The faults.** The plan ran a random sample of 454 of the 1,304 faults of the reader. The other 850 ran here, so all of them did:

| | Faults |
| --- | --- |
| seen by the four lists | 1,022 |
| seen by `published` and by no list | 1 |
| seen by neither | 281 |

The one is in `strays()` of `digits.go`, where `verdict.Why == TooLittle && verdict.byShare` becomes `||`. It is not lost: `TestPublishedResultsSayWhatIsListed` of `results/` sees it at each run, on the newest entries of the same studies, and `FuzzEveryWordIsTrue` saw it from four starts of four. Without the fault both pass in the same copy.

## Surface

None: only tests, their data and `.ai-docs/`.

## Rollout

It takes effect with the push. Nothing for the owner to do after it. The signal to go back: a fault in how a number is written that reaches `main` and that the deleted rows would have seen.

## Checks

- `go test ./internal/result ./results`: pass. golangci-lint 2.16.0 with the configuration of the repository: no issue in the two packages. The licences of the whole repository and the parity of `CLAUDE.md` and `AGENTS.md`: pass.
- With the change of `decimals-of-a-quoted-difference` laid over it (`digits.go`, `sentences.jsonl`, `found.jsonl`), not in `main` yet: both packages pass. That work does not touch `published.jsonl`.
- Not run here, by the word of the manager session: the check of the whole repository, which it runs on what it pushes. CI runs it again, with every unit test.

## Verified

- Each of the 1,304 faults, one at a time, against the four lists and against `published`; the copy is green with none.
- The one fault, on `results/` too, with and without it.
- The number and the place of the comments, by a script. What each said, against the docs: 22 of the 25 are said there, or by the name of the test alone. The other three are in `result.md` now.
- **Not verified:** what `results/` sees of the 281 faults that neither list saw. The change does not touch it: none of them was held by the deleted rows.

## Way back

Revert the commit: the rows, the name in the list, the comments and the doc come back together.

## Independent critique

- Level: normal, because the change is two-way and takes tests out of the pipeline.
- Critic: `.claude/agents/critic.md`.
- Count: 2 findings: 2 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Both minor. Cost: 147,312 tokens, 12 minutes.

### Brief

Whole in `2026-12-30-implementation-structure-of-the-code-1/critique.md`, "Brief", with a message sent while the critic read.

### Reply

Whole in the same file, "Reply".

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted | the forms printed again: the fourth after the fullest lacks "Median" and "of", and the changed piece lacks no word of it. `result.md` says it the right way round | — |
| 2 | Accepted | `nearly()` gets the first form and the last, `nearlyRows()` joins the first two rows alone, and the two readings claim "896" and "4,896". `result.md` says the three | — |

### Rebuttal

None: nothing was rejected.

## Sources

- The plan, at `d0678659`; ADRs 0035 and 0153; `.ai-docs/code/internal/result.md`, `.ai-docs/code/results.md` and its parts, at `6d19a6a8`.
- The work of `decimals-of-a-quoted-difference`, not committed, read by its files on 2026-12-30.
- Commands: Go 1.27.5 and golangci-lint 2.16.0, with the configuration of the repository, in scratch copies.
