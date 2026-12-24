<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the resolved views, 2026-12-24: the trial

A part of `.ai-docs/reports/reviews/2026-12-24-implementation-resolved-views.md`. It holds, word for word, the brief and the reply of the mutation trial. The verdicts are in the report.

## Brief M

You run a mutation trial on a change you did not write. You change nothing in the repository: you work only in a scratch copy.

Read first, whole:
- `/home/andreaaazo/Dev/monad/.claude/worktrees/token-views/armorer/CLAUDE.md` ("Commands", "How to work here")
- in the same folder: `internal/views/views.go`, `internal/views/views_test.go`, `internal/oklch/oklch.go`, `internal/oklch/oklch_test.go`, `cmd/generate/main.go`, `cmd/generate/main_test.go`, `scripts/generate`, `tokens/armorer.views.schema.json`, `tokens/views_test.go`, `tokens/schema_test.go`. The change is what `git diff HEAD` shows there, with the files it adds.

What the change does: `cmd/generate` writes one more generated file, `tokens/generated/armorer.views.json`: every colour role, resolved, in each of the six views (theme light or dark, context evidence, product or brand), in OKLCH and in HEX. `tokens/armorer.views.schema.json` is its schema, written by hand. No product reads the file yet; one day a program that does not take OKLCH will.

Your copy: make a folder of your own under `/home/andreaaazo/.claude/jobs/3c1752ee/tmp/trial/` and copy there the whole folder `/home/andreaaazo/Dev/monad/.claude/worktrees/token-views` without `.git` (so `<copy>/armorer/` is the module). Do not run mise inside the copy (it is not trusted): take the environment of the module once with `mise -C /home/andreaaazo/Dev/monad/.claude/worktrees/token-views/armorer env --json`, then run the pinned Go in the copy with that environment, `go test -count=1 -shuffle=on ./...`, which is what the unit tests of the project run. Never edit, commit, stash or generate inside the worktree itself.

The task:
1. Run the tests on the untouched copy: they must be green.
2. Choose four to six small faults that a person could really make, or that an update could bring, in the files above that are not tests: a value changed, a condition inverted, an element left out, an order swapped. Choose those you think most likely to pass unseen and to give a reader a wrong or missing colour, not those that a literal obviously catches. You may try more than six when they are cheap.
3. For each one, alone: apply it, and when it changes what the generator writes, run it twice: once as it is, and once after writing the generated files again in the copy (`go run ./cmd/generate tokens FILE` for each file, in the order of `scripts/generate`), as a developer who runs `task generate` would do. Run the tests. Then put the file back.
4. Then weaken the tests: up to four faults in the test files themselves (an assertion that no longer compares, a table row that goes, a helper that returns too early) and say whether anything notices.

No test or trial of yours may take more than two minutes. No network, no `WebFetch`, nothing written outside your folder, no subagent.

Return, in English:
- one line: what you were given, and the names of the tools you have;
- a table: `| # | Fault (file, exact change) | As it is | After generating again | Test that failed, or "survived" |`;
- for each survivor: what a reader of the JSON would get wrong, and the smallest test that would see it;
- anything else you saw that is wrong in the change, with the command that shows it. No finding for its own sake.

The author stopped it halfway, then sent this:

Resume your mutation trial from where you were stopped: I stopped it, not a fault of yours.
The work is now committed: the change is what `git show HEAD` shows in the worktree, in place of `git diff HEAD`. Since you started, only documents under `armorer/.ai-docs/` were edited; the code, the tests, the schema and the generated files are the same. Before you go on, check that your copy is in its untouched state (compare its `armorer/cmd`, `armorer/internal`, `armorer/scripts` and `armorer/tokens` with those of the worktree), since a fault may still be in it. The rules of the first message all hold. Finish what is left of the task, then return the whole report in the form that the first message asks, with the results you already had and the new ones.

## Reply M

**Given:** your brief and your resume message; the `CLAUDE.md` of armorer and monados and a git status came with my context. **Tools:** Bash (the only one I used), Read, Edit, Write, Agent, Skill, ToolSearch, EnterWorktree, SubagentHandback, the claude-artifacts and Claude Docs MCP tools, plus deferred ones never loaded (Figma, Google Drive, WebSearch, LSP and others).

