<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of docs-cover-and-sheet-fixes, 2026-12-30

- Skill: /implementa
- Commits: `feat(armorer): let a cover say its runs over the words at zero`, then `docs(armorer): fix what broke the cover and the sheet with other results`. The crit read is in `d4848851`; the work stands on `feb6408d`.
- Answers: `.ai-docs/reports/crits/2026-12-30-docs-cover-and-sheet.md`, findings 1, 2, 3, 4, 6 and 7.
- Beside it, in `2026-12-30-implementation-docs-cover-and-sheet-fixes/`: the renders, `critique.md`, and `source/`, with the script that seeds the faults of the pages, what saw each, those of the reader, and what changed in the scripts that fill the pages and check their words.

Words used here: a *fault* is a small change made on purpose, to see whether a test fails. A *run* is one measure, drawn as a level line. *The reader* is the code of `internal/result`, which writes the words of each piece, and its `Check` refuses any other. The *words at zero* are "0, lowest first", at the foot of a cover.

## Agreed

- Six findings of the crit. Finding 5 and the proposals A and C wait for the user, and their words are as they were. `docs/web.md` is not touched.
- The session `manager-sessioni-claude` started the run and answers on the user's delegation. What it decided, on 2026-12-30:

| # | Point | Answer |
| --- | --- | --- |
| 1 | 2, the side of the number of runs. The crit counts a free row on 21 of 23 covers; on the side where the words at zero stand today there is room on 20 | "23 of 23, and the words of the user stay whole": the side where both have room, first the right and then the left |
| 2 | Proposal D of the crit, "0, 3 runs" on two covers | no longer needed, since at the left those two have room; the user closes it |
| 3 | 7, the covers that can take the other side are 4, and not 5 as the crit says | the new number is written |
| 4 | 1, the line of the first study is also the link to its page | yes |
| 5 | A1 of the critique: the reader refused "10 runs" over the zero | "'Nobody types one' is a rule of the user: we do not publish a page that says to write by hand words that the reader refuses." The form goes into the reader, the smallest that holds the 23 covers, in a commit of its own before the pages, and the finished cover passes `Check` |

- Level: normal, because each door is two-way until 1.0.0: pages, tests and one form more in the words of a cover; no token and no schema changes, nothing reaches a deployment. One critic, in two passes, the second on the reader alone.
- No ADR: each rule is a signed one, or a choice of the manager session that is cheap to undo. `.ai-docs/topics/design/composition.md` and `contract.md`, in its folder `data/`, say which.
- The brand file in Figma was read through its connector, but for its page of type. Nothing in it goes against these changes.

## Points

| # | Point | Files | Door | Proof |
| --- | --- | --- | --- | --- |
| 1 | Done. Each result of a sheet names its study and its day; two of one study and one day say them once | `docs/sheet.html`, `docs/sheet.md`, `docs/sheet.png` | two-way until 1.0.0 | `TestASheetSaysWhereItsRunsComeFrom`, `TestTheFirstResultOfASheetCanSayItsOwnStudy`; `sheets-two-studies.png`, `sheet-before-after.png` |
| 2, the reader | Done. A cover whose label leaves out how many runs there are can say it over the zero, `Runs`; with other numbers of runs, or with no condition, it never does | `internal/result/canvas.go`, `internal/result/spoken.go`, the tests of `internal/result/` and of `results/` | the same | `TestReadingSaysWhatIsListed`, `TestPieceWithOtherRunsOverItsZeroSaysWhatItAdds`, `TestAFalseNumberOfRunsOverTheZeroIsSeen`, `TestEveryWordIsTrueOfWhatWasFound` |
| 2, the page | Done, on 23 covers of 23. The number of runs stands one row over the words at zero | `docs/cover.md` | the same | `TestTheRunsOverTheZeroOfACoverAreInTheWordsOfTheReader`, which gives it to `Check`, `TestACoverCanSayItsRunsOverTheWordsAtZero`; `covers-runs-600.png`, `covers-runs-320.png` |
| 3 | Done. With backgrounds off a sheet prints its node alone, and the paper stays white | `docs/sheet.html`, `docs/sheet.md` | the same | `TestACanvasPrintsTheGroundsThatItsPageKeeps`; `sheet-paper-off-on.png` |
| 4 | Done, on the slide too. The link opens the page at a commit | `docs/slide.html`, `docs/slide.md`, `docs/sheet.html`, `docs/cover.md` | the same | `TestTheSlideGivesTheAddressOfItsStudy`, `TestASheetSaysWhereItsRunsComeFrom` |
| 6 | Done. No paragraph of a sheet ends with a word alone | `docs/sheet.html` | the same | `TestNoParagraphOfASheetEndsWithAWordAlone` |
| 7 | Done where it can be. A value stands 41 px over the words at zero, or takes the other side | `docs/cover.md` | the same | `TestAValueOfACoverStandsACapitalOverTheWordsAtZero`; `covers-values-before-after.png` |

`docs/cover.html` and `docs/cover.png` do not change: the cover shown has room for its runs in its label. `docs/sheet.png` is drawn again and looked at: it differs from the old one in the line of the source alone.

## The pages filled with real results

The 126 comparisons of `results/testdata/monados/` were put in the two pages again, by their own rules.

