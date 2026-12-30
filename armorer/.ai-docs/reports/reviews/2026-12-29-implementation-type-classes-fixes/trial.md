<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Mutation trial of the page to copy, 2026-12-29

Word for word, but for two paths: `<repo>` is the worktree of the work, `<scratch>` the folder of the trials.

## Brief

You are a mutation tester with no other context. You change nothing in the working tree: you work only in a scratch copy of your own.

The work: in the folder `<repo>/armorer` (a Go module, a design system), a change corrects how a web page is told to use the classes of the text (`.type-body`, `.type-claim-3`...). It is staged and not committed: see it with `git diff --cached -- . ':!.ai-docs'` run from that folder. Its core: `README.md`, section "Text in a web page", gains a whole page to copy, which a new test draws in a browser with the files of the package alone; and in the generated style sheet each class is upright, and `.type-code` breaks at any letter.

Read first, in this order: `CLAUDE.md`, the rows of `.ai-docs/critique.md` that speak of a mutation trial (section "Subagents"), `.ai-docs/code/internal/css.md` ("A style of the text", "The tests"), `.ai-docs/code/tokens/unheld.md`. Then `internal/css/styles.go`, `cmd/generate/main.go`, `README.md` ("Colours in a web page", "Text in a web page"), and the tests `tokens/example_test.go`, `tokens/testdata/browser/example.js`, `tokens/browser_test.go`, `tokens/sheet_test.go`, `fonts/faces_test.go`, `internal/css/styles_test.go`.

The task: make SIX small faults, one at a time, each the kind a careful engineer could make and a reviewer could miss: a value changed, a condition inverted or widened, an element left out, two things swapped, an order changed. Spread them: two in the page of `README.md` or in the sentences around it; two in the Go code, with the sheet regenerated, and there judge also whether a test of `tokens/` would see it if the author had updated the literal of `internal/css/styles_test.go` along with the code; one in the test itself or in `example.js` (made weaker in a way that a later fault passes, and show that fault); one in a token that the page relies on (`tokens/space.tokens.json`, `tokens/type.tokens.json`), regenerated. Do not pick a fault that changes words alone and that `.ai-docs/code/tokens/unheld.md` already names. Prefer faults that a script working line by line would not think of: the interplay of the reset, the layers, the window that folds, paper, a longer proof, a face that does not arrive.

For each: apply it in your copy, run the tests, note the first test that fails and its message, or "survived"; then undo it and go to the next. First run the tests with no fault, to see them green.

How to set up and run, exactly:
- Your folder: `<scratch>/mutation` (create it; delete nothing, anywhere). Copy the `armorer` folder there as `mutation/repo/armorer`, without `.ai-docs`, `.claude`, `.git`; copy `<repo>/monados/docs` beside it, as `mutation/repo/monados/docs` (a test follows a link there).
- Write each file of yours with the Write tool. Each command you run does one short thing. If a permission is asked and not given, leave that step and say so.
- `MISE_TRUSTED_CONFIG_PATHS=<scratch>/mutation` in front of each command that uses `mise`.
- Every run of the tests, from `mutation/repo/armorer`: `systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 timeout 120 nice mise exec -- go test -count=1 -timeout 100s ./internal/css ./cmd/generate ./fonts ./tokens`. One at a time. When you only need one test, narrow it with `-run`.
- To regenerate the sheet in your copy: `mise exec -- go run ./cmd/generate tokens generated/armorer.css > <your folder>/new.css`, then `cp` it over `tokens/generated/armorer.css`.
- Never run `task check`, `task verify` or `task test:unit`. No WebFetch. Do not write, commit or stash anything in the worktree.
- Keep it within about twelve minutes.

Return, as your whole reply: a table with, for each fault M1 to M6, the file and the exact change (old text -> new text), and the test that failed with its message cut to one line, or "survived"; for each one that survived, which test should have seen it and one line on how. Then how long the runs took. Nothing else: no praise, no summary of the code. Keep the reply under 60 lines.

## Reply

**With no fault:** `internal/css`, `cmd/generate` and `tokens` are green. `fonts` has two failures that come from my copy, the same in every run below: `TestEachFamilyHasItsLicense` (no `../../REUSE.toml`) and `TestTheRepositoryHoldsNoOtherFont` (no git). I do not count them, so a fault that only those two would see is not judged here.

