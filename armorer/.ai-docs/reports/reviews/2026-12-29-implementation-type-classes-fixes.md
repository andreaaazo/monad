<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the fixes of the type classes, 2026-12-29

- Skill: `/implementa`
- Commit: over `e1a97dfb` of `main`, in the worktree `type-classes`; the change is the one commit that brings this report. It was begun on 2026-12-29 over `d7e451de`, which is `422af3f5` in `main`, and ended on 2026-12-30.
- Answers: findings 1 to 11 of `.ai-docs/reports/crits/2026-12-29-type-classes.md`, "ready with fixes".

Words used here. *The page*: the whole page of HTML that `README.md`, "Text in a web page", now gives to copy. *A fault*: a small change made on purpose, to see whether a test fails; one that no test sees *survives*.

## Agreed

- The eleven findings, in one commit. Finding 4 by the rule in `README.md`, decided by the session `manager-sessioni-claude` on the user's delegation; the value in the tokens waits, first in the open points of `.ai-docs/topics/design/type.md`.
- The page is short and true, and tried with the published package alone, as the same session asked.
- Level: full, that of the crit whose fixes it makes.

## Points

| # | Point | Where | Proof |
| --- | --- | --- | --- |
| 1 | Done. A reset stands in a layer named before `armorer`; without it a title is as small as the text | the page and its first sentence; "Colours in a web page" sends there | `TestThePageOfTheReadmeHoldsWithThePackageAlone`: each part of eight classes, beside the reset of the page |
| 2 | Done. A claim is centred on its proof, `--space-within` apart | the page | the same test: within half a pixel at both ends from 1200 px, centred wherever the two stand side by side, `space.within` apart |
| 3 | Done. A path breaks at any letter, and a command wraps | `.type-code` in the sheet, `Machine` in `internal/css`; the page | the same test at 320 px, with a path of 60 letters in a cell and in a command; `TestWriteGivesEachStyleAClass` |
| 4 | Done. `text-wrap: pretty` in the page, with what it is for and that Firefox ignores it | the page | the same test, and `TestReadmeNamesTheRulesOfItsPage` |
| 5 | Done. Which elements need a class, and which keep the colour of the browser | `README.md` | words |
| 6 | Done. The page: a title, a claim with its proof, a table, a command; its numbers are those of the boot benchmark | `README.md`, `CHANGELOG.md`; `tokens/example_test.go`, `example.js` | the page is saved as it is written, opened at six widths and printed; `fonts/faces_test.go` reads its own section |
| 7 | Done. The browsers with no `text-box` | `README.md` | words; drawn here with the property off: a row of 98 px for 84 |
| 8 | Done. A class is upright | `font-style: normal` in the sheet | the browser test, inside a slanted text |
| 9 | Done. On a link the class goes on the element around it | `README.md` | words |
| 10 | Done. Two claims compared take each its own class, and a claim is looked at in 320 px and at 200% too | `README.md` | words |
| 11 | Done. `.type-data` goes on the cells | `README.md`, and the page does so | words |

Doors: all two-way. No public name changes; nothing is released.

**Each new or changed test was seen to fail:** on the sheet of `d7e451de` the browser test names `font-style` in every class and the break of `.type-code`, the literal of `internal/css` failed before the code was written, and the tests of the page failed on the faults below.

**What `main` changed under the page while it was written,** and the page now follows: a row that is only read is 36 px, by `space.read-row` (ADR 0144), where its rows were of 30; a name in a table takes `type.label`, where the names of its rows had the running text.

## Mutation trial

By a subagent that did not write the change, on the change as it stood before the rebase; its brief and its reply are in `trial.md`, beside this file. Each survivor was made again on the last version, by `source/survivors.py`.

| # | Fault | Then | Verdict, and what sees it now |
| --- | --- | --- | --- |
| M1 | the page folds on paper too, without `screen` | survived | accepted: the test prints the page, and names the side of the claim |
| M2 | the link of the faces goes to a file that is not there | caught | – |
| M3 | the three claims leave the lists of what `.type-code` and `.type-strong` take, the literal updated with them | survived | accepted: `TestTwoClassesTakeFromEveryOther` wants every other class in each list |
| M4 | `:where()` for `:is()` in the same lists | caught, on paper | – |
| M5 | the script measures the box of the claim and not its letters, then the claim goes to the wrong side | survived | accepted: the test also wants the `justify-self` of the claim |
| M6 | `window.seam` at 60 rem, with its row and its sentence | survived | accepted: the test reads its widths and its distances from the tokens |

Faults seeded here, each alone in a copy that is green with none:

| Where | Faults | Caught | Do not build | Survive |
| --- | --- | --- | --- | --- |
| the new code, before the rebase, which did not touch it | 16 | 13 | 3 | 0 |
| the page, `source/faults.py` | 55 | 48 | – | 7: four lines that a browser adds by itself or does not draw, two margins, and the space between the parts |
| the names, links and numbers of the texts | 54 | 32 | – | 22: names of HTML elements, versions of browsers, sizes of a window to look at, and the numbers of the benchmark |

`.ai-docs/code/tokens/unheld.md` names the survivors. The first round of the page let a wrong gap, a wrong fold, a head of the table in the centre and a claim on the wrong side pass: each is now caught.

## Surface

None: one static file, which a page links.

## Rollout

- It reaches a page with the merge, when the page takes the new sheet. No page does today.
- After it, from `armorer/`: `task generate:check` shows no difference, and `task test:unit` is green.
- The signal to go back: CI red on the default branch.

## Checks

- The linters of Go and JavaScript on Armorer, and the tests of the five packages touched, `internal/css`, `cmd/generate`, `fonts`, `docs` and `tokens`: green.
- **Not run here:** the check of the whole repository and the other packages, which the session `manager-sessioni-claude` runs once on the commits of several sessions together.

## Verified

- **The page, looked at as a reader gets it:** saved beside the files that `git archive` gives of the package, and drawn by the pinned browser: `copied-1440.png`, `copied-390.png`, `copied-paper.png` and `copied-product-dark.png`. In a narrow window and on paper a claim has one size, less than three lines: there it is centred on its proof, and does not reach its two ends.
- Of the pages of the crit one was drawn again with the new sheet, the one of the network at 320 px: the same to the pixel. The others were not.
- A table with a path of 60 letters at 320 px: the path breaks in nine lines, the other columns keep their words whole, nothing scrolls.
- The numbers of the page: `../monados/docs/benchmarks/boot.md`, 7.34 s and 15 s, median of 3 boots. Nothing holds them there: a new run may change that file, and the page stays true of its own.

Not verified: Firefox and Safari; a screen reader; a printed sheet; a page made by a person who has only the package. The Figma file was read earlier the same day by this session, and not again.

## Way back

`git revert` of the commit, alone.

## Independent critique

- Level: full, as the crit whose fixes it makes.
- No critic ran here. The full review is one, before 1.0.0, on all the names together: `.ai-docs/topics/design/type.md`, "Open points".
- Trials: M1 to M6, above. Count M: 6 faults, 4 survived, 4 accepted, all now caught. Cost: 138,835 tokens, 6.9 minutes.

## Sources

- The crit with its two critics; ADRs 0083, 0090, 0098, 0133, 0134, 0141 and 0144.
- MDN browser-compat-data, `main` at `ce49519efbe8`, on 2026-12-29: the value `pretty` in no Firefox; `text-box` in Firefox from 154 and Safari from 18.2.
- Tools, as pinned: Go 1.27.5, golangci-lint 2.16.0, Biome 2.6.12, Chrome headless shell 159.0.8154.112.
