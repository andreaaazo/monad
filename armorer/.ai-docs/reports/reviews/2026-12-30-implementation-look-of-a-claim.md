<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the look of a claim, 2026-12-30

- Skill: `/implementa`
- Commit: over `5fb6f037`, in the worktree `look-of-a-claim`; the change is the one commit that brings this report.
- Answers: the fifteen findings of `.ai-docs/reports/crits/2026-12-30-type-claims.md`, "ready with fixes".

Words used here. *A claim*: a measured value in large type, as "7.34 s". *Its proof*: the lines beside it. *The seam*: the line where claims end and all that is read starts. *A fault*: a small change made on purpose, to see whether a test fails.

## Agreed

- All fifteen, already decided, by the session `manager-sessioni-claude`, on the user's delegation; one work and one commit.
- Closed by the crit and not touched: no `--claim-width`, and the space between a number and its unit as signed.
- Level: full, the level of the crit it fixes. What a claim asks of the box around it is a one-way door from 1.0.0 (ADR 0133).

## Points

Every point is done. Each is a two-way door until 1.0.0. The page is the one to copy of `docs/web.md`.

| # | Point | Files | Proof |
| --- | --- | --- | --- |
| 1 | Title, proof, table and command start on one line; **two sentences more**, below | the page, its words | `TestThePageToCopyHoldsWithThePackageAlone` reads where the letters of each start, at nine widths, in the three contexts and on paper |
| 2 | Two results compared, one line apart | the page | the same: two results, `space.next` between them |
| 3 | What stretches the pair no longer makes the claim taller; **only `align-content`**, below | the page, its words | `TestAClaimIsWholeAndNeverTallerThanItsProof`, two runs in a product that stretches each pair |
| 4 | A margin of a product or of a reader no longer counts as lines | the page, its words | the same runs, with a margin on each `<div>` and `<p>`; the reader's spacing now has the one between paragraphs |
| 5 | What to do in an article or a card; **the last words are others**, below | the words | the 66, 53 and 20 rem are worked out from the tokens: `TestTheWebPageSaysHowMuchRoomAPairWants` |
| 6 | Two claims compared have one size | the words, the page | the page, by its two heights; the words, nothing: `unheld.md` |
| 7 | On a phone with the text at 200% the page is as wide as the screen | the page | `TestThePageToCopyIsAsWideAsAPhone`, at 390 and 320 px, with the text at 100% and 200% |
| 8 | The claim shrinks beside fewer lines from 56 rem | the words, by 14 and 15 | as 15 |
| 9 | The figures of the table end on one line | the page | the page: where the figures and their head end |
| 10 | Two paragraphs of proof go inside its `<div>`; **each in one of its own**, below | the words | nothing: `unheld.md`. Drawn: `source/around.mjs` |
| 11 | Every proof has its measure, and not the last alone | the page | the page, with a second pair put in one `.result` |
| 12 | Past 90 rem the page is centred | the page | the page, at 1440 and at 1920 px |
| 13 | A number does not part from its unit | the page | `TestThePageToCopyKeepsANumberWithItsUnit` |
| 14 | What to do first comes first | the words | the words, nothing: `unheld.md` |
| 15 | From 56 rem a claim beside its proof is as tall as it | `internal/css/{css,values}.go`, `cmd/generate/main.go`, `tokens/generated/armorer.css`, `tokens/space.tokens.json`, the page, `docs/program.md`, ADR 0159 | `TestWriteGivesEachStyleAClass`, `TestWriteRefusesAWidthThatNoStyleCanStandBesideFrom`, `TestRunRefusesFaultsAndWritesNothing`, `TestAClaimIsWholeAndNeverTallerThanItsProof` at 896, 1199 and 1200 px, `TestAProgramIsToldWhichClaimStandsBesideItsProof` |

ADRs 0096, 0101 and 0134 have one line each that names 0159, and `type.md`, `space.md` and the doc of each path say what is there now.

