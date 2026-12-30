<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of page-grid-and-margin 1, the grid, 2026-12-30

- Skill: /implementa
- Commit: `feat(armorer): let the claims of a page take the room their proof leaves`, over `4557a01f`, on the branch `worktree-page-grid`.
- Answers: increment 1 of `.ai-docs/reports/designs/2026-12-30-page-grid-and-margin.md`, with the fixes of its review, `.ai-docs/reports/reviews/2026-12-30-design-page-grid-and-margin.md`, "ready with fixes".
- Increment 2 was done in the same run: `.ai-docs/reports/reviews/2026-12-30-implementation-page-grid-and-margin-2.md`. The mutation trial covers both, and stands here.

A *claim* is a measured result in large type. Its *proof* is the text beside it. The *seam* is the half line between the two, where the title and the table start too. A *fault* is a small change made on purpose, to see whether a test fails.

## Agreed

- From a window of 56 rem the column of the claims takes what the proof leaves, from 20 rem to 33. `page.claims` is born; `window.stack` goes, and its 23 rem stay as the number of the one table of the page.
- Level: **full**, by `.ai-docs/critique.md`: a published token is added and one removed.
- The session `manager-sessioni-claude` started the run and answered, on the user's delegation. One question, on 2026-12-30:

| Question | Options | Answer |
| --- | --- | --- |
| The example of "a value of your own", `--page-claims: 25rem` inside the query of 75 rem, makes the text of its section go back from 560 to 470 px at 1200, against driver 2 of ADR 0160. What does the page tell a product? | A: the example leaves the query, and the rule "inside the query" stays for every other value, with its reason; B: it stays, and the jump is told as a cost | **A.** "An example to copy cannot contradict ADR 0160" |

**The review had measured that example at 1200 and 1440 px alone,** the widths of its table, so it saw 400 px at both and no jump. The test now draws it just under and just over each width where the page changes: 895, 896, 1199 and 1200 px.

## Points

| # | Point | Files | Door | Proof |
| --- | --- | --- | --- | --- |
| 1 | Done. The grid: `page.names` 20 rem everywhere, `page.claims` 33, `page.measure` 32 everywhere, no `window.stack` | `tokens/*.json`, `cmd/generate/main.go`, `docs/web.md`, `CHANGELOG.md` | two-way until 1.0.0 | the tests below, on the old code |
| 2 | Done. The fixes of the review: a wide table starts at the margin, `--claims` on `body, [data-context]`, the advice on `flex: 1`, "never narrower than 20 rem" | `docs/web.md`, `tokens/claim_test.go`, `tokens/space_test.go` | two-way | the three tests of the review |
| 3 | Done, by answer A. The example of a product's own value stands outside a query, and the page says why the others go inside one | `docs/web.md`, `tokens/claim_test.go`, `tokens/browser_test.go` | two-way | `TestAValueOfYourOwnMovesTheClaimsOfItsSection` |
| 4 | Done. The five files that `docs/type.md` changed too, by "With the other works" of its design. `TestTheWebPageSaysWhereItsTableFolds` stays as main has it: the one of this design had the same name and held the same number, so it went, with a sentence that said the rule a second time | `docs/web.md`, `tokens/example_test.go`, `tokens/claim_test.go`, `CHANGELOG.md`, `.ai-docs/code/tokens/tests.md` | two-way | its own two changes, 22 and 24 rem, red |
| 5 | Done, more than agreed. A test holds the name `--claims`, which the page tells and which its own style declares | `tokens/example_test.go` | two-way | red with either one renamed |
| 6 | Done. The docs of the paths. "The tests of the page to copy" moved out of `code/internal/css.md` into a part of its own, `code/tokens/page.md`, since that doc passed 300 lines | `.ai-docs/code/`, `.ai-docs/topics/design/{type,space}.md` | two-way | read |

**Each new or changed test on the code before the increment** is red for the reason it names, but for two that hold a relation which was true already. Other faults turn those red: `TestAWindowFoldsBeforeItIsNarrow`, the seam past 75 rem; `TestRunLeavesOutTheLengthsThatTheViewsHaveNoUseFor`, each of its seven names taken out of the list of `cmd/generate/main.go`, one at a time. The tests that came from the trials below are red with the fault they answer.

**The renders.** Looked at, before and after: the page to copy at 390, 768, 1024 and 1199 px, in the report of increment 2, and a column of a product's own at 1199 and 1200. At 390, 768 and 1200 px the page is the same as before, pixel for pixel. Six columns in the table, and Product, at ten widths from 768 to 1920, were read by their numbers alone here; the review looked at them. `own-column-1199-1200.png` shows answer A, with both increments: above, 25 rem inside the query, and what is read goes back from 598 to 470 px at 1200; below, outside it, nothing moves.

