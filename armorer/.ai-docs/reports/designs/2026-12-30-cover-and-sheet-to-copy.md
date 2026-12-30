<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Design of a cover and a sheet to copy, 2026-12-30

- Skill: /progetta
- Commit: `00bdbedb`, main.
- Designs increment 2 of `.ai-docs/reports/plans/2026-12-25-usage-rules.md`, in the structure of `.ai-docs/reports/designs/2026-12-25-usage-rules-structure.md`.

## Summary

- **`docs/cover.md` and `docs/sheet.md` are born, each with a page to copy and its picture, and `docs/results.md` takes the rules that nobody outside can read yet, with "A result as data" out of `README.md`.** Of the 49 rules not whole outside on 2026-12-25, 32 are left, and each gets its home here.
- **The three pages were filled by their own rules with all 126 real comparisons, not with two.** The slide holds 110, the cover 91 and the sheet 124. What stays out has words too long, 14 slides and 34 covers, or has no place for the words at zero, 2, 1 and 2. On the way the slide in main proved wrong: 23 comparisons that are "Not clear" had no place for a name by its rules.
- Level: **normal**, by "The level of a run" of `.ai-docs/critique.md`: words and pages that people read, no token added, renamed or removed, and each door two-way until 1.0.0. Four increments: slide, cover, sheet, results. The draft of each is whole and tried, in `2026-12-30-cover-and-sheet-to-copy/source/`, over a main that has `docs/type.md`.

A *claim* is a measured difference in large type. A *run* is one measure, drawn as a level line. The *step* is the thick line from one level to the other, the *node* the violet point that the claim touches, the *tie* the thin line that joins them to the *label*, the column of words. A *row under* its level is a value and its name in one row, below the runs.

## Goals

The problem, by the request: count what is really left, do that alone, and give for a cover and for a sheet of A4 a page to copy, tried on every real result.

| Goal | How it is told | On the draft |
| --- | --- | --- |
| Each of the 32 rules has its home | "The 32 rules", below; read against `homes.psv` | all 32 |
| Who has the package alone makes a cover and a sheet | `docs/cover.html` and `docs/sheet.html` open with the package, and `README.md` leads to both (`TestTheReadmeLeadsToEachPage`) | green |
| The pages hold on every real result | `source/slide.js.txt`, `cover.js.txt`, `sheet.js.txt`: 126 comparisons on each page | slide 110, cover 91, sheet 124; each of the others has its reason in `source/outcomes.psv` |
| What a page says is what its copy does | `docs/canvas_test.go`, `docs/slide_test.go` | green; of 118 seeded faults 111 fail a test that names the value, 3 the picture alone, 4 nothing |
| No rule stands twice | `docs/home_test.go`; `waits` loses 20 entries | green |
| It says nothing against `docs/type.md`, new in main | read rule by rule against the two copies; the tests of `docs/` and of `tokens/` | green; two lines became links to it |

**The request, held up to the facts.**

- **"Much is already out" holds:** 17 of the 49 are whole outside since. 32 stay: 15 on drawings, 15 on the pieces, 2 on data. Not little, and no filler: the form of the pages was decided on 2026-12-25.
- **"Tried on all the real results" finds more than it asks.** The rules of the slide were tried on the 71 that hold. "Not clear" was not, and its two levels stand close together: 23 of 55 had no place. That is a fault in main, and goes first.
- **A page to copy cannot save a cover whose words are too wide.** A row of a cover has 614 px, 25 letters or so. 34 comparisons have a longer row in every form that the reader of a result writes. Of the 91 that fit, 23 have no room for the number of runs, which may give way (ADR 0110): the page says so. The page says so, and `/copy-scrive` has the list.

The questions asked, with their answers: "To decide".

## Non-goals

