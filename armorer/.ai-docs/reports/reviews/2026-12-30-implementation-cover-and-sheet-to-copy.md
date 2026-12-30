<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of cover-and-sheet-to-copy, 2026-12-30

- Skill: /implementa
- Commits, on the branch `worktree-usage-rules-results-page`, the first already in main as `d2551be5`: `docs(armorer): give the slide a place for a name between close levels`, `docs(armorer): give a measured result a cover to copy`, `docs(armorer): give two measured results a sheet of a4 to copy`, `docs(armorer): give the data of a result its place in the guide`. The design read is in `fec85aa4`.
- Implements: `.ai-docs/reports/designs/2026-12-30-cover-and-sheet-to-copy.md`, increments 1, 2, 3 and 4.
- Beside it, in `2026-12-30-implementation-cover-and-sheet-to-copy/`: two pictures, `critique.md`, and `source/`, with the script that seeds the faults and what saw each.

Words used here: a *fault* is a small change made on purpose, to see whether a test fails. A *run* is one measure, drawn as a level line. A *row* is a value and its name in one line. A *canvas* is a slide, a cover or a sheet.

## Agreed

- The four increments of the design, each a commit, green by itself. The session `manager-sessioni-claude` started the run, on the user's delegation: "four commits in a row, one for each increment, each green by itself; first the hole of the slide".
- Level: normal, because each door is two-way until 1.0.0: pages and tests, no token and no contract changed, nothing that reaches a deployment. Two critics, one for the first commit, which went ahead alone, and one for the other three.
- No ADR: each rule is a signed one, or a choice of the design that is cheap to undo.
- The brand file in Figma was read through its connector on 2026-12-30, for the design, and not again: the connector did not answer during this run. Nothing here needed more of it.

## Points

| # | Increment | Files | Door | Proof |
| --- | --- | --- | --- | --- |
| 1 | Done. The slide has a place for a value and its name between two close levels | `docs/slide.md`, `docs/slide.html`, `docs/slide_test.go` | two-way until 1.0.0 | `TestAValueCanStandUnderItsLevelWithItsName`, `TestARowIsOneLineAndCanEndWithTheDrawing`, `TestASlideThatIsNotClearKeepsItsTieAlone`; `slide-not-clear-before-after.png` |
| 2 | Done. A cover to copy | `docs/cover.md`, `docs/cover.html`, `docs/cover.png`, `docs/canvas_test.go`, `docs/cover_test.go`; one row of `README.md`; `CHANGELOG.md` | the same | 15 tests on each canvas, and six on the cover alone; `less-is-better.png`, left |
| 3 | Done. A sheet of A4 to copy, with two results | `docs/sheet.md`, `docs/sheet.html`, `docs/sheet.png`, `docs/sheet_test.go`; the same row of `README.md`; `CHANGELOG.md` | the same | the same tests, and five on the sheet alone; `less-is-better.png`, right |
| 4 | Done. The rules of a result that nobody outside could read, and its data | `docs/results.md`, three lines of `docs/slide.md`, a link of `docs/web.md`; "A result as data" out of `README.md` | the same | `TestDocsListTheWordsThatATextRefuses`, `TestDocsNameEachKindOfAResult`, `TestDocsNameMembersThatTheContractHas`, `TestARuleStandsInOnePlace` |

**Where the commits differ from the drafts of the design, and why:**

- **`docs/slide.md` places the value and its name together.** By the draft, followed to the letter, nobody reached the fourth place: the name has room at the first, and it is the value that has none (critic A, finding 1).
- **"Not clear" has one home.** What to take away from the copy is in `docs/slide.md`; the cover says only what it adds, and the sheet nothing.
- **A value stands in the lane of its median, over the highest run that it meets.** The scripts of the design did so, and no page said it. On a sheet "15.20" is wider than its run, and lay on the next one. It is in the third commit, since the first was already on its way.
- **A sheet says how its second result holds:** which parts to copy, and which to move.
- **The words of a share are refused in each phrase, whatever the unit.** The draft said "of a share" alone, and the reader refuses them always.
- **From six runs on, a cover and a sheet write the level alone.** The draft asked for the lowest and the highest everywhere, and its own sheet did not write them.
- **The image of a cover needs its words beside it,** for who does not see it. The draft said nothing.
- **The tests are written again:** the drafts had 81 findings of the linter. One file holds what every canvas has, one the cover and one the sheet. New in them: the roles of the parts, the place of the tie, of the step and of the label, the title and the two claims that the cover gives.

## Surface

None: pages, pictures and tests. The copies load the style sheet and the fonts of the package, and nothing from the web.

## Rollout

Nothing is deployed. Each commit reaches who reads the repository with main. `README.md#a-result-as-data` is gone: our one link to it is moved. The signal to go back is a red picture on the machine of CI alone: then its test goes and the picture stays, as decided for the slide.

## Checks

