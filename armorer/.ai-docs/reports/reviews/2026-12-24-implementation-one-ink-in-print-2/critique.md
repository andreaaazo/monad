<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of one ink in print, 2026-12-24: the second trial

A part of `.ai-docs/reports/reviews/2026-12-24-implementation-one-ink-in-print-2.md`: the brief and the reply of the mutation trial, word for word; only the headings of the reply stand two levels lower. The verdicts are in the report.

## Brief M

You run a mutation trial on a change of Armorer, the design system of Monad (Go). You did not write the change. Your job: seed small faults in it, run the unit tests on each, and report which test failed or that the fault survived. Try to find faults that survive.

Where you work: only inside `/home/andreaaazo/.claude/jobs/6a9e6d5a/tmp/impl2/trial/`. It holds `armorer/` (the module with the change applied, your scratch copy to mutate), `clean/` (the same, never touch it: restore from it), and `change.diff` (the whole change, against the commit before it). Write nothing anywhere else, above all nothing in `/home/andreaaazo/Dev/monad`.

Read first, in this order: `armorer/CLAUDE.md`, `armorer/.ai-docs/principles.md` (principle 4), the sections "Tests" and "Design system" of `armorer/.claude/skills/revisiona/checklist.md`, `change.diff` whole, then `armorer/README.md` from "Colours in a web page" to the end of "On paper", and `armorer/.ai-docs/code/tokens.md`, "The tests". That doc is not updated for the change yet: do not report that.

What the change does: a product builds web pages on the generated style sheet `armorer/tokens/generated/armorer.css`, by what `README.md` tells it. On paper the four state colours take the ink of the text. The change adds to `README.md`: a block of CSS for `.part`, a part of a page with an ink of its own; the way a PDF, that of a slide, keeps its state colours; the advice to give a state colour its two values with `light-dark()`; and wider words on a colour alone. The browser test (`tokens/browser_test.go`, `tokens/testdata/browser/`, `tokens/sheet_test.go`) reads these from `README.md` and proves them in a real print of a pinned browser. The changelog and the description of `medium` in `tokens/armorer.resolver.json` changed too.

What to do:
- Seed five or six faults, each alone, each small and plausible: a value changed, a condition inverted or widened, an element left out, two things swapped, an order changed. Spread them: the CSS and the selectors that `README.md` gives, `internal/css/sheet.css.tmpl` where it bears on the new promises, and above all the new or changed TESTS themselves, in Go, HTML and JavaScript (an assertion or a fixture that could be weakened with no one noticing: then say what real fault it would hide, and prove it by seeding that fault too). Prefer the ones you think will survive. No fault that only changes words that no program reads.
- After a fault in the template or the tokens, generate the sheet again, as a developer would, from `armorer/`: `mise exec -- go run ./cmd/generate tokens generated/armorer.css > ../sheet.css && cp ../sheet.css tokens/generated/armorer.css`. Say when the generator itself refuses.
- Also look for one case that a product meets, following `README.md` to the letter, where what it promises is false on paper: try it in the pinned browser, `mise which chrome-headless-shell` run in `armorer/`. A small driver, with an example of its use, is `/home/andreaaazo/.claude/jobs/6a9e6d5a/tmp/crit2/pipe.py` and `slides.py` beside it; Python with Pillow is `/home/andreaaazo/.claude/jobs/6a9e6d5a/tmp/venv/bin/python`.
- Run the tests from `armorer/` with: `MISE_TRUSTED_CONFIG_PATHS=/home/andreaaazo/.claude/jobs/6a9e6d5a/tmp mise exec -- go test ./internal/css ./cmd/generate ./tokens`. It takes a few seconds, the browser included. The package `fonts` fails only because the copy is no git repository: leave it out.
- Restore from `clean/` after each, and end with the tests green on the restored copy.

Rules: no web at all, no WebFetch, no WebSearch; no long test, no command over a minute; no git command; stop no program you did not start; never open the code, tests or data of the packages `apca-w3` or `SAPC-APCA`, copies on this machine included; never read `/home/andreaaazo/Dev/monad/assets`; no Figma; do not start other agents.

Return, as your final message, a table with one row for each fault: its number, the file, the exact edit (old text and new text), whether the generator refused, the test or tests that failed or "survived", and for each survivor: why it matters in practice, or why it changes nothing, and the test you would add. Then what you found of the promises of `README.md`, with the page you printed and what came out. Then the command and the output of the final green run.

## Reply M

### Mutation trial, one ink in print

**Result:** 8 main faults seeded.
- 3 faults in `README.md` survive every test.
- 2 weakened fixtures survive. Each hides a real fault, which I proved by seeding it.
- 1 template fault is seen only by the literal of `internal/css`.
- 2 are killed.