## The faults

- `source/faults.py` lists from the diff each number, name and condition that the commit wrote outside the tests, and changes one at a time into a near one; `source/1.hand` adds those chosen by hand. **On the final code, 194 faults: 174 red, 20 green.** A red one fails a test or stops the generator.
- An earlier run of 189 had 25 green. Five had something to hold, and are red now: the name `--claims` in the text, the query for any other value of one's own, in three ways, and how many widths change a page.
- **Of the 20, 19 are words,** which `.ai-docs/code/tokens/unheld.md` covers: in the changelog the layer, the class, the paths outside `tokens/` and the name of what is removed; in `docs/web.md` the elements given as an example, the style for an article or a card, why a query asks for `screen`, `:root`, and two names swapped in the table of the properties; the words of `window.seam`. The last is `window.stack` left in the list of `cmd/generate/main.go`: no token has it, so nothing changes. `.ai-docs/code/cmd.md` says it.

## Mutation trial

One general-purpose subagent, with a copy of both increments, chose six faults. **One was caught and five survived.** Each of the five was planted again on the final code, and is red. Cost: 160,810 tokens, 6.3 minutes.

| # | Fault | First | Now |
| --- | --- | --- | --- |
| 1 | `docs/web.md`: the head of the table of the claims, 33 and 20 rem, swapped | survived | `TestTheWebPageSaysHowMuchRoomAPairWants` reads the head |
| 2 | `docs/web.md`: the query for any other value of one's own with `<` for `>=` | survived | `TestTheWordsSayWhereAWideWindowStarts` holds the whole query, and not its number alone |
| 3 | `docs/web.md`, the page to copy: `32rem` for `var(--page-measure)` | survived | `TestEachLengthOfYourOwnMovesTheColumnOfTheClaims`, new. The half line and the names of the package in the same place are red too |
| 4 | `internal/css`: the first length that grows may have any unit | survived | `TestWriteRefusesALengthThatCannotGrow`, its most and its least in pixels |
| 5 | `internal/css`: a length that nobody holds is skipped with no word | survived | the same test, with a path that no token has |
| 6 | `page.claims` left out of a sheet of paper | caught, by six tests | |

Faults 4 and 5 are of increment 2, and their tests are there. Fault 2 was opened by answer A: a test held that query whole while it stood in the example, and nothing did once it moved into a sentence.

## Surface

None: nothing listens, runs or keeps data.

## Rollout

- It reaches its readers with the push to the default branch: no version is published. Whoever copied the page takes the column of `.result` again, or a wide claim gets smaller: the changelog says so.
- After it, the owner sees `task check` and `task test:unit` green, and looks at the page to copy from 320 to 1440 px.
- The signal to go back: a proof narrower than 512 px where a claim stands beside it.

## Checks

- The unit tests of the module, on a copy of this commit alone and on one of the two together: 14 packages green. `fonts/` asks git for the root of the repository, which a copy has not: it was run in the worktree, on the two together, and is green.
- On the two together: the Go linters, the generated files, the licences, the commit messages of the whole history, the parity of `CLAUDE.md` and `AGENTS.md`, the numbers of the ADRs. All pass.
- Not run here, by the word of the manager session: `task check` and the unit tests of the whole repository, which that session runs on what it pushes.

## Verified

- **At each pixel from 320 to 1920,** `source/jump.mjs`: the text moves at 896 px, from 18 to 366, and by 38 px at 1200, the step of the margin that increment 2 takes away. The proof is never narrower. A column of 25 rem outside the query adds no jump.
- With six columns a table is 21 px too wide on the line from 896 to 1080 px, and fits at the margin at each width drawn.
- The Figma file, read only, again in this run: Strategic Foundations and Visual Alignment, unchanged.
- **Not verified:** people, a real tablet or phone, a second browser.

## Way back

Revert the commit of increment 2, then this one.

## Independent critique

- Level: full. No critic ran here: at this level the critics are those of the skills that follow, and the first is `/direzione-critica`, since what is seen changes. The fixes of the review "ready with fixes" were made here, so the work needs no new review (ADR 0016).
- The mutation trial is above. Nothing is left to decide, and no line for a skill is proposed.

## Sources

Read or run on 2026-12-30:

- The design, its review and their folders; the design of `docs/type.md`, "With the other works"; ADRs 0145, 0159 and 0160; `tokens/`, `internal/css/`, `cmd/generate/`, `docs/`, and their docs.
- Go 1.27.5 and golangci-lint, as `mise.toml` pins them; Chrome Headless Shell 159.0.8154.112; ImageMagick, for the renders side by side.