| | Before | After |
| --- | --- | --- |
| covers that never say how many runs they draw | 23 of 91 | 0: 18 say it at the right, 5 at the left |
| covers with a value less than 41 px over the words at zero | 6 of 91 | 2, "38%" with 36 px and "37%" with 29: on the other side the value would be nearer to the other level |
| sheets with two studies whose source is false of the first | 7 of 126 | 0 |
| paragraphs of a sheet that end with a word alone | 45 | 0, and none takes a line more |
| results of a sheet with a place for each word | 248 of 252 | 248, and the same two sheets have none |

- The words of the 91 covers that can be drawn were read back from the drawn page and given to `Check`: it takes each, and 23 have their runs over the zero.
- "Disks of a server benchmark" takes two lines with its day. The day broke too, "27" on one line and "December 2026" on the next: now it never does.
- On "83%" faster to read apps, "3 runs" stands 10 px under the line of a level. The page allows it, and it is the tightest of the 23.

## Surface

None. The links of the slide and of the sheet open the same public page as before, at one commit of it.

## Rollout

Nothing is deployed. Who copies a page after this has the new one; a copy made before stays as it is: its sheet prints a grey ground on any printer, and its link opens a page whose numbers change with each run. The signal to go back is a red `TestACanvasIsDrawnAsItsPicture` on the machine of CI alone.

## Checks

- Run here on the final files, on `feb6408d`: the Go tests of Armorer, green, the comparison of each pixel included; the first commit alone in a copy, green too; the format and the lint of Go, Python, JavaScript, JSON, YAML, TOML and Bash; the licences; the generated files; the commit messages of the whole history and the two titles; `AGENTS.md` and `CLAUDE.md` byte for byte; the numbers of the ADRs, each one alone.
- Not run here: `task check` and `task test:unit` of the whole repository. The manager session runs them on the commits it pushes.
- The rebase had merged two changes of `studied` in `docs/slide_test.go` with no conflict, and a result of the boot took the day of the network. Read and mended: it takes the day of its own study. No test uses that day yet.
- What only CI shows: that its machine draws `docs/sheet.png` with the same pixels.

## Verified, and not

- Pages: 50 faults seeded one at a time in a copy, `source/faults.psv`. A test that says what is wrong stops 41, and the picture alone stops one, `balance` for `pretty`. Eight pass. Seven change words that no test reads, and `.ai-docs/code/docs.md` names them. The eighth takes `print-color-adjust` away from the cover, and nothing changes, since the style sheet gives Brand the same.
- Reader: 15 faults, `source/reader-faults.psv`, and the tests of `internal/result/` stop all. The eleven rows of `canvases.jsonl` that changed were worked out from the old rows by a script that does not read the Go code, and the reader gives the same.
- The faults found tests too loose: on the pages 92 px passed for 93, and `strong` for `p`; on the reader a `Check` that did not look at `Runs`. The critic found one more, `Runs` on an image or on a page. All are held now.
- The old and the new tests of the paper and of the address, on the same 13 faults, each on its own pages: each stops 11. The new ones alone refuse a link to `main`. The old one alone refused a cover with no `print-color-adjust`, the seventh above. Neither refuses a longer address that still fits its line.
- Printed by the pinned browser: with backgrounds off, the corner of the sheet was #F3F1F4 before and is #FFFFFF now; with backgrounds on it is #F3F1F4 in both. The node is #B184FF in each, and each PDF is one page of A4.
- The address answered 200 on 2026-12-30. At `0603ee21` the page has 298 and 151 Mbit/s, and that commit is in `main`. No test holds it: the job of the tests has no history of the repository.
- Not verified: the picture on the machine of CI. That who draws a cover does not forget the number: `Check` cannot see the room, so it takes a cover with no number too. A sheet on real paper. What another browser prints.

## Way back

Revert the second commit, and then the first: the page of the cover needs the form of the reader, and nothing else does.

## Independent critique

`.ai-docs/reports/reviews/2026-12-30-implementation-docs-cover-and-sheet-fixes/critique.md`.

11 findings in two passes, 11 accepted, 0 rejected, 0 to decide. The first pass found that the page told people to write words that the reader refuses, and that the page of the sheet did not say that a link is of a commit. The second found that no doc said what a cover does with no room on either side.

## To decide

Asked of `manager-sessioni-claude`, on the user's delegation, on 2026-12-30.

| # | Question | Answer |
| --- | --- | --- |
| 1 | A line for `.claude/skills/implementa/SKILL.md`, "Write and prove": "What a page tells its reader to make is given, whole, to the check of the project that judges it, when there is one." It would have caught A1 | waits for the user: the manager session is for it, and puts it in their list word for word |
| 2 | A line for "Reports" of `.ai-docs/README.md`: "A render keeps its colours: its palette is never reduced." It would have caught A5 | no: a mistake of this run alone |

## Sources

- The repository at `feb6408d`, 2026-12-30.
- `.ai-docs/reports/designs/2026-12-30-cover-and-sheet-to-copy.md` and its `source/`: `cover.js.txt` and `sheet.js.txt`, which `source/*.js.diff` change.
- The brand file in Figma, read through its connector on 2026-12-30, but for its page of type.
- `https://github.com/andreaaazo/monad/blob/0603ee219f29795d05afddc10c097feb8c58a598/monados/docs/benchmarks/network.md`, opened on 2026-12-30.
- The browser of `mise.toml`, chrome-headless-shell 159.0.8154.112, and Go 1.27.5.
