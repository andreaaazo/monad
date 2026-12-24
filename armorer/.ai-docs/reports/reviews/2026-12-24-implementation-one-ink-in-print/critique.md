<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of one ink in print, 2026-12-24: the trial

A part of `.ai-docs/reports/reviews/2026-12-24-implementation-one-ink-in-print.md`. It holds, word for word, the brief and the reply of the mutation trial. The verdicts are in the report.

## Brief M

You run a mutation trial on a change of Armorer, the design system of Monad (Go). You did not write the change. Your job: seed small faults in its code or data, run the unit tests on each, and report which test failed or that the fault survived. Try to find faults that survive.

Where you work: only inside `/home/andreaaazo/.claude/jobs/6a9e6d5a/tmp/impl/trial/`. It holds `armorer/` (the module with the change applied, your scratch copy to mutate), `clean/` (the same, never touch it: restore from it), and `change.diff` (the whole change against the default branch). Write nothing anywhere else, above all nothing in `/home/andreaaazo/Dev/monad`.

Read first, in this order: `armorer/CLAUDE.md`, `armorer/.ai-docs/principles.md` (principle 4), the sections "Tests" and "Design system" of `armorer/.claude/skills/revisiona/checklist.md`, `change.diff` whole, then `armorer/.ai-docs/code/internal/css.md` and `armorer/.ai-docs/code/tokens.md`. Those two docs are not updated for the change yet: do not report that.

What the change does: when a web page prints, the four state colours take the ink of the text. The token document gets a third modifier, `medium` (`wide`, `sheet`); `tokens/medium/sheet.tokens.json` gives the four aliases; `internal/css` compares each view on paper with the one on screen and writes the difference under `@media print`; `cmd/generate` wires it.

What to do:
- Seed five or six faults, each alone, each small and plausible: a value changed, a condition inverted or widened, an element left out, two arguments swapped, an order changed. Spread them: the Go of `internal/css/css.go`, the template `internal/css/sheet.css.tmpl`, `cmd/generate/main.go`, the token files and `tokens/contrast.schema.json`, and also the new or changed TESTS themselves (an assertion that could be weakened with no one noticing: then say what real fault it would hide, and prove it by seeding that fault too). Prefer the ones you think will survive. No fault that only changes words of a description.
- After a fault in the generator, the template or the tokens, generate the sheet again, as a developer would, so that a test that only sees a stale file does not count: from `armorer/`, `mise exec -- go run ./cmd/generate tokens generated/armorer.css > ../sheet.css && cp ../sheet.css tokens/generated/armorer.css`. Say when the generator itself refuses.
- Run the tests from `armorer/` with: `MISE_TRUSTED_CONFIG_PATHS=/home/andreaaazo/.claude/jobs/6a9e6d5a/tmp mise exec -- go test ./internal/css ./cmd/generate ./tokens`. It takes a few seconds, a pinned headless browser included. The package `fonts` fails only because the copy is no git repository: leave it out.
- Restore from `clean/` after each, and end with the tests green on the restored copy.

Rules: no web at all, no WebFetch, no WebSearch; no long test; no git command; stop no program you did not start; never open the code, tests or data of the packages `apca-w3` or `SAPC-APCA`, copies on this machine included; never read `/home/andreaaazo/Dev/monad/assets`; do not start other agents.

Return, as your final message, a table with one row for each fault: its number, the file, the exact edit (old text and new text), whether the generator refused, the test or tests that failed or "survived", and for each survivor: why it matters in practice, or why it changes nothing, and the test you would add. Then the command and the output of the final green run.

## Reply M

**Result: 13 faults seeded, 9 survived in some form.** Two of them matter: faults 3 and 4, in the template. They change what a product prints and break a sentence of `README.md`, and no test sees them once the literal of `css_test.go` is rewritten with the template. I went past the six you asked for: 1b, 1c, 5b and 6b are cheap variants. No survivor breaks today's `armorer.css` for a page that sets no colour of its own.

I regenerated the sheet after each fault and restored from `clean/`. I tried every test proposed below: green on the clean copy, red on its fault.