### Result

- **The colours in the JSON are well guarded.** Every fault that changed a colour, a role or a view in the file was caught, also after generating again.
- **Three real survivors:** the prose of the schema, the `$schema` address when it is wrong on both sides, and a double rounding that no token of today shows.
- **State of the copy:** on resuming, its `cmd`, `internal`, `scripts` and `tokens` equalled the worktree at `2ec463c`, and they do again at the end. The untouched copy is green (0.6 s a run) and generating again changes nothing. The worktree is clean.

### Faults in the change

"Parity" is `TestGeneratedFilesAreInLine`, "Values" is `TestViewsHoldTheSignedColorsOfTheRolesAlone`. A dash means that the generated files do not change.

| # | Fault (file, exact change) | As it is | After generating again | Test that failed, or "survived" |
|---|---|---|---|---|
| 1 | `armorer.views.schema.json`, description of `views`: "then light" → "then dark", "context is evidence" → "is product" | green | - | **survived** |
| 2 | same file: descriptions of lightness and chroma swapped | green | - | **survived** |
| 3 | `"../armorer.views.schema.json"` → `"../views.schema.json"` in `main.go` and in the `const` of the schema | red | green | as is: Parity, `TestViewsSchemaTakesTheFile`, `...TakesItsEdges`; then **survived** |
| 4 | `oklch.go`, `ToRGB`: channel rounded to 4 decimals, then to a byte (5 decimals: the same) | green | - | **survived** |
| 5 | as 4, to 3 decimals | red | red | `TestToRGBGivesTheBytesOfTheSignedColors`, `TestSignedColorsHaveTheirSignedHex`, `TestPairsAreTheSignedOnes`; Parity, then Values |
| 6 | `main.go`: `Levels` swapped to context, theme | red | red | `TestRunRefusesFaultsAndWritesNothing`; Parity, then Values and the three schema tests |
| 7 | `main.go`, `deriveViews`: drops `color.data.*` | red | red | Parity, then Values only |
| 8 | `main.go`, `deriveViews`: adds an unsigned role `color.text.link` | red | red | Parity, then Values only |
| 9 | `views.go`: wrong HEX for `color.surface.page` in dark brand only | red | red | Parity, then Values (`dark brand`) only |
| 10 | `views.go`: `TrimSuffix` → `TrimRight` for `.$root` | red | red | three `TestWrite...` tests; Parity, then Values |
| 11 | `views.go`: the theme's map made anew for each view | red | red | `TestWriteGivesTheWholeFile`, `...DoesNotDependOnTheOrder...`; Parity, then Values and the schema tests |
| 12 | `views.go`: `Canonicalize` → `Indent` | red | red | the same two `TestWrite...` tests, Parity |
| 13 | `views.go`: a colour outside sRGB no longer refused | red | - | `TestWriteRefusesWhatTheFileCannotSay`, `TestRunRefusesFaultsAndWritesNothing` |
| 14 | `oklch.go`: `linearLimit` 0.0031308 → 0.04045 | red | red | `TestEncodeGivesTheValuesOfTheStandard`, `TestSignedColorsHaveTheirSignedHex`, pairs; Parity, then Values |
| 15 | `scripts/generate`: neutral tokens derived last | red | not run | `TestScriptWritesEveryGeneratedFileInOrder` |
| 16 | Schema, 9 values loosened or tightened one at a time (HEX pattern twice, hue 360, `minItems`, `minProperties`, role pattern twice, lightness maximum, `const` oklch) | red, all 9 | - | `TestViewsSchemaRefusesEachFault`, or `...TakesItsEdges` and `...TakesTheFile` |
| 17 | Schema: each member taken out alone, 88 trials, only tests matching `Views\|Schema` in `./tokens` | red, all 88 | - | no survivor |