- `task check` and `task test:unit` on the whole repository: green, once, on the four commits over `c011b247`. Three lines of `docs/cover.md` were broken in other places while they ran; one test of the names in `docs/results.md` and this report came after. The manager session runs both again, on what it pushes. The tests of `docs/` and of `results/` and the linter ran again after those.
- Each commit by itself: `go vet`, and the tests of `docs/` and those of `results/` that read the page, green at each of the four.
- The format and the lint of Go, JavaScript and JSON, the licences, the commit messages of the whole history, `AGENTS.md` and `CLAUDE.md` byte for byte.
- The PDF of each copy is one page: the slide 1440 × 810 pt, the cover 900 × 473, the sheet A4.
- **What only CI shows:** that its machine draws the three pictures with the same pixels.

## Verified, and not

- **Followed by hand, by the words of the pages alone,** in the pinned browser: a slide that is "Not clear" with two close levels, a cover where less is better, a sheet whose two results hold. The two critics did more of them, each with real results.
- **The 126 real comparisons were not filled again:** the two copies are those of the design, byte for byte, and `docs/slide.html` has the line that the design tried.
- **Seeded faults:** 1,491, by `source/faults.py`, each with what saw it in `source/faults.tsv`. They come from the lines that the four commits add to the pages and to the copies: each number a step up and down, each name, link and text spoiled, each line of a copy taken away. 1,196 fail a test that says what is wrong, 140 the picture alone, 155 nothing. Those are the numbers of the items of a list, the year of the notice, the words of a picture, the figures of an example, a letter of a style past what an eye or a test can part, and tags that the browser closes by itself. The faults of the copies ran before the last fixes to the tests, and were not run again but for the title of the sheet.
- Not verified: a sheet on paper, a cover in the preview of a real service, any browser but the pinned one.

## Way back

Revert the commits from the last one back. In another order they conflict, or leave a link to a page that is gone.

## Independent critique

`.ai-docs/reports/reviews/2026-12-30-implementation-cover-and-sheet-to-copy/critique.md`.

- Level: normal, because each door is two-way and nothing reaches a deployment.
- Critic: `.claude/agents/critic.md`, twice: A on the first commit, B on the other three.
- Count A: 7 findings: 7 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 136,267 tokens, 4 minutes.
- Count B: 9 findings: 9 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 242,276 tokens, 8 minutes.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| A1 | Accepted | in the 22 comparisons that take the fourth place the name has room at the first, and the value none. The page now places the two together, and says which value has no other place | `work:` the script judged the two together, and the page only one. The line that the design proposed for `/progetta` holds this class; it waits for the user |
| A2 | Accepted | the two tests now take "before", "lowest", "lower" and the three parts from the page; each turned round is red | `held:` `.claude/skills/implementa/SKILL.md`, "A sentence that tells a reader what to do" |
| A3 | Accepted | the other level now stands under the row, where the test can fail | |
| A4 | Accepted | the four names are looked for as classes; `fall` renamed is red | |
| A5 | Accepted | "99 px ... and at least 86 px to the top of the highest run": both hold | |
| A6 | Accepted | "the four places" | |
| A7 | Accepted | "Where any of these words has no place, the drawing leaves" | |
| B1 | Accepted | `result.Read` refuses "percent" and "pct" in `phrase` and in `words` with Mbit/s, and takes "％" there. The row says so, and a test holds each list to its row | `held:` the same line of `/implementa` |
| B2 | Accepted | `.ai-docs/topics/design/data.md`: only a slide has the lowest and the highest. `docs/results.md` names the exception | `work:` two increments written on two days, each true alone |
| B3 | Accepted | found by the author too, on the same result; `less-is-better.png` is after the fix | `held:` the checklist of `/revisiona`, "A rule that a doc gives to copy is tried as its reader copies it" |
| B4 | Accepted | a line of "Copy it", and `TestTheSecondResultOfASheetCanHold`, which moves the parts that the page names | `held:` the same line of the checklist |
| B5 | Accepted | now red: the look of each canvas, the four lines, "after its last run", "starts at", the number of kinds, the draft, the 40 characters, where each word is refused. Not held, and named in `.ai-docs/code/docs.md`: "from nine lanes on", "from six on" | `held:` the same line of `/implementa` |
| B6 | Accepted | the title of the tab is compared with the one of the page | |
| B7 | Accepted | the last item of `docs/cover.md` | |
| B8 | Accepted | the item on `phrase` of `docs/results.md` | |
| B9 | Accepted | both mended | |

### Rebuttal

None: no finding was rejected.

## Sources

- The repository at `c011b247`, 2026-12-30.
- The design above and its folder; `.ai-docs/reports/systems/2026-12-24-composition-of-media-3.md` and ADRs 0062 to 0078, 0100, 0103, 0107 to 0119 and 0141, as the design read them.
- `results/testdata/monados/` and `results/monados.json`, for the 126 comparisons.
- The browser of `mise.toml`, chrome-headless-shell 159.0.8154.112, Go 1.27.5 and golangci-lint 2.16.0.