**The page built is the page of the crit.** `page-fixed.html` with `claims.css`, and the page of `docs/web.md` with the new sheet, drawn at 1920, 1440, 1199, 1000, 896, 895, 390 and 320 px, light and dark: sixteen pairs of images, no pixel differs.

### What differs from the crit

1. **`align-self: start` is left out.** The crit asked for it beside `align-content: start`. Drawn by `source/around.mjs`, on the first claim at 1440 px, as the distance in px from the top of the claim to the top of its proof, which is right at 7.7:

   | Around the pair | none of the two | `align-self` alone | `align-content` alone | both |
   | --- | --- | --- | --- | --- |
   | nothing | 7.7 | 7.7 | 7.7 | 7.7 |
   | a grid that stretches | 69.7 | 7.7 | 7.7 | 7.7 |
   | a flex column that grows it | 231.5 | 231.5 | 7.7 | 7.7 |
   | a height of its own | 125.7 | 125.7 | 7.7 | 7.7 |

   The first moves nothing beside the second, so the words name `align-content` alone. It is also one rule less to copy.
2. **Finding 10** adds "each in one of its own". Two `<p>` inside the `<div>` take the margin that a reader sets, and the claim is then off its centre: 43.7 px under the top of its proof, for 7.7. Two `<div>` do not.
3. **Finding 5** said "write there the two rules of the narrow window". Drawn in a part of 40 rem, two rules leave the title, the table and the command on the seam, and the proof with no limit. The words now name them all: those of `.result` and of `.value`, and the one of what starts on the line.
4. The 28 rem of a proof stand in the block of 56 rem that the page already had, and not in one more.
5. **Finding 1** has two sentences more, from the mutation trial (B, C and D): what else a page adds to the rule, what never goes inside a proof, and where the context goes.
6. Before the table of values: "From 56 rem to 75 every context has the column of Product". Without it a reader who counts on the column of Evidence at 1000 px has a claim smaller than the table says.

## Mutation trial

**By a subagent with an empty context,** in its own copy: six faults, of which it saw four survive. Each was planted again here on the final code, by `source/trial.py`, but for M4, which the change does not touch.

| # | Fault | It saw | Verdict and proof |
| --- | --- | --- | --- |
| M1 | in every context the title, the table and the command start on the seam of Evidence: in Product 208 px off the proof | survived: the page was drawn in Evidence alone | accepted: it is drawn in Product and in Brand too. `TestThePageToCopyHoldsWithThePackageAlone`: "h1 starts at 598.0 px, want 390.0" |
| M2 | the margin of the page on paper too, so counted twice | survived | accepted: the start of each part is worked out from the tokens. The same test: "want 302.5" |
| M3 | a proof as wide as its longest word, which makes a phone scroll 161 px | survived | accepted: a long word stands in the proof too. The same test: "the proofs are [448 448 317] px wide" |
| M4 | with no `text-fit`, two of the three classes lose the limit of their column | caught in the browser, not in `internal/css` | rejected: a test sees it, and `styles.go` is not in this change |
| M5 | the second figure of the table with no class | survived: only the first row was read | accepted: `TestThePageToCopyGivesEachPartItsClass`, new |
| M6 | another space for the margin of the page, equal in a wide window only | caught by a side effect | accepted: the checks of M2, and of A, see it by name |

It also reported five things on the change itself:

| | What | Verdict |
| --- | --- | --- |
| A | the test of the width of a proof took the width from the page, so a squeezed page passed | accepted: it is worked out from the tokens. At 896 px, with a scroll bar of 15 px, a proof has 511 px of 512: ADR 0159 says so |
| B | the rule of finding 1 names `h1, table, pre`; an `<h2>` or a `<p>` added to the page starts 542 px before the proof | accepted, in the words: "add what else you write around the pairs". A rule for whatever stands beside a pair, `:has(> .result) > :not(.result)`, was weighed: a section beside a pair, with a pair of its own, would move twice |
| C | the same rule reaches a `<table>` or a `<pre>` inside a proof | accepted, in the words: "put none of them inside a proof" |
| D | a `data-context` on the results alone gives them another column than the title | accepted, in the words: "goes around them all" |
| E | `space.tokens.json` says that under 56 rem "a table folds", and the table of the page folds under 23 | not changed: the words are older, and ADR 0087, decided by the user, says it of a table of figures. In "Open points" |