| # | File | Edit (old → new) | Generator | Result |
| --- | --- | --- | --- | --- |
| 1 | `internal/css/css.go`, `printedRoles` | `if !slices.Equal(roles, printed[0]) {` → `if theme == dark && !slices.Equal(roles, printed[len(printed)-2]) {` | runs, same sheet | **survived** |
| 1b | `css.go`, `Write` | after `err = sheet.check(media[medium])`: `if err != nil {` → `if err != nil && !(medium == sheet.Paper && errors.Is(err, ErrScheme)) {` | runs, same sheet | **survived** |
| 1c | `css.go`, `sameColor` | `token.Color == other.Color` → compares `Lightness` and `Hue` only | runs, same sheet | **survived** |
| 2 | `css.go`, `changes` | dropped `&& shown[name].Alias == screen[name].Alias` | runs, `info` leaves the sheet | failed: `TestWriteGivesTheWholeSheet`, `TestWriteDoesNotDependOnTheOrderOfTheViews`, `TestWriteRefusesWhatTheSheetCannotSay` (4 cases), `TestRunReportsOutputItCannotWrite`, `TestPaperInksTheRolesTheReadmeNames` |
| 3 | `internal/css/sheet.css.tmpl` | selectors of the print rule: `:root{{ range .Sections }}, [data-context="…"]{{ end }}` → `:root, [data-{{ .Theme }}], [data-{{ .Context }}]`, the list of the rule just below it | runs, sheet changed | Template alone: `TestWriteGivesTheWholeSheet` and `TestWriteDoesNotDependOnTheOrderOfTheViews` fail. With the literal `written` rewritten too: **survived** |
| 4 | `sheet.css.tmpl` | the whole `@media print` block moved after the closing brace of `@layer armorer.context`, so outside any layer | runs, sheet changed | as 3: the same two tests alone; with the literal rewritten: **survived** |
| 5 | `cmd/generate/main.go` | arguments swapped: `Default: defaultOf(document, mediumName), Screen: defaultOf(document, contextName)` | **refused**: `medium wide: neither evidence nor sheet` | failed: `TestRunRefusesFaultsAndWritesNothing` (4 cases), `TestRunReportsOutputItCannotWrite`, `TestGeneratedFilesAreInLine` |
| 5b | `main.go`, end of `defaultOf` | `return ""` → `return name` | runs, same sheet | **survived**, changes nothing |
| 6 | `tokens/medium/sheet.tokens.json` | `color.state.info` left out (on screen it already has the colour of the ink, so it looks redundant) | runs, sheet changed | failed: `TestTokensAreTheSignedOnes` (the 6 sheet views), `TestPaperInksTheRolesTheReadmeNames` |
| 6b | `tokens/armorer.resolver.json` | in `resolutionOrder`, `medium` before `context` | **refused**: `brand, light on paper: no role changes` | failed: `TestGeneratedFilesAreInLine`, `TestModifiersAreTheSignedOnes`, `TestTokensAreTheSignedOnes`, `TestPairsAreTheSignedOnes` (Brand on a sheet) |
| 7 | `tokens/contrast.schema.json`, items of `when` | `"minProperties": 1,` → `"maxProperties": 2, "minProperties": 1,` | runs, same sheet | **survived** |
| 8 | test: `internal/css/css_test.go`, `choice` | `mark.Alias = "a.ink.$root"` → `mark.Alias = "a.ink"` | same sheet | **weaker test, all green** |
| 8F | `css.go`, `property`, with 8 in place | `strings.ReplaceAll(strings.TrimSuffix(path, root), ".", "-")` → `strings.ReplaceAll(path, ".", "-")` | runs, same sheet | **survived** with 8. Without 8, the same three `TestWrite…` tests of fault 2 fail |

**The survivors that matter**