- **The form.** The pieces are signed (ADRs 0062 to 0078, 0100, 0109, 0114). Each value here is theirs; where the page had to say in words what a drawing only showed, it is marked in "Choices".
- **Shorter words for the conditions:** `/copy-scrive`, from "The words that are too long".
- **A page for a slide with no result, an opening and a brand work:** the slide of words and the opening have no page to copy yet, and `README.md` says so. Their three rules (K14, K17, K26) are said in one line each.
- **Code that draws a result:** the pages are filled by hand. The scripts of this trial are sources of a report, no part of the package.
- **The text:** the least size, and that a cover is judged at a third, are in `docs/type.md` (T34). The two pages link to it.
- **K21, the space between the groups of a label:** both copies draw it, and no page says it, as for the slide, while the space is in revision.

## The 32 rules

| Home | Increment | Rules |
| --- | --- | --- |
| `docs/slide.md` | 1 | K11, for a slide |
| `docs/cover.md` | 2 | K2, K11, K13, K16, K25, K26, K27 |
| `docs/sheet.md` | 3 | K12 |
| `docs/results.md` | 4 | D4, D12, D13, D14, D15, D16, D18, D19, D20, D24, D25, D26, D27, D28, D29, R8, R24, K15, K18, K23, K24; and W2, which `homes.psv` puts there and the 49 did not count |
| `docs/slide.md` | 4 | K3, K14, K17 |

M11, S32, T34, R14 and R25 are whole outside already. D5, a trend that leaves zero, is none of the 32: it waits for the user, conflict 5 of the plan.

## Choices

Weights, in this order: true on every real result; one home for a rule; whole with the package alone; few words to read; few lines to keep.

### 1. How it is known that a page holds

| Option | True on every result | Lines to keep | Finds a fault when |
| --- | --- | --- | --- |
| Status quo: the two results of the page | no: 23 of 126 broke the slide in main (reproduced) | none | never |
| **A trial once, its scripts beside this report; the tests hold the copy, one result each** | yes, today | 0 of the trial in the package; 592 lines of tests and 110 more of the slide | the page, a token or the reader changes its own example |
| The 126 in the unit tests, each time | yes, each day | three scripts more, 28 KB, which say the rules a second time | a new result breaks a page |

- **Why it wins:** the third costs little time, 6 seconds for the slide, 6 for the cover and 9 for the sheet, but it needs a program that places words by the rules, which is the renderer that the project does not have yet: a second home for every rule, and never seen by who copies. The tests that stay catch each value of the page (below).
- **What it loses:** a new result can break a page and no test sees it. Accepted: each piece is read by a person once (K24), and `.ai-docs/code/docs.md` says to run the scripts again when results are added.
- **Rejected, the status quo:** the crit of the slide saw two results and passed it.
- **What would prove it wrong:** a third fault of a page that only the trial finds. Then the renderer comes first.
- **Confirmation:** none automatic; the open point.

### 2. Where a name goes when the two levels are close

The slide says three places. With "Not clear" the levels are close and the second name has none of them.

| Option | Of 126, with a place | The picture of the page | New rules |
| --- | --- | --- | --- |
| Status quo: over the level, in the row of its value | 101 | same | none |
| **The same row, under the level too** | 124 | same: no pixel | one place, the mirror of the third |
| The names in a legend | 126 (inferred) | changes | a legend, which D17 and the signed form refuse |
| Two scales, one for each drawing | not tried: D4 gives it to a difference too small to see | changes | a second drawing on a canvas with no room |

- **Why it wins:** it is the third place turned over, and a copy needs no new line of style. 22 comparisons take it, and one ends with the drawing. `RULE=main` runs the three places of main.
- **Two stay out:** 122 against 6,023 random writes, and the clock one hour ahead. There the words at zero have no place, as in the signed composition; the drawing leaves.
- **Risk:** who copies puts the row at the wrong side. `TestAValueCanStandUnderItsLevelWithItsName` does it as the page says and measures it.
- **Confirmation:** that test, and `TestARowIsOneLine`.