Four cases that follow `README.md` to the letter do not print what it promises. All runs used `-count=1`. "Browser, 4" below means the four subtests of `TestBrowserGivesTheSignedColorsInEveryCombination`; "browser, forced" means `TestBrowserKeepsTheRulesOfTheReadmeInForcedColors`.

#### The faults

| # | File | Edit (old → new) | Generator | Result |
|---|---|---|---|---|
| 1 | `README.md`, `.part` block | `  .part {` → `  .part > * {` | not run | **Survived** |
| 2 | `README.md`, `.part` block | `  .part {` → `  .part,` newline `  .part * {` | not run | **Survived** |
| 3 | `README.md`, PDF bullet | ``and `[data-context="brand"]`, with the four`` → ``and `[data-context]`, with the four`` | not run | **Survived** |
| 4 | `sheet.css.tmpl`, print block of the context layer | `:root` keeps `var(--color-text-primary)`. Brand gets a block of its own with the value of its ink, `--color-state-*: oklch(0.95 0.0055 312.81)`, in place of the `var()` | accepted | Only `TestWriteGivesTheWholeSheet` and `TestWriteDoesNotDependOnTheOrderOfTheViews` fail. With the literal of `css_test.go` rewritten too, as a developer would: **survived** |
| 5 | `sheet.css.tmpl` | The `@media print` block of the four states moves out of `@layer armorer.context`, to the end of the file, inside `@layer print { … }` | accepted | Killed by the two literal tests and browser, 4. Literal rewritten: still killed by browser, 4 |
| 6 | `page.js`, `lookWith` (weakened fixture) | `` `${asked.get("order")} @layer app { ${text} }` `` → `` `${asked.get("order")} ${text}` `` | not run | **Survived**. With it, fault 5 (literal rewritten) **survives too** |
| 7 | `page.html` (weakened fixture) | `.part { --color-text-primary: rgb(7, 8, 9); }` → the same with `color: rgb(7, 8, 9);` added | not run | **Survived**. It hides this fault: the four `var(--color-text-primary)` of the `.part` block → `currentColor`. Alone that is killed by browser, 4 and forced; with the weakened fixture it **survives** |
| 8 | `README.md`, `.part` block | the line `--color-state-info: var(--color-text-primary);` removed | not run | Killed by browser, 4 and forced |

##### Why each survivor matters, and the test to add

I ran tests 1 to 4 and 6 on the clean copy (green) and against their fault (killed).

1. **The part's own edge is lost.**
   - The fixture reads only children of `.part`. A white-ink part on navy with `border-left: … var(--color-state-error)` prints that edge (21,22,28) on navy (16,42,107), close to invisible. With the README's rule it prints white.
   - Test: give `.part` in `page.html` `border: 1px solid var(--color-state-error)`. Add `.part border-color` to `readmeParts` as `--color-state-error`, and to `paperParts` as `rgb(7, 8, 9)`.
2. **A state colour the product sets inside a part is overwritten.**
   - A card in the part with its own error `#ffc9c2` prints white; with the README's rule it prints (255,201,194).
   - Test: a child `.own { --color-state-error: rgb(1, 2, 3); color: var(--color-state-error) }`, wanted as `rgb(1, 2, 3)` on screen and on paper. Write the selector as plain `.own`: my first try, `.part > .own`, had a higher specificity and let the fault pass.
3. **Sections of evidence and product reset to Armorer's colours.**
   - With the kept block and then the product's own error on `:root`, a section with `data-context="evidence"` prints Armorer's red (138,66,59), not the product's blue (0,80,255).
   - Test: on paper, the kept text followed by a `:root` with own states, over "", evidence and product.
4. **The promise "that ink is the `--color-text-primary` … of Brand" has no browser test.**
   - A product that sets its ink on Brand to `#ffd000` gets text in that ink and the four states in (240,237,241).
   - Test: set `inks` on `:root, [data-context="brand"]` and run `lookWith(inks, everyContext)`. That gives 24 combinations, with the error in Brand wanted as `rgb(7, 8, 9)`. It also gives the second value of `light-dark()` a purpose (see "Other faults").
6. **It changes nothing today, but it removes the only browser proof that a product in a layer wins on paper.**
   - With fault 5, an own error in `@layer app` prints in the ink.
   - Test: check in Go that 12 of the 24 `KeptOnPaper` looks hold `@layer app {` in `Product`. The same count fits `InkedOnPaper` (9 of 18); that one I did not run.
7. **`currentColor` is wrong as soon as an error sits in quieter words of the part.**
   - It printed (143,164,216) in place of white.
   - The present fixture is right, but only because `.part` sets no `color`. Test: a state inside a child with another `color` would hold it whatever the fixture. Not run.

