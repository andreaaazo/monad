<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the type claims, 2026-12-30

- Skill: `/implementa`
- Commit: over `050722fe`, in the worktree `claim-beside-its-proof`; the change is the one commit that brings this report.
- Answers: increment 3, "keep a claim whole beside its proof", of `.ai-docs/reports/designs/2026-12-25-type-styles.md`, with its review, `.ai-docs/reports/reviews/2026-12-25-design-type-styles.md`, "ready with fixes".

Words used here. *A claim*: a measured value in large type, as "7.34 s". *Its proof*: the lines of text beside it. *The page to copy*: the whole page that `README.md` gives. *The spacing of a reader*: more space between letters, words and lines, set by a reader who needs it (WCAG 2.2, 1.4.12). *A fault*: a small change made on purpose, to see whether a test fails; one that no test sees *survives*.

## Agreed

- Increment 3 of the design, by ADRs 0134 and 0101. Where the design and its draft say 5.38 or 7.1, the ADR says 7.4, and the sizes are 71, 43 and 38 px.
- Level: full, the level of the design. What a claim asks of the box around it is a one-way door from 1.0.0 (ADR 0133).
- Started by the session `manager-sessioni-claude`, on the user's delegation.

**What was there already,** from the fixes of the crit (`1843ca04`): the claim and its proof side by side, `space.within` apart and centred; one over the other in a small window; the page to copy, tried with the files of the package alone; the words on the browsers with no `text-box`. This run did what was missing.

| Asked of the manager session on 2026-12-30 | Recommended | Answer |
| --- | --- | --- |
| The page to copy has no `viewport` line, a fault that was there before: mend it in this commit, or leave it to the crit? | mend it | **Mend it,** with a test that asks at which width an emulated phone lays the page out |

## Points

| # | Point | Files | Door | Proof |
| --- | --- | --- | --- | --- |
| 1 | Done. A claim is never taller than its proof, nor wider than its column: it shrinks before it is cut | `internal/css/styles.go`, `values.go`, `css.go`, `sheet.css.tmpl`; `cmd/generate/main.go`; `tokens/generated/armorer.css` | one-way from 1.0.0: `container-type` and `.type-proof` around a claim | `TestWriteGivesEachStyleAClass`, `TestAClaimIsWholeAndNeverTallerThanItsProof` |
| 2 | Done. A browser with no `text-fit` draws it at most as large as its column over 7.4 | the same | two-way | the 6 runs without `text-fit` of the same test |
| 3 | Done. The box around a claim, and what each column holds | `README.md`, `CHANGELOG.md` | with point 1 | `TestThePageOfTheReadmeHoldsWithThePackageAlone`, `TestReadmeNamesTheRulesOfItsPage`, `TestReadmeSaysHowWideAValueMayBe`, `TestAClaimWithNoBoxHasTheSizeThatReadmeSays` |
| 4 | Done. A sheet that could not measure a claim is refused | `internal/css/styles.go` | two-way | `TestWriteRefusesAStyleThatFitsNoBox` |
| 5 | Done, asked above. On a phone the page is as wide as the screen | `README.md`, `internal/browser/browser.go` | two-way | `TestThePageOfTheReadmeIsAsWideAsAPhone`, `TestBrowserOpensAPageAsAPhoneDoes` |
| 6 | Done. A test gives the browser the switches it needs | `internal/browser/browser.go` | two-way | `TestBrowserKeepsItsFilesInItsFolderAndSaysWhyItStops` |
| 7 | Done. The docs of each path | `.ai-docs/code/`, `.ai-docs/topics/design/type.md` | none | read against the code |

The door of point 1: nothing is released and no page links the sheet, so there is nothing to migrate or to back up. The user confirms it before 1.0.0, with the names of the classes. No new ADR: ADR 0134 holds the decision.

**Found on the way:**