### 3. How a cover and a sheet reach who copies

| Option | One home | Whole with the package | Words to read for a cover |
| --- | --- | --- | --- |
| Status quo: "no page yet" in `README.md` | none | no | the README, and no measure of a cover |
| **A page for each, that says only where it differs from the slide** | yes | yes | 871, after the 1,391 of the slide |
| One page for the three, with a column for each | yes | yes | all three, about 2,900, at each reading |
| Two whole pages, each with every rule | no: `TestARuleStandsInOnePlace` is red | yes | most |

- **Why it wins:** who makes a cover reads the slide and then 13 lines of differences. The structure of 2026-12-25 named these files.
- **What it loses:** two pages open at once, as the slide with `docs/results.md`.
- **Confirmation:** `docs/home_test.go`, `docs/docs_test.go`.

### 4. Which side of its level a value takes on a cover

The signed covers show two sides and no rule.

| Option | Whole, of the 92 with words that fit | A value more than 40 px from its level | As said in words |
| --- | --- | --- | --- |
| Over always | 54: in 35 the value of the second group is nearer to the other level | 10 | short |
| Over, and under where over has no place | 90 | 22 | an order |
| **The side where it comes nearer** | 91 | 13 | one line |

- **Why it wins:** it is the rule that the slide has for its names, "as near to the level as the runs allow". The four pairs of sides are all used: 32, 30, 17 and 13.
- **What it loses:** two covers of one subject can have their values on different sides.
- The other two are rerun with `RULE=over` and `RULE="over first"`.
- **Confirmation:** `TestAValueOfACoverStandsOnEitherSideAtEitherEnd`, which sets the classes that the page names, and `TestACanvasPlacesItsPartsAsItsPageSays`: 10 px from each run, at most 118 from the level, nearer to its own. It found 8.8 px in the first draft of the cover.

### 5. The address on a cover

| Option | Width, of 614 px | Where it leads |
| --- | --- | --- |
| `github.com/andreaaazo/monad`, as the slide | 761: two rows, and four rows are taken | the project |
| `andreaaazo/monad` | 470 | no address to who reads it |
| **`github.com/andreaaazo`** | 574 | the owner, whose first project it is |

- Chosen by the manager session, on the user's delegation. The whole address is in the link that shows the cover: an image opens nothing.
- **Confirmation:** `TestACanvasSaysWhereItComesFrom`.

### 6. The height of a sheet

A sheet has 804 px for its two results. With 402 each, the label of the last one passes the margin in 94 of the 126 sheets by 9.6 px and in 5 by 34.6, since it holds the source too.

| Option | Sheets whole | What it costs |
| --- | --- | --- |
| Status quo of the signed form, 402 and 402 | 27 | none |
| A smaller label | 126 (inferred) | under 12 pt: refused by T34 and by `docs/type.md` |
| **The last result takes height from the first** | 124 | two scales that differ, which two units have anyway |

- **Why it wins:** nothing changes size, and the first drawing keeps 92% of its scale at the least.
- **Confirmation:** `TestThePageOfACanvasSaysWhatTheOtherCasesTake` holds 402 and 804; the trial holds that it is enough.

### 7. "A result as data" out of the README

| Option | One home | The README |
| --- | --- | --- |
| Status quo | 20 phrases said twice, listed in `waits` | 135 lines of a contract that a reader of colours does not need |
| **In `docs/results.md`, only what joins several members** | yes | leaves |
| A page of its own, `docs/data.md` | yes | leaves; but the example is in `docs/results.md`, and a claim cannot be written without both |

- The members of the contract are described in `results/result.schema.json`: the page does not say them again. The lists of refused words are whole, and `TestDocsListTheWordsThatATextRefuses` moves with them: it caught two lists that the draft had lost.
- **Left out on purpose:** the arithmetic of `digits` past what its description says, since the refusal gives the number to write; the choices of the words of a direction, which the schema lists; and three examples of a refused word.
- **Confirmation:** that test, `TestDocsShowWordsThatAreRead`, `docs/home_test.go`.