**From the difference, by `source/mutants.py`:** each line taken away, each operator, number, name, declaration and class changed alone, near and far. 250 faults; the lines that the first round had caught were not planted again after the last tests, which only ask more.

| Where | Faults | Caught | Do not build | Survive |
| --- | --- | --- | --- | --- |
| `internal/css`, `cmd/generate` | 55 | 30 | 23 | 2: the room set aside for a list, which changes nothing |
| the page to copy | 142 | 125 | – | 17: 14 are the numbers of the example, which are those of `../monados/docs/benchmarks/boot.md`; 3 change nothing that a sheet of A4 or a window shows |
| the words of `docs/web.md` and `docs/program.md` | 53 | 38 | – | 15: a name of a rule or of an HTML element inside a sentence |

- `.ai-docs/code/tokens/unheld.md` names them, for `/revisiona` to read.
- The first round had let nine more pass, now caught: the margin of the page, the rule that takes the margins from the pair, `p`, `li` and `dd` in the rule of the last word, three cells with no class, and another class on the second claim.

**Each new or changed test, red with the file of before** (`source/trial.py`, and the first round for `internal/css` and `cmd/generate`):

| Put back | Red |
| --- | --- |
| `tokens/generated/armorer.css` | `TestSheetSetsNothingElse`, `TestAClaimIsWholeAndNeverTallerThanItsProof` ("Height:40.59", for 69.1), `TestBrowserGivesTheSignedColorsInEveryCombination`, `TestThePageToCopyHoldsWithThePackageAlone` |
| `docs/web.md` | `TestAClaimIsWholeAndNeverTallerThanItsProof`, `TestThePageToCopyHoldsWithThePackageAlone`, `TestThePageToCopyIsAsWideAsAPhone` ("482 px wide on a phone of 390"), `TestThePageToCopyKeepsANumberWithItsUnit`, `TestThePageToCopyGivesEachPartItsClass`, `TestTheWebPageNamesTheRulesOfThePageToCopy`, `TestTheWebPageSaysHowMuchRoomAPairWants` |
| `docs/program.md` | `TestAProgramIsToldWhichClaimStandsBesideItsProof` |
| a line of `internal/css` or of `cmd/generate` | `TestWriteGivesEachStyleAClass`, `TestWriteRefusesAWidthThatNoStyleCanStandBesideFrom`, `TestWriteAsksNoWidthToStandBesideWithNoFittedStyle`, `TestRunRefusesFaultsAndWritesNothing`, `TestRunLeavesOutTheLengthsThatAFileHasNoUseFor` |

From `armorer/`, with this commit checked out and `<scratch>` an empty folder outside the repo:

```sh
S=.ai-docs/reports/reviews/2026-12-30-implementation-look-of-a-claim/source
git diff -U0 --relative HEAD^ -- internal cmd docs/web.md docs/program.md ':!*_test.go' > <scratch>/work.patch
mise exec -- python3 $S/mutants.py . <scratch>/work.patch <scratch>/lanes 1/14
mise exec -- python3 $S/trial.py . HEAD^ <scratch> faults
mise exec -- python3 $S/trial.py . HEAD^ <scratch> before
```

## Surface

None: one static file, which a page links, and a page to copy.

## Rollout

- It reaches a page when the page takes the new `armorer.css`. Nothing is released, and no product reads it. A page copied before keeps its own rules: from 56 to 75 rem its proof stays at 28 rem, and its claim may be shorter than the lines.
- After it, from `armorer/`: `task generate:check` shows no difference, and `task test:unit` is green.
- The signal to go back: `main` red on a test of `tokens/`, or a claim that covers the text beside it.

