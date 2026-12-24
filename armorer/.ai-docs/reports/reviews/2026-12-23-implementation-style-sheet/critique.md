<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the style sheet, the fixes of its crit, 2026-12-23: the trial

A part of `.ai-docs/reports/reviews/2026-12-23-implementation-style-sheet.md`. It holds, word for word, the brief and the reply of the mutation trial. The verdicts are in the report. ADRs 0033, 0034 and 0035 of this work, named here with the numbers of that day, are now 0038, 0039 and 0040.

## Brief M

You run a mutation trial on a change of Armorer, a Go module that holds design tokens and generates a style sheet from them. You did not write it. The question: which faults could enter this change with every test green?

Your scratch copy, the only place you write: /home/andreaaazo/.claude/jobs/d19e74e6/tmp/fix/trial/armorer. It is a plain folder, not a git repository. Copy a file aside before you change it, and put it back after each fault.

How to run, from any folder:
- the unit tests: /home/andreaaazo/.claude/jobs/d19e74e6/tmp/fix/trial/run test -count=1 ./...
- the style sheet, after a fault in the template or in the Go code, as a developer would write it again: /home/andreaaazo/.claude/jobs/d19e74e6/tmp/fix/trial/run run ./cmd/generate tokens generated/armorer.css, its output written over /home/andreaaazo/.claude/jobs/d19e74e6/tmp/fix/trial/armorer/tokens/generated/armorer.css.

Read first, in /home/andreaaazo/.claude/jobs/d19e74e6/tmp/fix/trial/armorer: CLAUDE.md, .ai-docs/principles.md, .ai-docs/critique.md ("Subagents", the mutation trial), .ai-docs/decisions/0025-*.md, 0033-*.md, 0035-*.md and 0036-*.md, and .ai-docs/reports/crits/2026-12-23-style-sheet.md, whose ten findings the change answers. Then the change:
- internal/css/sheet.css.tmpl and internal/css/css_test.go;
- tokens/generated/armorer.css, tokens/sheet_test.go, tokens/browser_test.go, tokens/testdata/browser/;
- README.md, from "Colours in a web page" to the end of "On paper", and CHANGELOG.md;
- .ai-docs/code/internal/css.md and .ai-docs/code/tokens.md.

What to do:
1. Read the change, and choose six small faults that a developer could really make, and that you believe the tests may miss: a value changed, a condition inverted, an element left out, two that hide each other. Go for what the page of a product, or its print, shows wrong, and for what fails in silence. Do not spend one on a change that cannot matter.
2. Apply each alone. When the fault is in a source, also write the sheet again. Run the unit tests, then once more with -skip 'TestWriteGivesTheWholeSheet|TestWriteDoesNotDependOnTheOrderOfTheViews', since an edit of the template rewrites that literal too. Put everything back.
3. For each survivor: what a page would then show or what would then break, how sure you are, and the smallest test that would catch it.
4. Try each rule and each sentence of README.md in the browser of the tests, chrome-headless-shell in the folder that the script /home/andreaaazo/.claude/jobs/d19e74e6/tmp/fix/trial/run puts first in PATH (with --no-sandbox and a --user-data-dir under /home/andreaaazo/.claude/jobs/d19e74e6/tmp/fix/trial/tmp), on a page with sections of another theme and of the brand context: say which one is false.

Rules: use /home/andreaaazo/.claude/jobs/d19e74e6/tmp/fix/trial/tmp for temporary files, never /tmp. No WebFetch and no web at all. Never run mise, git, task or any script of scripts/. Nothing outside /home/andreaaazo/.claude/jobs/d19e74e6/tmp/fix/trial. No command longer than a minute. Stop only the programs you started. Do not change the tests to make a point.

Reply with a table: number, file, the exact change (old, new), files generated again or not, the test that failed or "survived", with the literal and without. Then one paragraph for each survivor. Then anything in the change that you saw is wrong, each with the evidence anyone can run again. Plain text, no preamble.

## Reply M

MUTATION TRIAL, style sheet of Armorer. All paths are under /home/andreaaazo/.claude/jobs/d19e74e6/tmp/fix/trial/.

Result: with every test run, two of the six faults leave everything green. Both are in README.md. The other four are in the template and are stopped only by the literal of internal/css. A developer who changes the template rewrites that literal too, and then all four pass, browser test included.

"Literal" means TestWriteGivesTheWholeSheet and TestWriteDoesNotDependOnTheOrderOfTheViews. The baseline was green before and after. Every file was put back (sha256 of all 1163 files checked). No test was changed.