## Conflicts

- **True on every result against few lines to keep:** the first wins today, by a trial; the second wins in the tests.
- **A cover for each result against words of 56 px:** the size wins. Smaller words are under 18 px on a phone.

## Pre-mortem

1. **A cover was made with a condition left out, because its row did not fit.** The page says it twice: "A condition never leaves. Shorten it, or the result has no cover: use its slide." No test sees a cover made outside. What changed: the rule stands in the item on the rows, where the hand is, and not among the principles.
2. **The picture of a page was red on the machine of CI, and three pictures held the increments back.** The one of the slide has not been drawn there yet: the run of CI on main was cancelled or waits (`gh run list`, 2026-12-30). What changed: each picture is a test alone, and the lengths, the styles, the words and the places have theirs, so the picture can go without loss of a value.
3. **The words of the pages went stale while the space and the type changed.** What changed: each value of the two tables is worked out from its token; the drafts were laid again over main when `docs/type.md` reached it, and stayed green but for a row of a table.

## Doors and blast radius

- Every choice is a two-way door: a page, a picture and a test, undone by a revert. The names of the pages may change until 1.0.0. No package is published.
- It reaches no deployment. What stops if it is wrong: a copy with a word over a run. What tells the owner: who made it.
- The address `README.md#a-result-as-data` goes. One link of ours used it, in `docs/web.md`; none is known outside.

## Surface

None: no code that runs in a product. The three pages load the style sheet of the package and its fonts, nothing from the web.

## Data and code

None: the package has no deployment.

## Tests

All in the unit tests, on this machine and in CI; none is long.

| Test | What it holds | Choice |
| --- | --- | --- |
| `TestAValueCanStandUnderItsLevelWithItsName`, `TestARowIsOneLine` | the row under the level, made as the page says | 2 |
| `TestACanvasTakesItsMeasuresFromTheTokens` | 19 values of `docs/cover.md`, 18 of `docs/sheet.md`, and each length of the copies | 3 |
| `TestACanvasSetsItsWordsInTheStylesOfItsMedium` | family, size, weight, line and spacing of each text | 3 |
| `TestACanvasShowsWhatItsStudyMeasured` | the words, by `Check` of the reader; runs, levels, step, and the words for who does not see | 3 |
| `TestACanvasPlacesItsPartsAsItsPageSays` | the whites, the distances, one line for each word, the scale, the margins, the theme | 4, 6 |
| `TestACanvasSaysWhereItComesFrom` | the date, the study, the address, who signs | 5 |
| `TestThePageOfACanvasSaysWhatTheOtherCasesTake` | four rows, 402 and 804 px, how a row ends with the drawing | 2, 3, 6 |
| `TestACoverSaysNotClearInOneRow` | "Not clear", made as the page says: 112 px, one row, the tie 32 px under it | 3 |
| `TestACanvasIsDrawnAsItsPicture` | each pixel | 3 |
| `TestDocsListTheWordsThatATextRefuses` and the two beside it | the lists of the contract, now in `docs/results.md` | 7 |
| `TestARuleStandsInOnePlace` | no seven words twice | 3, 7 |

**Seeded faults:** 118, by `source/faults.py`, each with what saw it in `source/faults.psv`: a value of a page or of a copy moved to a near one, narrower or wider, a part taken away, a word changed, a link broken. 111 fail a test that names the value. The picture alone sees three: the white before the first letter of a claim, on both, and a value of the cover that loses its `end`.

**What no test holds, and a review reads:**