## Checks

Of the files that the change touches, on this commit:

- Green: the Go linters (0 issues), the formats and lints of JavaScript and JSON, the licences, the generated files, the parity of `CLAUDE.md` and `AGENTS.md`, the whitespace, the messages of the whole history and the title. The scripts of this folder, read by Biome and Ruff before `.ai-docs/` was left out of them: green.
- Green: the tests of `tokens/`, `internal/css`, `cmd/generate`, `docs/` and `fonts/`.
- The number of ADR 0159 is unique over all the branches.
- **Not run here:** the check and the unit tests of the whole repository, and the other packages of Armorer, which the change does not touch. The session `manager-sessioni-claude` runs them on the commit that is pushed, and `main` after it.
- No long test waits for this change.

## Verified

- **What is seen, looked at one by one,** before and after, at 1920, 1440, 1000, 896, 390 and 320 px, in the dark, in forced colours, in Evidence, Product and Brand, and on paper. In the folder beside this report: `before-and-after-1000.png`, where the change is largest; `before-and-after-phones.png`; `after-product-and-brand.png`, Product and then Brand, each at 1440 and 1000 px; `after-1920-dark-896-forced.png`. The rest is in the folder of the crit, `page-1440.png` and `paper.png`, which show the same page.
- The part of 66, 60, 53, 52 and 40 rem: down to 53 the proof has its 32 rem; at 52 it is 498 px.
- The Figma file, read only: its pages, and Visual Alignment. As in the first run, nothing in it says how tall a claim is, or against it.
- ADRs 0032, 0094, 0096, 0101, 0133, 0134 and 0145, each in force; 0159 is on no other branch.

Not verified:

- Firefox and Safari: without `text-fit` it is the pinned browser with that feature off. A real phone, a printer, a screen reader.
- Two views of the 224 of the crit stay wider than their window, as the crit says: 320 px with the text at 200%, with the reader's spacing or a stretched grid on top.

## Open points

- A part of the page that has less than 53 rem asks its author to copy rules by hand. It goes with ADR 0145, a part that changes form by its own room.
- `space.tokens.json` says of `window.seam` that under it "a table folds" (ADR 0087, a table of figures), and the table of the page, of two columns, folds under `window.stack`, as finding 7 asks. Which tables fold where goes with ADR 0145, not built yet.
- Nobody refuses two claims compared with two classes, until the check of the pages is built: `type.md` lists it with the others.

## Way back

`git revert` of the commit, alone: no product reads the classes.

## Independent critique

- Level: full.
- No critic ran here: at this level `/revisiona` reads the change, once before 1.0.0, on all the names together (`type.md`). ADR 0159 says `PENDING`.
- Mutation trial, by a general-purpose subagent: M1 to M6 and A to E, above. Count M: 11 findings: 9 accepted, 1 rejected, 1 left open, on words older than the change. Cost: 189,852 tokens, 15.1 minutes.

**To decide, by the user.** The manager session brings it; the change does not wait for it.

- A line for the checklist of `/revisiona`, `.claude/skills/revisiona/checklist.md`, after "Text scales to the largest size the platform offers":

  > A part that takes its size from what is around it is drawn too in a parent that stretches it, in one narrower than it needs, and with a margin of the product on its elements.

- It would have caught findings 3, 4 and 5, which the implementation of the claims and its trial let pass. A case can be seeded: the page to copy without `align-content: start`.
- Answer: not given yet.

## Sources

Read or run on 2026-12-30:

- The crit, its page and its scripts; the report of the claims; the ADRs above; the principles and the checklist.
- CSS Containment 1, "Size Containment", and CSS Text 5, by the reading of the report of the claims at `58354dac99cc`: no new property is used.
- Tools, as pinned: Go 1.27.5, golangci-lint 2.16.0, Biome 2.6.12, Ruff, Chrome headless shell 159.0.8154.112. ImageMagick of the machine, to compare the images and to put them side by side.