| # | File | Old -> new | Sheet written again | With the literal | Without |
|---|---|---|---|---|---|
| 1 | internal/css/sheet.css.tmpl | the last rule, `:root, [data-theme], [data-context] { background-color…; color… }` -> the same rule inside `@media screen { … }` | yes | the two literal tests fail | survived |
| 2 | internal/css/sheet.css.tmpl | in the context section, `{{ .Name }}: {{ .Value }};` -> `{{ .Name }}: {{ .Value }} !important;` | yes | the two literal tests fail | survived |
| 3 | internal/css/sheet.css.tmpl | `:root`, after `color-scheme: light dark;`: nothing -> `accent-color: var(--color-action-primary);` | yes | the two literal tests fail | survived |
| 4 | README.md | `@layer armorer, app;` -> `@layer app, armorer;` | no | survived | survived |
| 5 | README.md, `:root ::selection` | `color: var(--color-text-inverse);` -> `color: var(--color-text-primary);` | no | survived | survived |
| 6 | internal/css/sheet.css.tmpl | after `print-color-adjust: exact;`: nothing -> `forced-color-adjust: none;` | yes | the two literal tests fail | survived |

I tried no pair of faults that hide each other: I found none that I expected to pass.

Five extra probes, outside the six:
- Rule for paper removed: the browser test fails, with and without the literal.
- `print-color-adjust: exact` removed: the same.
- `only` left out of the rule for paper: the browser test fails in the two "imposes dark" cases, with and without the literal.
- `only` left out of `[data-theme="dark"]`: held by the literal alone.
- `only` left out of the Brand scheme: held by the literal alone.

SURVIVORS

1. Ground only on screen. Paper loses what ADR 0035 decided.
- Effect, seen in a PDF without grounds: a Brand page prints on the browser's #121212 instead of #030306. A Brand section in a light page prints on white, with its fields as dark slabs. Text there that takes a role goes pale: `--color-text-secondary` is Lc 24.6 on white, and a link is almost gone.
- Why it passes: `showPaper` in page.js turns `print` into `all`, but leaves `screen` rules active. Its "paper" is therefore screen plus print.
- Certainty: sure.
- Smallest test: in `showPaper`, also set `part.media.mediaText = "not all"` when it is `"screen"`. I did not run this. The text test below also catches it.

2. `!important` on the Brand roles.
- Effect: `[data-context="brand"] { --color-action-primary: rgb(200,0,0) }` in a product gives rgb(200, 0, 0) today, and oklch(0.95 0.0055 312.81) with the fault, with no message. "Your own rules win over the file" becomes false.
- Why it passes: the product cases in page.js try a ground and an ink, never a role.
- Certainty: sure.
- Smallest test: add a role to the product rule of page.js, for example `--color-text-primary: rgb(7, 8, 9)`, and read it through the swatch.

3. `accent-color` on `:root`. This is the trap that README.md warns products about, moved into the sheet.
- Effect: in a dark section of a light page the computed accent is oklch(0.2 …) on a ground of oklch(0.19 …), Lc 0. The box of a ticked checkbox disappears. A progress bar reads reversed: the done part is dark and the rest is white.
- Limit: a product that already uses the README rule on `input, progress` does not see it.
- Certainty: sure.
- Smallest test: the text test below.

4. The layer order in README.md, reversed.
- Effect: a product that copies the line loses its ground, its ink and any role it sets on a Brand section. On elements with an attribute the sheet wins, silently. The order as written today is right (tried).
- Why it passes: the browser test proves both orders with names of its own, and nothing ties it to the README line.
- Certainty: sure.
- Smallest test: read the `@layer …;` statement out of README.md, put it before the link in the test page, and check that a rule in `@layer app` wins.

5. The ink of the selection in README.md.
- Effect: selected words vanish in every theme, since highlight and ink are the same colour (Lc 0).
- Why it passes: TestReadmeNamesPropertiesOfTheSheet checks only that the names exist.
- Certainty: sure.
- Smallest test: load the README css block into the test page, and compare `getComputedStyle(p, "::selection")` in a light, a dark and a Brand section with the signed `surface.highlight` and `text.inverse`. The same loading can check the link, the disabled button, the field and the placeholder. It would not catch the loss of `:root` before `::selection`, which only pixels show.

6. `forced-color-adjust: none` on Brand.
- Effect: under forced colours a Brand section stays black while the rest of the page takes the reader's colours. The reader's choice is ignored.
- Why it passes: no test runs with forced colours.
- Certainty: sure in the emulated mode; not tried on Windows.
- Smallest test: the text test below.