- **3 and 4.**
  - `README.md` says "A state colour that you set yourself prints as you set it". I had the pinned browser print a page whose product sets `:root { --color-state-error: rgb(1, 2, 3) }`, once with no layer (before the link) and once in `@layer app`.
  - Clean sheet: the product's colour in all 18 cases.
  - Fault 3: a section with `data-theme` or `data-context` prints the ink instead.
  - Fault 4: the ink wins on `:root` too, even over `@layer app`.
  - Why nothing sees it: the browser test never puts a product's own role on paper, and `sheet_test.go` checks neither the selectors nor the layer of the print rule. `.ai-docs/code/internal/css.md` itself says the literal "stops no fault made on purpose".
  - Test to add, one for both: in the print listener of `testdata/browser/page.js`, set `product.textContent` to that rule, with no layer and in `@layer app` after the README's order line. Read `--color-state-error` with `look(none, onSection)` for the 9 pairs of theme (none, light, dark) and context (none, evidence, product). In `browser_test.go`, want 18 values, all `rgb(1, 2, 3)`. A working draft is in `trial/proofs2.py`.

- **1.**
  - The case "a role that paper changes in one view only" changes only home in dark, so it never compares two contexts.
  - With the fault, the set of the first context in alphabetical order (Brand) is printed for all. I gave Brand's `state.error` the ink on screen: the clean generator refuses (`evidence, light changes other roles`), the faulty one writes a sheet where `error` is not inked for anyone.
  - On the real files other tests then fail too (`TestPaperInksTheRolesTheReadmeNames`, the browser), so the gap is in the unit test of `internal/css`.
  - Test to add: a case in `TestWriteRefusesWhatTheSheetCannotSay`, "a context that paper changes otherwise": `alias(13, "a.ink.hover")(alias(12, "a.ink.hover")(permutations))`, `ErrPaper`, `home, light changes other roles: no form for it on paper`.

**The minor survivors**

- **1b.** No case has a paper whose ground and ink are swapped, so the scheme check on paper is untested. On the real tokens many other tests catch it. Add a case: `recolor(8, 0, 0.09)`, `ErrScheme`, `on leaf: home, light: ground and ink of the other color scheme`.
- **1c.** Only a hue is tried alone. In practice it needs the same alias with a colour that differs in chroma only, which is very rare. Add the twin of "a color of another hue alone on paper" with `Chroma = 0.11`.
- **7.** The edge "every choice in one" still gives two members, but a choice now has three, and no test shows the schema taking a `medium`. A rule for one theme, one context and one medium would be refused: loud, but wrong. Change that case to `members{"context": "product", "medium": "sheet", "theme": "light"}`.
- **8 and 8F.** The `$root` in that one line of the fixture is all that holds the suffix of an alias. No real alias on a sheet has one today. With the fault, an alias to `color.action.primary.$root` is refused with a wrong reason (`takes its color from no other role`), where the clean code writes `var(--color-action-primary)`. It fails loud. To keep it from being tidied away, add a named case whose alias ends in `.$root`.
- **5b.** Changes nothing: with the modifier missing, `place` refuses every view before it reads that value. No test needed.

**Two controls**

- The print rule on `:root` alone, literal rewritten: the browser tests fail on Brand sections.
- `@media print and (forced-colors: none)`, literal rewritten and the new loop over `seen.Printed` in the forced-colours test removed: `TestSheetSetsNothingElse` still fails. So for that fault the new check in forced colours is a second witness, not the only one.

**Final green run**, after `diff -r clean armorer` gave no difference, from `trial/armorer/` (your command plus `-count=1`, so nothing comes from the cache):

```
$ MISE_TRUSTED_CONFIG_PATHS=/home/andreaaazo/.claude/jobs/6a9e6d5a/tmp mise exec -- go test -count=1 ./internal/css ./cmd/generate ./tokens
ok  	github.com/andreaaazo/monad/armorer/internal/css	0.024s
ok  	github.com/andreaaazo/monad/armorer/cmd/generate	0.011s
ok  	github.com/andreaaazo/monad/armorer/tokens	0.349s
```

I left three scripts in `/home/andreaaazo/.claude/jobs/6a9e6d5a/tmp/impl/trial/`: `trial.py` (the faults, with their exact text), `proofs.py` and `proofs2.py` (the proofs and the proposed tests). `python3 trial.py` runs every fault again and restores after each. In the scripts the names differ from the table: `1d` is row 2, `2`/`2L` row 3, `3`/`3L` row 4, `4` row 5, `4b` row 5b, `5` row 6, `5b` row 6b, `6` row 7, and the `7…` names are rows 8 and 8F.