- **The rule of the page itself broke a claim in two.** `p { text-wrap: pretty }` also says that a text wraps, and it wins over the class. The page now says `text-wrap-style`.
- **On paper 5 pairs of 108 were cut between two sheets.** With `container-type: size` on the box they no longer are: such a box does not break.
- **`1843ca04` passed with the page that a phone draws at 40%.** Its test opened the page at six widths of a desktop window and on paper, and none of them was a phone: only there does the `viewport` line count. The first report of the classes listed "a phone" among what was not verified; that of the fixes did not. `before-phone.png` and `after-phone.png` show it.
- **Accepted, and written in `.ai-docs/code/internal/css.md`:** on paper, in a browser with no `text-fit` and with the spacing of a reader, "+1,234 MiB/s" breaks on two lines. A limit there would draw every claim on paper at 39 px in that browser, for 52.

**Each new test was seen to fail,** with one part at a time put back as it was: `source/reverts.txt`. The two of the phone: 980 px for 390 without the line, and 390 for 980 when the phone is a plain window.

## Mutation trial

A subagent with an empty context, in its own copy, with the faults of the author unread. **Six faults: two survived, two were seen by a literal alone. All are closed here.** The brief and the reply, word for word: `trial.md`, in the folder beside this report. The files moved while it worked, as it says.

| # | Fault | Now |
| --- | --- | --- |
| M1 | the least size of a claim left out: in a box with no height it vanishes | caught in the browser by `TestAClaimWithNoBoxHasTheSizeThatReadmeSays`, which is new |
| M2 | with no `text-fit`, the line may no longer break: on paper a claim runs over its proof | caught in the browser: the check of the column on paper holds with the spacing of a reader too |
| M3 | no limit in a narrow window with no `text-fit` | seen from the start |
| M4 | `break-inside: avoid` moved to another element | the rule is gone: the box already does its work. A pair that may be cut is caught on paper |
| M5 | `.type-proof` moved from the pair to the proof | caught in the browser: the pairs stand in a text of another size |
| M6 | `README.md` says that with no box a claim still shrinks | caught by the test of M1, which holds the sentence and draws it |

All six were seeded again here, on the final code, but for M4, whose rule is gone: there the box of paper was changed.

Faults seeded here, each alone in a copy, from the difference:

| Where | Faults | Caught | Do not build | Survive |
| --- | --- | --- | --- | --- |
| the writer of the sheet and `internal/browser` | 158 | 84 | 73 | 1: an empty `default:`, which the lint asks for |
| the names and numbers of `cmd/generate` | 14 | 9 | 5 | 0 |
| the page to copy | 32 | 27 | 1 | 4: "7.34" and "3 boots", twice each |
| the names and numbers of "A claim beside its proof" and of `CHANGELOG.md` | 44 | 30 | – | 14: a name of CSS or of an HTML element left out, the versions of the browsers, a link, and a number that then left `CHANGELOG.md` |

- Each fault: `source/faults.txt`. Four of the last row, the names of classes in `CHANGELOG.md`, survive there and are caught by `TestEachStyleOfAPageHasAClass`, which that round did not run.
- The first row was made again on all of that code after its functions were split, as "Checks" says. It found the height of the window written twice, once with no test: it now stands in one place.
- The survivors are in `.ai-docs/code/tokens/unheld.md`, and `/revisiona` reads them.
- The first round found a limit in the page that did nothing, the 75 rem of the box, now gone, and one that nothing held, the 28 rem of a proof, which is now asked on both sides of 75 rem.
- **One round was wrong and was made again:** the copy lacked a file that `README.md` links to, so every fault of `cmd/generate` looked caught.

**The old check and the new one:** the test of the page asked for `justify-self` on the claim; it now asks for `text-align` on its box, which places it. The test of the closed list of the sheet has two properties more and the list of its `@supports`.

## Surface

None: one static file, which a page links, and a page to copy.

## Rollout

- It reaches a page with the merge, when the page takes the new `armorer.css`. Nothing is released and no product reads it. A page copied from the `README.md` of before is drawn as it was, with the new sheet too (seen, in Product at 1200 px): it gains this once it copies the new rules.
- After it, from `armorer/`: `task generate:check` shows no difference, and `task test:unit` is green.
- The signal to go back: CI red on the default branch, or a claim that covers the text beside it.

## Checks

