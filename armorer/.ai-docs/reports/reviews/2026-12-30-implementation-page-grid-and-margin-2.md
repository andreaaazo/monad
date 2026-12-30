<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of page-grid-and-margin 2, the margin, 2026-12-30

- Skill: /implementa
- Commit: `feat(armorer): let the margin of a page grow with the window`, over the one of increment 1, on the branch `worktree-page-grid`.
- Answers: increment 2 of `.ai-docs/reports/designs/2026-12-30-page-grid-and-margin.md`, with the fixes of its review, `.ai-docs/reports/reviews/2026-12-30-design-page-grid-and-margin.md`, "ready with fixes".
- The words used here, the questions, the mutation trial and the scripts are in the report of increment 1, `.ai-docs/reports/reviews/2026-12-30-implementation-page-grid-and-margin-1.md`.

## Agreed

- The margin of a page is 1.125 rem up to a window of 56 rem, and grows evenly from there to 3.5 at 75. The style sheet writes it from the four values of the tokens.
- Level: **full**, as increment 1: the two are one design.
- No question was left.

## Points

| # | Point | Files | Door | Proof |
| --- | --- | --- | --- | --- |
| 1 | Done. `Growing`, the path of the length that grows, and the slope | `internal/css/css.go`, `internal/css/values.go`, `cmd/generate/main.go`, `tokens/generated/armorer.css`, one line | two-way | `TestWriteGrowsALengthFromOneWidthToTheOther`, `TestThePageToCopyHoldsWithThePackageAlone` |
| 2 | Done. The refusals: a length or a width not in rem, no width to grow from and, from the review, no narrow window | `internal/css/values.go` | two-way | `TestWriteRefusesALengthThatCannotGrow`, `TestWriteRefusesToGrowALengthWithNoNarrowWindow` |
| 3 | Done. The words: the description of `page.margin`, true on paper too, as the review asked; the web page; the page of a program, since a view has the two ends alone; the changelog | `tokens/*.json`, `docs/web.md`, `docs/program.md`, `CHANGELOG.md` | two-way | `TestAWebPageAndAProgramAreToldHowTheMarginGrows`, `TestThePageOfAProgramNamesWhatOneMeets` |
| 4 | Done. The docs of the paths | `.ai-docs/code/`, `.ai-docs/topics/design/space.md` | two-way | read |

**The new and changed tests on the code of increment 1:** the test of the two sentences, the one of the names in `docs/program.md` and the page to copy are red, the last by 38 px at 1199 and 19 at 1048. The phone at 320 px has one margin before and after: the fault that takes the least away turns that test red. The tests of the writer do not build without the field, so faults in the writer prove them.

**The renders,** looked at. In both images, from left to right: before the work, after the grid, after the margin.

- `1024-before-grid-margin.png`: the column of the claims is 320, 462 and 430 px wide, and the margin 18, 18 and 34;
- `1199-before-grid-margin.png`: the column is 320, 528 and 528 px, and the margin 18, 18 and 55.9. The title takes two lines from the grid on, the cost that the review accepted in its finding 3.

At 390, 768 and 1200 px the page is the same as before the work, pixel for pixel.

## The faults

On the final code, `faults.py` and `2.hand`, both in `source/` of the report of increment 1: **86 faults, 83 red, 3 green.** Two are words of the changelog, which `.ai-docs/code/tokens/unheld.md` covers: another token in the sentence on the margin, and the width it grows from. The third took a space away, and changed nothing.

The mutation trial, on both increments, is in the report of the first. Two of its survivors were in the writer, and are red now.

## Surface

None: nothing listens, runs or keeps data.

## Rollout

- It reaches its readers with the push to the default branch: no version is published. A page that reads `--page-margin` gets the slope from the style sheet.
- After it, the owner sees `task check` and `task test:unit` green, and looks at the page to copy from 320 to 1440 px.
- The signal to go back: a margin of 0, which would mean that a browser refused the slope.

## Checks

As in the report of increment 1, on the two commits together. `task check` and the unit tests of the whole repository are left to the manager session.

## Verified

- **At each pixel from 320 to 1920,** `jump.mjs`: one jump, at 896 px, from 18 to 366. The step at 1200 is gone, and the proof is never narrower. A section with a column of 25 rem of its own jumps nowhere else.
- The margin at 320 px is 18 px, and 36 with the text at 200%: `TestThePageToCopyIsAsWideAsAPhone`.
- **Not verified:** people, and so whether 18 px is tight on a tablet, the cost that ADR 0160 names; a second browser; a program that follows the sentence of `docs/program.md`.

## Way back

Revert the commit: the margin has its step at 1200 px again, and the grid stays.

## Independent critique

Level: full, as in the report of increment 1. The crit of what is seen comes next, on both increments together.

## Sources

Those of the report of increment 1, read or run on 2026-12-30.