##### Other faults tried

- **Survived, no harm shown:**
  - `inks` back to `rgb(1, 2, 3)` with no `light-dark()`. It hides nothing I could find: with the print `color-scheme` of dark also removed, the `printed` looks still fail. Test 4 above makes it fail.
  - `.part` info set to `var(--color-state-error)`: the same colour by a chain.
  - The two places of the PDF bullet swapped: equivalent.
  - `.part` under `@media print and (min-width: 40em)`, or `and (prefers-color-scheme: light)`. The test prints one paper size only; I did not print a smaller one.
- **Survived, contrived:** `everyContext` for the kept states → `["", "evidence", "product", ""]`. The count stays 24 and Brand is never read: the tests guard how many combinations there are, not which.
- **Killed by the browser test:**
  - Brand left out of the print block.
  - The print block widened to `[data-context]`. (For both of these the literal failed too: my rewrite of it did not match.)
  - The kept states on evidence in place of Brand.
  - `lookWith` with no layer order.
  - `.part > .error` drawn from info.
  - `want.medium = "wide"` removed.
  - `paperParts` wanting the page's ink.
- **Killed by many tests:** `state.info` on a sheet → `{color.text.display}` (table, contrast, README names, browser).
- **Generator refused:** `state.info` → `{primitive.dark}`, with `MissingTarget in medium/sheet.tokens.json at color.state.info`. That name does not exist, so this shows only that a missing target is refused.

#### The promises of `README.md` on paper

Printed with the pinned browser, 159.0.8154.112, on A4, colours read from the pixels. The pages (`.html`, `.pdf`, `.png`) are in `/home/andreaaazo/.claude/jobs/6a9e6d5a/tmp/impl2/trial/print/`.

**Four cases where it does not hold:**

1. **A product with its own error that also keeps the colours of its slides** (`d-own-then-kept`).
   - Page: `:root { --color-state-error: light-dark(#0050ff, #99bbff) }`, then the block of the PDF bullet with "the four lines that `:root` has".
   - Result: the error is blue (0,80,255) on screen and Armorer's red (138,66,59) in the PDF. This goes against "A state colour that you set yourself prints as you set it".
   - In the other order it prints blue (`d2-kept-then-own`). The README does not mention order, nor that a state already set is to be left out of the four.
2. **A part with its own ink and its own error** (`e4-part-own-error-block-after`).
   - Page: `.part` with a navy ground, white ink and error `#ffc9c2`, then the README's `.part` block.
   - Result: the error prints white, not as set. With the block before the product's rule it prints (255,201,194) (`e5-…-before`). An own error set on `:root` is lost inside the part too (`e6-…`).
   - So two sentences of the section collide, and the source order decides. The README does not say so.
3. **A slide with a `.part`, both blocks copied** (`e3-part-and-kept`).
   - Result: the four states of the part print in its ink, white, although the PDF bullet says setting them on `:root` and Brand keeps their colours. The README does not say to leave the `.part` block out there.
4. **An ink of the product for dark alone** (`f-own-ink-dark-alone`).
   - Page: `<html data-theme="dark">` with `[data-theme="dark"] { --color-text-primary: #ffe9c0 }`.
   - Result: the text and all four states print (171,156,129) on white.
   - The advice on `light-dark()` covers a state colour only. The same trap on the ink now takes the four states with it.

**Minor:** "A PDF that a browser makes is a print too" is false when the tool that makes it emulates the `screen` medium. `printToPDF` after `setEmulatedMedia: screen` kept the state colours and the dark ground (`g-emulated-screen`). The kept block is then not needed.

**Held as promised:**
- A dark theme, and a dark system with no attribute, print the states in the ink.
- This holds with `transition: color .3s` on the states too.
- The kept states print in light and in Brand.
- A dark slide with the kept block prints in the light theme, with the light state colours.
- `.part` prints in its own ink.

#### Final green run

`diff -r clean armorer` finds no difference, and the sheet generated again is the same byte for byte. From `armorer/`:

```
$ MISE_TRUSTED_CONFIG_PATHS=/home/andreaaazo/.claude/jobs/6a9e6d5a/tmp mise exec -- go test -count=1 ./internal/css ./cmd/generate ./tokens
ok  	github.com/andreaaazo/monad/armorer/internal/css	0.029s
ok  	github.com/andreaaazo/monad/armorer/cmd/generate	0.014s
ok  	github.com/andreaaazo/monad/armorer/tokens	0.426s
```

I wrote only inside `trial/`. My scripts stay there: `m.py`, `t1.py` to `t5.py` (`t4.py` and `t5.py` hold the proposed tests as edits), and `print/`.