- **All the tests of Armorer,** 15 packages: green, on that commit. The new test of the claims takes 2 to 3 s; it took 80 s of processor until the signed sizes were read once.
- **The lint of Go was wrong here at first.** This run started golangci-lint with no configuration, so with its base rules, and reported it green. The check of the module, run by the manager session on the first commit, found 39 faults, none of behaviour: long functions and lines, the order of methods, names. All are closed: the functions are split, and the one new directive is the `goconst` that the tests beside it have, with its reason. `../tools/checks/scripts/go/check .` now says 0. On the code after the split, all the tests, the first row of the faults, M1 to M6 and `source/reverts.txt` were run again.
- The linter of JavaScript, the formats of Armorer, the licences of the whole repository, the generated files, `lint:commits` on the whole history, and the numbers of the ADRs, each one alone: green.
- **Left to `manager-sessioni-claude` and to CI:** the check of the whole repository, and the unit tests of the other modules. No long test waits for this change.

## Verified

- **What is seen, looked at one by one,** in the folder beside this report, on five pairs, one of them wider than `README.md` allows: `before-1200.png` and `before-product-1200.png` with the files of before; after it `after-1200.png`, `after-product-1200.png`, `after-900.png`, `after-320.png`, `after-paper.png`, and `without-text-fit-1200.png`. The page to copy is `copied-1200.png` and, on a phone, `after-phone.png`. `source/cases.html` is the page of the pairs, to put beside `fonts/` and `tokens/`.
- Before, five values of ten broke on two lines, and one of them left its column too. After, each stands on one line beside its proof.
- 45 pairs printed on six sheets: none is cut.
- The sources of `text-fit`, `text-wrap-mode`, `container-type`, and of the two switches of the browser.
- The Figma file, read only: Brand Foundations and Color Specification. Nothing there says how a style reaches a page.

Not verified:

- Firefox and Safari: without `text-fit` it is the pinned browser with that feature off, which still has `text-box`. A real phone; a sheet from a printer; a screen reader.
- The widest value in the substitute of Barlow, 7.29 em with the spacing of a reader: the number is that of ADR 0134.

## Way back

`git revert` of the commit, alone: no product reads the classes.

## Independent critique

- Level: full.
- No critic ran here: at this level `/revisiona` reads the change. By `.ai-docs/topics/design/type.md` that review is one, before 1.0.0, on all the names together. What is seen goes to `/direzione-critica` first.
- Trials: M1 to M6, above. Count M: 6 faults, 2 survived, 2 accepted, all now caught. Cost: 153,359 tokens, 12.1 minutes.

**To decide, by the user.** The manager session asked for this line and brings it to the user; the change does not wait for it.

- A line for the checklist of `/revisiona`, `.claude/skills/revisiona/checklist.md`, after "Text scales to the largest size the platform offers":

  > A web page is opened on an emulated phone too, not only in a narrow window: its `viewport` line counts only there.

- It would have caught point 5, which `1843ca04` let pass, with its crit. A case can be seeded: the page to copy without that line.
- Answer: not given yet.

## Sources

- The design with its review and its draft `3-claims.diff`; the crit of the classes and the report of its fixes; ADRs 0083, 0090, 0101, 0133, 0134 and 0155; the principles and the checklist.
- MDN browser-compat-data, `main` at `ce49519efbe8`, on 2026-12-30: `text-fit` in Chrome from 150, in no Firefox and no Safari; `text-wrap-mode` from 130, 124, 17.4; `align-content` on a block from 123, 125, 17.4; `container-type` from 105, 110, 16; `cap` from 118, 97, 17.2; `text-box` from 133, 154, 18.2.
- CSS Text 5 and CSS Containment 1, "Size Containment", `main` of `w3c/csswg-drafts`, the second at `58354dac99cc`, on 2026-12-30.
- Chromium 159.0.8154.112: `css_properties.json5` and `runtime_enabled_features.json5` for `text-fit`; `command_line_handler.cc` and `headless_browser.h` for `font-render-hinting`; `content_switches.cc` for `disable-blink-features`.
- chromedp 0.24.8: `allocate.go` for the order of the switches, `emulate.go` for the phone.
- Tools, as pinned: Go 1.27.5, golangci-lint 2.16.0, Biome 2.6.12, Chrome headless shell 159.0.8154.112. `pdftoppm` of the machine, for the drawing of the sheets.