- the faults marked `NONE` in `source/faults.psv`: "10 px clear" made smaller (made larger it fails), "12 points apart", where the span of a value goes in a row under its level, and a name that is the start of another, `--height` for `--height-of-one`;
- every other word of the pages, as for the slide: which kind of cover a page takes, what leaves first, the initials on a wallpaper, and the 24 rules of increment 4;
- that a page holds on a result that is not its own: choice 1;
- that the PDF of the sheet is one page of A4: tried by hand with the pinned browser, `Pages: 1`, 595.92 × 841.92 pt, its letters inside.

**The drafts of the tests are not clean for the linter:** 81 findings on the four diffs, most of them long lines. `/implementa` clears them; the tests stay these.

## The words that are too long

For `/copy-scrive`. Few phrases, said by many.

- **34 covers,** for 26 rows, from six phrases: "Per second", "flush at no cost", "First read" with the name of a server, "random writes", "game read again", and two values in one row, as "monados: 2, disko: 86,778". They pass 614 px by 8 to 230. By measure: random writes 6, synced writes of 4 KiB 5, random reads 5, a game written by reading it again 5, the image of a virtual machine read after random writes 4 and after that game 4, the first read of programs 3, the save of a game 2.
- **14 slides,** from four conditions: "For the large data of a server with three simulated hard disks, …" (6), "Where emptying the cache of a disk takes no time, …" (4), "On a second read, after random writes, with a simulated NVMe and no AES" (2), "On a second read, after random writes, on the simulated NVMe of a desktop" (2). Ten pass the canvas by 10 px and four by 66. The drawing can leave; one shorter line is better.
- The clock one hour ahead has no place for its zero on any canvas: it goes to a table, as already decided.

Each one by name: `source/outcomes.psv`.

## Plan

| # | Increment | Files | Tests | Docs, ADRs |
| --- | --- | --- | --- | --- |
| 1 | The slide holds "Not clear" | `docs/slide.md`: the fourth place, a row that ends with the drawing, "Not clear" without a node, a run higher than every word, conditions too long; `docs/slide.html`: `white-space: nowrap` on the words of the drawing | the two of choice 2, and the white over a run | `.ai-docs/code/docs.md`; no ADR |
| 2 | The cover | `docs/cover.md`, `docs/cover.html`, `docs/cover.png` with its licence; a row of `README.md`; two places of `CHANGELOG.md` | `docs/canvas_test.go`, for the cover; the helpers of `docs/slide_test.go` take a page and a medium | the same, and its open point on the scale of a cover goes |
| 3 | The sheet | `docs/sheet.md`, `docs/sheet.html`, `docs/sheet.png` with its licence; a row of `README.md`; two places of `CHANGELOG.md` | the sheet in the same test; the date and the address | the same |
| 4 | The rules of a result, and its data | `docs/results.md`; "A result as data" out of `README.md`; three lines of `docs/slide.md`; a link of `docs/web.md`; the comment of `results/given_test.go` | `results/text_test.go` reads the page; `waits` loses 20 entries | the same; `.ai-docs/code/results/unheld.md`, which names the section |

- Each is green alone in this order, and is reverted from the last one back: tried, one commit each. In another order they conflict, or leave a link to a page that is gone. The drafts are `source/1-slide.diff` to `source/4-results.diff`; the pictures are those of this folder.
- **What `/implementa` looks at again:** each picture, at its size of use; the PDF of the sheet, by hand.

## Rollout

- Each increment reaches its reader with main, and with the package once one is published. Old and new coexist in nothing: a page replaces "no page yet".
- What the owner looks at after each: `README.md` on GitHub, the row of the page, the picture; `docs/cover.html` opened from a copy of `armorer/`.
- The signal to go back: a red picture on a machine and on no other. The picture goes, not the page.

## To decide

Asked of the manager session, which decides on the user's delegation.