One text test in tokens/sheet_test.go catches 1, 2, 3 and 6. It needs no new browser run:
- the plain properties of the sheet are exactly `color-scheme`, `print-color-adjust`, `background-color` and `color`;
- `!important` stands only on `color-scheme`;
- the only `@media` is one `@media print`.
I ran this rule as a script, not as a Go test: the real sheet passes and each of the four faulty sheets is refused. It does not check `only`.

WHAT IS WRONG IN THE CHANGE

A. README.md, "On paper": "A dark theme prints in the colours of the light one" is false when a product makes its page dark with `:root { color-scheme: dark }` and no attribute. .ai-docs/code/internal/css.md allows that ("a product may still ask for one theme").
- Printed without grounds, the ink is #9c9b9d, Lc 53, and the native fields are dark slabs: finding 1 of the crit again. With `data-theme="dark"` the ink is #15161c, Lc 105.
- To run again: link the sheet, add that line, print to PDF without backgrounds.
- Fix: say in README.md that a dark page is asked for with `data-theme="dark"`, also for the whole page. This is the most important of the list.

B. README.md, "The roles would change and the ground would not, so the text would disappear" is true only for text that takes a role itself.
- `section { color-scheme: dark }` on a light page: text that inherits its colour stays oklch(0.2 …) and can be read. An element with `color: var(--color-text-primary)` becomes oklch(0.95 …), Lc 0. Minor.

C. The README's `.field:enabled` sets a ground without an ink, against its own bullet "Set the ground and the ink of a part together, or neither".
- Typed words compute to rgb(0, 0, 0) in light and rgb(255, 255, 255) in dark and Brand. They can be read, but are no role.
- Fix: add `color: var(--color-text-primary)` to that rule. Minor.

D. "Your own rules win over the file" has a gap.
- A role that a product sets on `:root` reaches the light and dark sections, but not a Brand section, which declares its own. `:root { --color-text-primary: rgb(7,8,9) }` gives rgb(7, 8, 9) in the first two and oklch(0.95 …) in Brand. README.md does not say so. Minor.

E. "A script that reads a role gets the text light-dark(…)" is false for `--color-mark-node` everywhere, and for every role in Brand: both give `oklch(…)`. The advice after it still holds. Minor.

F. .ai-docs/code/internal/css.md is out of line in two places.
- It lists what the literal alone holds, and names `only` "on a chosen dark". `only` on Brand is also held by the literal alone. The effect is real: with an imposed dark on a light system, the first bar in Brand goes from #d2d0d5 to #403e42 on #030306, about Lc 8. Faults 1, 2, 3 and 6 are missing from that list too.
- It says a bare `::selection` takes the colours of the page "in every section". In a Brand section of a light page it paints #f0edf1, not the page's #15161c, because Brand declares the roles again. The README sentence about "a section of the other theme" is right.

G. Not a fault of the code, since css.md says the page with no attribute stays free, but README.md does not say what it costs. On a light system where the browser imposes dark, such a page turns to #121319 and its first bar to #403e42, about Lc 7. "Light or dark as the system prefers" is not what happens there.

README.md SENTENCES TRIED AND FOUND TRUE
Tried in chrome-headless-shell 159.0.8154.112, on light and dark pages with sections of no theme, light, dark and Brand:
- the page draws its own ground and ink; a chosen theme wins over the system and over an imposed dark (same pixels); Brand is dark in both themes;
- a ground of your own alone: the ink still changes with the theme;
- the layer order as written; only `color-scheme` stays with the sheet;
- `--card`, `fill` and `accent-color` on `:root`; a role, or a variable that reads one, registered with `@property`;
- a link is too faint in dark (Lc 54), and so is the edge of a control (Lc 36). For the text of a disabled button I only looked at the render, and did not measure it;
- all six css rules paint as said in each section; a bare `::selection` cannot be seen in a dark section of a light page;
- `border-color` changes nothing on a checkbox, a radio button or a range (a full `border` draws a frame round a range);
- on paper: `data-theme="dark"` prints light, Brand keeps its ground, other grounds go away, `exact` keeps a mark, Brand margins are #121212 and `@page { margin: 0 }` removes them.
"Nothing goes inside a Brand section" is advice, not a claim. I did not judge it.

ADR 0035, "fails without each of the two rules", is true: both probes failed the browser test.

NOT TRIED: Firefox, Safari, a real printer, a phone that imposes dark.

TO RUN AGAIN: tmp/mut.sh applies one fault, runs the tests both ways and puts the files back. The browser scripts are tmp/b/t1.py to t6.py, for /usr/bin/python3. Renders are beside them: mutA.png (faults 3 and 5), forced.png (6), printB.png (1 and A), print.png, printbg.png, sel-light.png.
