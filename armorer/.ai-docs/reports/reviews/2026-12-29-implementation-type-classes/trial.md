<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The mutation trial of the type classes, word for word

The brief and the reply. The verdicts are in the report beside this folder.

The paths of the computer are written `<repo>` and `<scratch>`, a folder that is not kept.

## Brief

> You are a mutation tester with no other context. You change nothing in the working tree: you work only in a scratch copy of your own.
>
> The work: in the folder `<repo>/.claude/worktrees/type-classes/armorer` (a Go module, a design system), a change gives each style of the text a class (`.type-body`, `.type-title`...) in a generated style sheet, `tokens/generated/armorer.css`. It is partly not committed: read the files as they are on disk, and see the change with `git diff origin/main -- . ':!.ai-docs'` run from that folder.
>
> Read first, in this order: `CLAUDE.md`, the rows of `.ai-docs/critique.md` that speak of a mutation trial (section "Subagents"), `.ai-docs/code/internal/css.md` (above all "A style of the text"), `.ai-docs/code/tokens/tests.md` (the parts on the styles, the sheet and the browser), `.ai-docs/code/tokens/unheld.md`. Then the code: `internal/css/styles.go`, `values.go`, `css.go`, `sheet.css.tmpl`, `cmd/generate/main.go`, the section "Text in a web page" of `README.md`, and their tests (`internal/css/styles_test.go`, `tokens/browser_test.go`, `tokens/sheet_test.go`, `tokens/testdata/browser/`).
>
> The task: make SIX small faults, one at a time, each the kind a careful engineer could make and a reviewer could miss: a value changed, a condition inverted or widened, an element left out, two things swapped, an order changed. Spread them: at least three in the Go code or the template of `internal/css` or `cmd/generate`, where you then regenerate the sheet AND, if the literal of `internal/css/styles_test.go` goes red, judge also whether a test of `tokens/` would see it if the author had updated that literal along with the code; one in the tokens (`tokens/type.tokens.json` or a file of `tokens/medium/` or `tokens/context/`), regenerated; one in the tests themselves (a test made weaker in a way that a later fault would pass, and show that fault); one in `README.md`. Do not pick a fault that changes words alone and that `.ai-docs/code/tokens/unheld.md` already names. Prefer faults that a script working line by line would not think of: the interplay of a context inside another, a narrow window, paper, a class inside a class, the layers.
>
> For each: apply it in your copy, run the unit tests, note the first test that fails and its message, or "survived"; then undo it and go to the next. First run the tests with no fault, to see them green.
>
> How to set up and run, exactly (these limits are not optional: a trial with no limit has crashed this machine twice):
> - Your folder: `<scratch>/mutation` (create it; do not delete anything outside it). Copy the `armorer` folder there as `mutation/repo/armorer`, without `.ai-docs`, `.claude`, `.git`; copy `monados/docs` of the same worktree (`<repo>/.claude/worktrees/type-classes/monados/docs`) beside it, as `mutation/repo/monados/docs` (a test follows a link there).
> - `export MISE_TRUSTED_CONFIG_PATHS=<scratch>/mutation:<repo>/.claude/worktrees/type-classes`
> - Every run of the tests, from `mutation/repo/armorer`: `systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 timeout 120 nice mise exec -- go test -count=1 -timeout 100s ./internal/css ./cmd/generate ./tokens`. The browser tests of `tokens/` are part of it and take a few seconds. One at a time, never two together. When you only need to know about one test, narrow it with `-run`.
> - To regenerate the sheet in your copy: `mise exec -- go run ./cmd/generate tokens generated/armorer.css > <your folder>/new.css` and then `cp` it over `tokens/generated/armorer.css`, never redirect straight onto the file.
> - Never run `task check`, `task verify` or `task test:unit`. No WebFetch. Do not write, commit or stash anything in the worktree, and never read or write the folder `<repo>` itself outside that worktree.
> - Keep it within about fifteen minutes.
>
> Return, as your whole reply: a table with, for each fault M1 to M6, the file and the exact change (old text -> new text), and the test that failed with its message cut to one line, or "survived"; for each one that survived, which test should have seen it and one line on how. Then how long the runs took. Nothing else: no praise, no summary of the code.

## Reply