| Question | Recommended | Answer |
| --- | --- | --- |
| The address on a cover: the whole one takes two rows of the four | `github.com/andreaaazo` | yes |
| The fault of the slide in main: here, or alone and first | alone and first | yes: "it is wrong today in main"; the picture does not change |
| A condition too wide for a cover | shorten it, or no cover; the list goes to `/copy-scrive` | yes |
| How many increments, and "A result as data" with them | four; of `README.md` that section alone | yes: "the other lines of the README are the user's" |
| The row of `README.md` that says "no page yet" for a cover and a sheet | it changes, with each page: it becomes false, and `TestTheReadmeLeadsToEachPage` asks for the two links | yes: "that row alone", and "no page yet" stays for a slide with no result |

No door is one-way.

**One proposal, for the user alone, not asked yet:** in `.claude/skills/progetta/SKILL.md`, "Phase 4", beside "Each command the report gives": "A step that a page gives its reader is carried out by its words alone, in each case it names, never by a script that writes its own." It would have caught finding 1. The manager session leaves the lines of the skills to the user.

## Independent critique

- Level: normal, because every door is two-way and no token changes.
- Critic: `.claude/agents/critic.md`.
- Count: 10 findings: 10 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 181,922 tokens, 12 minutes.
- Brief and reply, word for word but for the folders of this machine: `2026-12-30-cover-and-sheet-to-copy/critique.md`. The numbers of the text above are those after the fixes.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted | `left` and `right` count from opposite edges. The cover has a class `end`, `cover.js.txt` uses the classes of the page, and the 126 come out the same; a test sets each side and end | `bar:` the proposal in "To decide" |
| 2 | Accepted, the count kept | ADR 0110: "the statistic and the number of runs may give way, never the condition nor a name". The first bullet of the page now says it, and the design counts the 23 | `work:` a page said a rule without its exception |
| 3 | Accepted | rerun with `RULE=main`: 25 with no place, 23 of them "Not clear", so 101 had one. The 32 came from a script that was not kept | `held:` `.ai-docs/principles.md`, 15 |
| 4 | Accepted | `checkCanvas` of `internal/result/spoken.go`; the page names pairs and trends | `held:` `.ai-docs/code/docs.md`, "What no test holds": each increment is read against what it moves |
| 5 | Accepted | the section read again item by item against the schema: (a) to (e) are in the page, and choice 7 names what is left out | `held:` the same line |
| 6 | Accepted | `rules.psv`, D27 and K18: both whole now | `held:` the same line |
| 7 | Accepted | item 5 of `docs/cover.md` says "Per second" and "First read" | |
| 8 | Accepted | reverted one by one from the last, green at each step; "Plan" says so | |
| 9 | Accepted | `RULE` in `fill_test.go.txt`: 54, 90 and 91 again | |
| 10 | Accepted | the test has a new name, and the 10 px are asked of the page | |

### Rebuttal

None: no finding was rejected.

## Sources

- The plan and the structure named above, with `source/homes.psv` and `source/rules.psv`; `.ai-docs/reports/systems/2026-12-24-composition-of-media-3.md`, the signed form; ADRs 0062 to 0078, 0088, 0100, 0102, 0103, 0107 to 0119, 0132, 0141, 0155; `.ai-docs/topics/design/composition.md` and `data.md`. In the repository at `00bdbedb`.
- Figma, *Personal Brand → Main*: Brand Foundations and Color Specification, read through its connector on 2026-12-30, never the page Typography.
- The 126 comparisons: `results/testdata/monados/` with `results/monados.json`, through `Pieces` and `Check` of `internal/result/`. `source/dump_test.go.txt` writes them, in the folder `results/`; `source/fill_test.go.txt` runs a script on a page, in `docs/`: `PAGE=cover.html JS=cover.js DATA=all.json OUT=cover.json go test ./docs -run TestFill`.
- Drawn with the Go and the Chrome Headless Shell that `mise.toml` pins, 159.0.8154.112. The tables of small pictures: Pillow, each at a quarter of its size or less, in 48 colours.

**Not verified:** the pictures on the runner of CI; the cover in the preview of a real service, which may cut or shrink it; the sheet on paper; the copies in Firefox and Safari.