Three more were green, but I count them as equivalent, not as gaps:
- Roles chosen by `token.Alias == ""`: every role is an alias today.
- The context's map made anew: each view is written once.
- The channel passed through float32: the error is about 1e-5 of a byte, and the nearest token is 0.011 of a byte from a rounding edge.

### The survivors

I wrote each test below in the copy. It was green on the untouched code and red on its fault.

1. **Defaults in words.** Whoever builds a reader from the schema would fall back to the dark theme and the product context: a whole wrong view, not one wrong colour.
   - Test: for each of `load(t).Modifiers()`, the description of `views` contains `"then " + Default + "."` for theme and `"The context is " + Default + " "` for context. For theme, the resolver document already has a check like this, in `TestSetsAndModifiersAreDescribed`.
2. **Component descriptions.** `TestViewsSchemaDescribesEveryMember` checks only that a description exists. A person would read chroma as lightness.
   - Test: the three `ItemsArray` descriptions start with "The lightness", "The chroma", "The hue".
3. **`$schema` address.** No colour is wrong, but an editor or a validator finds no schema and checks nothing. The tests compare the address only with the `const`, never with a file.
   - Test: `path.Join(path.Dir(viewsName), address)` equals `resolvedFile().schema`.
4. **Double rounding.** Nothing is wrong today. A future token could be one step off in a HEX channel: 8 of the 999 greys at three decimals of lightness are, with 4 decimals.
   - Test: two rows in `TestToRGBGivesTheBytesOfTheSignedColors`: `{Lightness: 0.198}` gives 22, 22, 22 (sees 4 decimals) and `{Lightness: 0.189}` gives 20, 20, 20 (sees 5). Low value.

### Weakened tests

Alone, a weakened test nearly always stays green, so I also ran each with a fault behind it.

| # | Weakening | Alone | With a fault behind it |
|---|---|---|---|
| T1 | `views_test.go`: `maps.Copy(names, got)` removed | survived | with 8: Parity as is; **survived** after generating again |
| T2 | `tokens_test.go`: `views()` loses dark brand | survived | with 9: Parity as is; **survived** after generating again |
| T3 | `main_test.go`: Parity no longer covers the views file | survived | one HEX edited by hand: Values fails. Indent edited by hand: **survived** the unit tests; `scripts/generate --check` compares the bytes (read, not run) |
| T4 | `schema_test.go`: `refuses` returns before its table | survived | loosened HEX pattern: **survived** |

I went past four, cheaply:
- Values comparing `want` with itself: survived alone, and with 7 and with 9 after generating again.
- `describes` no longer comparing its list: survived.
- The row "a hue of 360" removed: survived.
- A row of `signedHex` removed: caught by `TestSignedColorsHaveTheirSignedHex` and Values.
- `isRole` inverted in `resolved()`: caught by Values.

What this shows:
- After generating again, **Values is the only test that sees faults 7, 8 and 9**.
- `views()` feeds many tests, and nothing holds it to six entries. A test that `views()` covers every input of `load(t).Permutations()` catches T2 (tried: green, then red).
- `refuses` serves the contrast and the neutral schemas too, so T4 silences all three at once. I found no small guard for it, only review.

### Anything else

- **README, same gap as survivor 1.** Changing "Take the context `evidence`" to `product`, or the example to `views.dark.brand["color.text.main"]`, leaves every test green. It is the text a reader would copy from.
- **No wrong value found.** I recomputed all 180 HEX from their `components` with a separate Python conversion: 0 differ.

### About my runs

- `TestTheRepositoryHoldsNoOtherFont` needs a git repository. The first run, without `.git`, failed there only; I ran `git init` and `git add` inside the copy, and it was green.
- My harness once left a hand-edited JSON in place, which spoiled the runs after it. I fixed it and ran those again; the tables hold only clean results.
- Early on, a `python3` shim started mise in the copy. It refused the untrusted file and I trusted nothing; after that I used `/usr/bin/python3`.
- Everything is in `/home/andreaaazo/.claude/jobs/3c1752ee/tmp/trial/`: the copy in `mut/`, the harness in `mutate.py`, the trials in `a.py` to `f.py`, the recomputation in `indep.py`.
- I did not run the fast checks or the linters.