> With no fault, all three packages pass, and the regenerated sheet is byte for byte the one on disk.
>
> | | File | Exact change | Result |
> | --- | --- | --- | --- |
> | M1 | `internal/css/styles.go`, `innerRules`, sheet regenerated | `return selector == class(path)` -> `return slices.ContainsFunc(slices.Collect(maps.Keys(sheet.Inner)), func(inner string) bool { return selector == class(inner) })`. Each inner style leaves out both inner styles, not only itself, so `.type-strong` goes from the `:is()` of `.type-code`, and `.type-code` from that of `.type-strong`. | Red in `internal/css` alone: `TestWriteGivesEachStyleAClass`, `styles_test.go:128: got /* ...` (the whole sheet). `cmd/generate` and `tokens` pass. **With the literal updated: survived.** |
> | M2 | `cmd/generate/main.go`, `deriveSheet`, sheet regenerated | `"type.strong": append([]string{"font-variant-numeric"}, inner...),` -> `"type.strong": {"font-size", "font-variant-numeric", "line-height"},`. `letter-spacing: inherit` is lost for `.type-strong`. | **survived**: all three packages pass, the literal too |
> | M3 | `internal/css/css.go`, `Write`, sheet regenerated | the line `styles.leaveTheInkAround()` -> removed. Eight classes gain `color: inherit`: body, code, data, heading, label, proof, strong, voice. | Red in `internal/css` alone: `TestWriteRefusesAStyleThatAViewLacksOrThatFollowsTheTheme`, `styles_test.go:207: got and on glass: same: .t-key color, not in both this view and home on glass ... want ... .t-key font-family`; then `TestWriteGivesEachStyleAClass`. `cmd/generate` and `tokens` pass. **With `styles_test.go` updated: survived.** |
> | M4 | `tokens/medium/narrow.tokens.json`, sheet regenerated | the whole `"title": {...}` of `type` -> removed. It repeats the title of `type.tokens.json`, so it looks redundant, but without it Product and Brand keep 58 px in a narrow window. | Killed. First red: `TestGeneratedFilesAreInLine`, `main_test.go:759: generated/armorer.views.json is not what its sources give` (I regenerated the sheet alone). Red on the value itself: `TestTokensAreTheSignedOnes/*_product_narrow_*` and `*_brand_narrow_*`, `tokens_test.go:54: type.title: got ... FontSize:{Unit:rem Value:3.625} ... want ... 1.8[75]`. Also `TestBrowserGivesTheSignedColorsInEveryCombination` (the two narrow systems) and `TestReadersAreToldWhereATitleIsLarger`. |
> | M5 | `tokens/browser_test.go`, `styleParts` | the row `{".counted ", ".type-strong ", ".type-data ", "font-variant-numeric"},` -> removed, as if the row `.stressed` already covered `.type-strong`. Later fault, in `cmd/generate/main.go`: `"type.strong": append([]string{"font-variant-numeric"}, inner...),` -> `"type.strong": inner,`, sheet regenerated. | **survived**: the weaker test alone passes, and with the later fault all three packages still pass. With the test as it is on disk, the same fault is red: `browser_test.go:137: ... .counted font-variant-numeric is "normal", want "tabular-nums"`. |
> | M6 | `README.md`, "Text in a web page" | `A title is larger in Product and in Brand, in a wide window.` -> `A title is larger in Product and in Brand, in every window.` | **survived** |
>
> I did not rewrite the literal for M1 and M3. "With the literal updated" is read from the `tokens` package, which ran on the faulty sheet and passed.
>
> **The survivors: which test should have seen each, and how**
>
> For M1 to M3 I drew the proposed element in the pinned browser, on the clean sheet and on one with the same fault written into it by hand. Each fault changed the value given here.
>
> - **M1:** `TestBrowserGivesTheSignedColorsInEveryCombination`.
>   - Add a `.type-code` inside a `.type-strong` to `page.html`, and its row to `styleParts`. It is the case that `README.md` advises ("a `.type-code` inside a `.type-strong`").
>   - Its weight is 600 on the clean sheet and 400 with the fault.
> - **M2:** the same test.
>   - Add a `.type-strong` inside the `.type-title`, with its row. Today a strong word is tried only in a voice and in a data, whose spacing is 0, so its spacing is never told apart.
>   - In a wide Product section it is -0.58px on the clean sheet and `normal` with the fault.
> - **M3:** the same test.
>   - Add an element that has both a class of the running text and a `data-theme` of its own, as `<div class="type-body" data-theme="dark">` on a light page, and read its colour against its ground. No element of `page.html` has both today.
>   - On the clean sheet it is light ink, `oklch(0.95 ...)`, on the dark ground `oklch(0.19 ...)`. With the fault it is dark ink, `oklch(0.2 ...)`, on that same ground.
> - **M5:** nothing notices when a row of `styleParts` goes.
>   - A literal of the `Inner` lists of `deriveSheet`, or of the declarations of the two `:is(...)` rules in the real sheet, in `cmd/generate/main_test.go` or `tokens/sheet_test.go`, would see the later fault without the browser. It would see M2 too. I did not try it.
> - **M6:** `TestReadersAreToldWhereATitleIsLarger`.
>   - It reads the resolver document and `CHANGELOG.md`, not `README.md`. Give it `itemOf(t, readReadme(t), "A title is larger")`, and let its pattern take "is larger" beside "have a larger title". I did not try it.
>   - `unheld.md` does not name this sentence as unheld.
>   - One more trial in the same section also survived: `.type-code` takes "its weight" and `.type-strong` "its figures", swapped. `unheld.md` says that the browser test holds what the two take, but that test holds the sheet, not the sentence.
>
> **How long the runs took**
>
> | Run | Seconds |
> | --- | --- |
> | No fault | 33 |
> | M1 | 22 |
> | M2 | 17 |
> | M3 | 53 |
> | M4 | 30 |
> | M5, the later fault with the test as it is | 25 |
> | M5, the later fault with the weaker test | 38 |
> | M5, the weaker test alone | 25 |
> | M6 | 23 |
> | The swap in `README.md` | 25 |
> | All ten | 291, a little under 5 minutes |
>
> The browser check of M1 to M3 took 1.4 s more.
