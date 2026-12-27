<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The mutation trial of the type in the resolved views, word for word

The brief and the reply. The verdicts are in the report beside this folder.

The paths of the computer are written `<repo>`, `<scratch>`, a folder that is not kept, and `<tools>`.

## Brief

> You are a mutation tester with no other context. You change nothing in the working tree: you work only in a scratch copy of your own.
>
> The work: in the folder `<repo>/.claude/worktrees/type-resolved-views/armorer` (a Go module, a design system), a change gives a program the styles of the text in a generated JSON file, `tokens/generated/armorer.views.json`. It is partly not committed: read the files as they are on disk, and see the change with `git diff debb0a9b -- . ':!.ai-docs'` run from that folder.
>
> Read first, in this order: `CLAUDE.md`, the rows of `.ai-docs/critique.md` that speak of a mutation trial (section "Subagents"), `.ai-docs/code/internal/views.md`, `.ai-docs/code/cmd.md`, `.ai-docs/code/tokens/tests.md` (the parts on the views and on the styles), `.ai-docs/code/tokens/unheld.md`. Then the code: `internal/views/views.go`, `cmd/generate/main.go`, `tokens/armorer.views.schema.json`, the section "Text outside a web page" of `README.md`, and their tests.
> Do not open `.ai-docs/reports/reviews/2026-12-25-implementation-type-in-the-resolved-views/`: the faults of the author are there, and yours must be your own.
>
> The task: make SIX small faults, one at a time, each the kind a careful engineer could make and a reviewer could miss: a value changed, a condition inverted or widened, an element left out, two things swapped, an order changed. Spread them: at least two in the Go code, one in the schema, one in the generated data as if the generator were wrong in the same way (change the source or the code AND regenerate, so that the check of the generated files cannot see it), one in the README. Do not pick a fault that changes words alone and that `.ai-docs/code/tokens/unheld.md` already names. Prefer faults that a script working line by line would not think of.
>
> For each: apply it in your copy, run the unit tests, note the first test that fails and its message, or "survived"; then undo it and go to the next. First run the tests with no fault, to see them green.
>
> How to set up and run, exactly (these limits are not optional: a trial with no limit has crashed this machine twice):
> - Your folder: `<scratch>/mutation` (create it). Copy the `armorer` folder there as `mutation/repo/armorer`, without `.ai-docs`, `.claude`, `.git`; copy `monados/docs` of the same repository beside it, as `mutation/repo/monados/docs` (a test follows a link there).
> - `export MISE_TRUSTED_CONFIG_PATHS=<scratch>/mutation:<repo>/.claude/worktrees/type-resolved-views`
> - Every run of the tests, from `mutation/repo/armorer`: `systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 timeout 120 nice mise exec -- go test -count=1 -timeout 60s -skip Browser ./internal/views ./cmd/generate ./tokens`. One at a time, never two together.
> - To regenerate the views in your copy: `mise exec -- go run ./cmd/generate tokens generated/armorer.views.json > <scratch>/mutation/new.json && cp` it over `tokens/generated/armorer.views.json`, never redirect straight onto the file.
> - Never run `task check`, `task verify` or `task test:unit`, and nothing in the browser. No WebFetch. Do not write, commit or stash anything in the worktree, and never read or write the folder `<repo>` itself outside that worktree.
>
> Return, as your whole reply: a table with, for each fault M1 to M6, the file and the exact change (old text -> new text), and the test that failed with its message cut to one line, or "survived"; for each one that survived, which test should have seen it and one line on how. Then how long the runs took. Nothing else: no praise, no summary of the code.

## Reply

