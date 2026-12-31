<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of check-of-a-piece, 2026-12-31

- Skill: /implementa
- Commit: `refactor(armorer): compare a piece with its forms, with no check of its own`, on the local branch `refactor/no-check-of-a-piece`, over the three commits of `.ai-docs/reports/reviews/2026-12-31-implementation-answers-of-the-user.md`. **It waits for the user, and is not on the default branch.**
- The critique: `.ai-docs/reports/reviews/2026-12-31-implementation-check-of-a-piece/critique.md`. The faults: `source/faults.py` beside it.

A *fault* is a small change made on purpose, to see whether a test fails.

## Agreed

- Proposal 5 of `.ai-docs/reports/plans/2026-12-30-structure-of-the-code.md`: `Check()` leaves `internal/result`, with the parts of ADRs 0110 and 0114 that ask for it. The user said yes on 2026-12-31, to a list that said "nobody calls it".
- **Tests call it, in five files.** Told so, the manager session set two conditions on the user's delegation: a wrong word in each page makes a test fail, before and after; and clearly more lines go than come.
- Level: normal, a two-way door inside an internal package. One critic, on this commit and the other three.

## Points

| Condition | Result |
| --- | --- |
| No page loses its guarantee | 40 wrong words, one at a time, in the slide, the sheet, the cover, `docs/results.md`, `docs/cover.md` and the register: the same tests fail before and after, 40 of 40. The critic tried 11 of its own: 11 of 11 |
| Clearly more lines go than come | 453 go, 56 come, tests included |

- Done: `internal/result/canvas.go` loses `Check()`, `ErrPiece` and what only they used. `check_test.go` goes; its test of the words that deny moves to `says_test.go`, with a new one for a medium that is none.
- Done: the three tests of the pages compare their words with `Pieces()`, by `saysItsResult()` in `docs/canvas_test.go`. In `results/` the two that asked `Check()` of the forms just made lose that question.
- Done: ADR 0167, Proposed; the docs of the paths.
- **What it costs.** A wrong word on the cover used to be named, `it leaves out "far"; it adds "near"`. Now the test prints the piece and the 28 forms of its result, one on a line, and a person finds the nearest.

## Surface

None: the package is internal, and no program calls it.

## Rollout

None before the yes of the user.

## Checks

- Green: every Go test of `armorer/`, the shared linter of Go, the generated files, `lint:commits`.
- Not run: the fast checks and the unit tests of the whole repository.

## Verified, and not

- Verified: the forms of each result of the pages, 28 on the cover, 4 and 2 on the sheet, 4 on the slide.
- Two faults in `pages()` of `canvas.go` pass, before the change and after: the refusals of `SentenceAlone()` and of `Foot()` taken for nothing. `Sentence()` refuses each such result first. `.ai-docs/code/internal/result/unheld.md` says so.
- Not verified: how long a person takes to mend a page with the list of 28 forms.

## Way back

Delete the branch, or revert the commit once it is on the default branch.

## To decide

**For the user: does the refusal by name go from ADRs 0075 and 0116 too?** Theirs, both: "the build refuses one that does not", of a piece without its condition; "one gate refuses every piece" that leaves out a word. Not answered.

- Yes (advised): no page loses a test, and 400 lines go. Then ADR 0167 becomes Accepted, and the commit is realigned and delivered.
- No: `Check()` stays, and the branch is deleted.
- Yes, with the difference of the words kept as a helper of the tests, some 50 lines: a wrong word on the cover is named again.

## Independent critique

`.ai-docs/reports/reviews/2026-12-31-implementation-check-of-a-piece/critique.md`.

6 findings on the four commits, 6 accepted. 1 and 2 are on this one: ADR 0167 rejected the status quo on a false count of forms, and left out three ADRs in force that ask for the same refusal. Both are mended in its text, and the test prints one form on a line.

## Sources

- The repository at `aeaff519`, 2026-12-31.
- Go 1.27.5 and golangci-lint 2.16.0, of `mise.toml`.