| | File and change (old -> new) | First test that failed |
| --- | --- | --- |
| M1 | `README.md`, the page: `@media screen and (width < 56rem) {` -> `@media (width < 56rem) {` | **survived** |
| M2 | `README.md`, the page: `href="fonts/fonts.css"` -> `href="fonts/faces.css"` | `TestThePageOfTheReadmeHoldsWithThePackageAlone`: `example_test.go:35: the page fails: Failed to load resource: net::ERR_FILE_NOT_FOUND: …/fonts/faces.css` |
| M3 | `internal/css/styles.go`, `innerRules`: `for name := range styles { … classes = append(classes, selector) }` -> append only when `part == "text-box" && value == usual` ("a claim is a number, nothing goes inside it"). Sheet regenerated: the three `.type-claim-*` leave both `:is(…)` lists | `TestWriteGivesEachStyleAClass`: `styles_test.go:131: got /* …` (the whole literal). **With the literal updated: survived**, `tokens/` green |
| M4 | `internal/css/styles.go`, `innerRules`: `Selector: ":is("` -> `":where("`, sheet regenerated. The class rewritten in `@media print` then wins over the inner rule | `TestWriteGivesEachStyleAClass`, as M3. With the literal updated `tokens/` sees it: `TestBrowserKeepsTheRulesOfTheReadmeInForcedColors`: `on paper … .named font-size is "16px", want "27px"` |
| M5 | `tokens/testdata/browser/example.js`, `measure`: the `Range` over the claim and `= letters.getBoundingClientRect()` -> `const { left, right } = value;` (the box of the claim, one rect less) | **survived**, and so does the later fault below |
| M5, later fault | `README.md`, the page: `.result > :first-child { justify-self: end; }` -> removed | With M5 in place: **survived**. With the true `example.js`: `example_test.go:57: at 1200 px a claim is over its proof: false, and 309.8 px from it, want 14` |
| M6 | `tokens/space.tokens.json`, `window.seam`: `56` -> `60`, regenerated | `TestTokensAreTheSignedOnes`: `tokens_test.go:54: window.seam: got … 60, want … 56`. **With its row in `space_test.go:371` and "56 rem, `window.seam`" of `README.md` updated: survived** |

**The ones that survived**

- **M1.** `TestThePageOfTheReadmeHoldsWithThePackageAlone` should have seen it: it opens the page at six widths and never prints it.
  - The harm is real. I printed both pages in my copy: `.result` has the columns `290px 395px` as it is, and `395px` with the fault, so on A4 the claim stands over its proof.
  - How: listen to `matchMedia("print")`, as `page.js` does, call `opened.Print()`, and want two columns there. `TestReadmeRulesHoldUnderTheseConditionsAlone` does not help, since it reads only the `css` blocks and not the `html` one.
- **M3, literal updated.** `TestBrowserGivesTheSignedColorsInEveryCombination`, by `styleParts` and `page.html`, should have seen it.
  - Its pairs have as outer class only data, title, voice and strong. By the regenerated sheet, a `.type-code` or `.type-strong` in a claim goes back to 18 px beside 58, 98 or 138 px.
  - So body, heading, label, name, proof and the three claims are held as outer classes by no test of `tokens/`.
  - How: in `sheet_test.go`, read each `:is(…)` list of the sheet and want every signed class but its own. One check then covers every pair.
- **M5.** No test holds `example.js` itself.
  - How: do not rely on one measure alone. Add the computed `justify-self` of `.result>:first-child` to `exampleParts`: `end` from 896 px, `start` under it. The later fault then fails even with the weaker script.
- **M6, row and sentence updated.** `TestThePageOfTheReadmeHoldsWithThePackageAlone` should have seen it.
  - The page has `56rem` and the test has `895`, `896` and `width < 896` as literals. None is read from the token, so the page folds at the old width with everything green.
  - How: take the width from `view{medium: "wide"}.lengths()["window.seam"]`, times 16, for the two widths and for `check`. The same goes for `1200` and `window.wide`, and for the `14` and `space.within`; I did not try those two.

**Time.** 13 full runs, 8 to 39 s each (32.6 s the first, about 10 s the last ones), about 3.6 minutes of tests; 6.5 minutes in all. Every fault is undone and the last run is as the first. The copy keeps one extra file of mine, `tokens/probe_test.go`, which prints the columns of M1. I wrote nothing in the worktree.
