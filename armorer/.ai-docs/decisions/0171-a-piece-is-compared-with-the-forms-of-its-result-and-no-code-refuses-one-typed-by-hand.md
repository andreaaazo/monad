<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0171. A piece is compared with the forms of its result, and no code refuses one typed by hand

- Status: Accepted
- Date: 2026-12-31
- Area: `internal/result`
- Decided by: the manager session, on the user's delegation of 2026-12-31

## Context

- A piece is the words of one image, page, slide, sheet or cover. `Pieces(medium)` gives every form that a result has there. `Check(medium, piece)` took a piece and refused one that is none of them, with the words left out and added against the closest form. It was some 75 lines, with 300 of tests beside it.
- **ADR 0110** says that "a piece without a word it needs is refused", by name, everywhere; **ADR 0114**, "Confirmation", asks "a test for each word refused, and the false pieces of the crit, all refused". Both are of the user, and answered pieces whose words a person typed.
- **Nobody types them now:** the reading writes each sentence, and who draws a piece places it (ADR 0114 itself). No program calls `Check()`. Its callers were tests alone, in five files: `docs/canvas_test.go`, `docs/cover_test.go` and `docs/slide_test.go`, which read the slide, the cover and the sheet to copy, and `results/canvas_test.go` and `results/monados_test.go`, which asked it of the forms that `Pieces()` had just given.
- It was 0167 before it met the default branch, and the reports that name it so stay as they are. The question comes from proposal 5 and conflict C5 of `.ai-docs/reports/plans/2026-12-30-structure-of-the-code.md`. Two conditions came with it (the manager session, 2026-12-31): no page loses its guarantee, shown by faults before and after, and the lines removed are clearly more than those added.
- **Three more ask for the same refusal,** found by the critic: ADR 0075, "the build refuses one that does not", of a piece without its condition; ADR 0116, "one gate refuses every piece", a page and an image too, that leaves out a word; ADR 0115, "Confirmation", "That a piece leaves out a condition is refused by the reading". The same code did it, so it ends there too.
- **Whose yes it is:** the user said yes on 2026-12-31 to a wrong word of the manager session, that nobody called `Check()`; told that five files of tests do, and that ADRs 0075 and 0116, theirs, ask for the refusal, with the advice to say yes all the same, they left the choice to that session, and it is yes.
- **This ADR wins on that refusal alone, in the five:** no code refuses by name a piece typed by hand. What every piece says stands, and so do the contract, the one reading, which writes each piece with its measure and its conditions, and the refusal of a cover that cannot hold them, `ErrCover`.

## Drivers

1. The pages to copy say what their result says, to the letter.
2. Nothing for a use that nobody has (principle 10).
3. A refusal says what to write (principle 11).

## Options

| Option | A wrong word in a page is seen | Nothing without a use | Says what to write |
| --- | --- | --- | --- |
| Status quo: `Check()`, called by tests | yes | no: a search of the closest form that no program asks for | yes, word by word |
| **The tests compare the piece with `Pieces()`** (chosen) | yes, the same 141 faults of 141 | yes | in part: the piece and each form, one on a line, with the wrong word not marked: 28 forms for each result of the cover, 4 and 2 for those of the sheet, 4 for the slide |
| The difference of the words kept as a helper of the tests, some 50 lines | yes | in part: a search of the closest form, for who mends a page of ours | yes, word by word |

## Decision

- Chosen: `Check()`, `ErrPiece` and what only they used go from `internal/result`. The rest of the package stays. `Check()` also asked a reading again each time it was called, and the tests keep that: each listed and each random result is asked three times.
- The three tests of `docs/` compare the words that they read in a page with the forms of its result, `saysItsResult()`: equal in every field of a piece, spaces too.
- Why it wins: it keeps the first driver whole and meets the second. It loses on the third, for who mends a page: on the cover they look for the line nearest to theirs among 28.
- Details: `.ai-docs/code/internal/result.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 2 | no call outside the tests | a program took pieces that a person or another tool wrote |
| The difference of the words as a helper | driver 2 | the user asked for the code to go; the pages it would serve are three, all ours, and one wrong word in them is still found by reading one list. How long that takes nobody measured | the pages of our own grew past these three, or a person lost time on that list |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A page to copy says other words than its result | the comparison of the three tests | 141 faults, one at a time, in the slide, the sheet, the cover, the page of a result, that of a cover and the register, with each kind of fault in each field of a piece: the same tests fail before and after |
| The comparison takes a piece that `Check()` refused | equality of each field, printed | `Check()` and the comparison asked side by side of 137,691 pieces with one fault, from the results of monados: never two answers |
| A reading that changes what it says when it is asked again, which `Check()` saw by asking | `answersOf()` and `steady()` ask three times | eight faults, on each medium, at the second question and at the third: some green with `Check()` gone, all red with these. A fault at the fourth passes, and no code counts the questions |
| Who copies a page changes its words, and nothing tells them | `docs/results.md` says where each word comes from | none: `internal/` was never open to them, so they had no `Check()` either |

## Confirmation

- `TestReadingSaysWhatIsListed`, in `internal/result/`; `TestEveryWordIsTrueOfWhatWasFound` and `FuzzEveryWordIsTrue`, in `results/`; `TestACanvasSaysWhatTheReaderOfItsResultSays`, `TestTheRunsOverTheZeroOfACoverAreInTheWordsOfTheReader` and `TestTheSlideShowsTheResultOfItsPage`, in `docs/`.

## Critique

- `.ai-docs/reports/reviews/2026-12-31-implementation-check-of-a-piece.md`, by one critic with an empty context. The two strongest findings, both important, both accepted: the first text rejected the status quo for "two or three forms side by side", where a cover has 28; and it won on two ADRs, where five ask for the same refusal. Then `.ai-docs/reports/reviews/2026-12-31-implementation-check-of-a-piece-2.md`, on the default branch of that day, by one critic with an empty context. The strongest finding, important, accepted: `Check()` asked each random result again, and with it gone a slide that changed at the second question passed.

## Consequences

- `internal/result` and the tests lose 457 lines and gain 77. Nothing public changes: the package is internal.

## Revisit when

- A program takes a piece whose words it did not get from `Pieces()`: a slide written by hand, or an import.