> With no fault: green. Five of the six faults survived; M4 was caught.
>
> | Fault | File and exact change | Result |
> | --- | --- | --- |
> | M1 | `internal/views/views.go`, `style`: `FontWeight    dtcg.FontWeight` -> `FontWeight    int`; `styled`: `FontWeight:    text.FontWeight,` -> `FontWeight:    int(text.FontWeight),` | **survived** |
> | M2 | `cmd/generate/main.go`, `leaveOutChoice`: `reflect.DeepEqual(other.Tokens, permutation.Tokens)` -> `slices.EqualFunc(other.Tokens, permutation.Tokens, func(one, two dtcg.Token) bool { return one.Path == two.Path && one.Alias == two.Alias && one.Description == two.Description && reflect.DeepEqual(one.Value, two.Value) })`, so `Extensions` is left out of the comparison | **survived** |
> | M3 | `internal/views/views.go`: the ink is looked up among the colours of all the views written so far, not of its own. `Write` makes `inks := make(map[string]bool)` and passes it to `resolved`, which sets `inks[name] = true` for each colour; `if _, isColor := tokens[text.Ink].(color); isStyle && !isColor` -> `if text, isStyle := tokens[name].(style); isStyle && !inks[text.Ink]` | **survived** |
> | M4 | `tokens/medium/slide.tokens.json`, `type.body`: `fontSize` `px` 36 -> `rem` 2.25, `letterSpacing` `px` 0 -> `rem` 0 (same size at a scale of 1). Views regenerated; the other three generated files do not change | **failed**: `TestViewsHoldTheSignedColorsAndStylesAlone`, `views_test.go:82: type.body: got map[… fontSize:map[unit:rem value:2.25] …], want map[… fontSize:map[unit:px value:36] …]`. `TestTokensAreTheSignedOnes` fails too (the two run in parallel, either may print first). No other test sees it |
> | M5 | `tokens/armorer.views.schema.json`, `style.letterSpacing.allOf`: `[{"$ref": "#/definitions/length"}]` -> `[{"$ref": "#/definitions/length"}, {"properties": {"value": {"maximum": 0}}}]` | **survived** |
> | M6 | `README.md`, row `ligatures`: ``the features `liga` and `calt`: JetBrains Mono joins its signs with the second`` -> ``the features `calt` and `liga`: JetBrains Mono joins its signs with the second`` | **survived** |
>
> **The survivors: which test should have seen each, and how**
> - **M1:** `TestWriteGivesTheWholeFile`. Give one of the two styles of `choices()` a weight that is not whole, such as 450.5. The schema takes that value ("a weight between two"). Tried: with `primitive.weight.medium` at 450.5, the code writes 450.5 and the fault writes 450, with no error.
> - **M2:** `TestRunRefusesLessMotionThatChangesMore`. Add a case where `reduced` changes only the `ink` in the `$extensions` of a style; every case today changes a colour, an alias or a description. Tried: with a style that only `still.tokens.json` gives another ink, the code refuses ("no view that is kept holds the same"). The fault writes the file, and in Brand and Product the ink of less motion vanishes.
> - **M3:** `TestWriteRefusesAStyleThatItCannotSay`. Put a style with the ink `a.ink` in the second view, which has only `a.ground`; every case today changes `permutations[0]`. Tried: the code says `a.line in map[mode:day place:home]: "a.ink" is no ink`, the fault writes the file.
> - **M5:** `TestViewsSchemaTakesTheEdgesOfAStyle`. Add an edge with a `letterSpacing` above 0. The only edge there is -9, and no signed value is above 0. `lineHeight` and `fontSize` have no edge for their most either; I did not try a limit there.
> - **M6:** `TestReadmeGivesAProgramTheValuesOfEachMember`. It sorts the names of the row, so their order is free, while "the second" depends on it. Hold the order of this row, or write the name in place of "the second". The fault makes the sentence false: `JetBrainsMono[wght].ttf` has `calt` in its GSUB table and no `liga`. `unheld.md` does not name this order.
>
> **Time:** 16 runs of the three packages, 26.9 to 41.0 s each, 523 s in all; `./tokens` takes nearly all of it.
> - **Tests that changed meanwhile:** `cmd/generate/main_test.go` and `tokens/views_test.go` changed in the worktree while I worked. I copied the new files, then ran the case with no fault and all six again: same results. At the end of that second round, before the last run of M4, the copy was equal to the worktree.
> - **Two faults replaced, not counted above:**
>   - `facesIn` working in place on the slice it receives: green, but the output is the same even with a substitute in the tokens, so it is no fault today.
>   - `context` after `medium` in `resolutionOrder`: the style sheet refuses to be derived ("brand, light on paper: no role changes"), so the check of the generated files saw it.
