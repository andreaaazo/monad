<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the style sheet, the fixes of its second crit, 2026-12-24: the trial

A part of `.ai-docs/reports/reviews/2026-12-24-implementation-style-sheet.md`. It holds, word for word, the brief and the reply of the mutation trial. The verdicts are in the report.

## Brief M

You run a mutation trial on a change you did not write: find a fault that the tests let pass, and a sentence of the README that is false in the browser. You change nothing in the working tree.

The project: Armorer, a design system in Go, in /home/andreaaazo/Dev/monad/.claude/worktrees/token-outputs/armorer/ (read only for you; its changes are not committed: `git -C /home/andreaaazo/Dev/monad/.claude/worktrees/token-outputs diff` shows them). Read first, there: CLAUDE.md, .ai-docs/principles.md (3, 4, 6, 10, 11 above all), the section "Tests" of .claude/skills/revisiona/checklist.md, .ai-docs/code/tokens.md and .ai-docs/code/internal/css.md (these two docs are not yet rewritten for this change: judge the code, not them), then the code: internal/css/sheet.css.tmpl, internal/css/css_test.go, tokens/generated/armorer.css, tokens/browser_test.go, tokens/sheet_test.go, tokens/testdata/browser/page.html and page.js, and README.md from "Colours in a web page" to the end of "On paper".

What the change does: with no theme chosen, `:root` takes `color-scheme: only light dark`, so a browser that imposes a dark theme does not change the page; the README gives a product rules for `.button` and `.field`, rules for forced colours, and a ground for `@page`; the browser test now reads the colours during a real print (a listener of `matchMedia("print")`, `--print-to-pdf`, the report through the console), reads the rules and the order of the layers from the README itself, and has a run in forced colours.

Your scratch, the only place where you write: /home/andreaaazo/.claude/jobs/d19e74e6/tmp/fix2/trial/ (create it; copy the armorer folder there, without .ai-docs, .claude, .codex and .agents). Never write in /tmp. Run the tests in your copy with the direct programs, never mise, task or git there:
  cd <copy>/armorer && PATH=/home/andreaaazo/.local/share/mise/installs/http-chrome-headless-shell/159.0.8154.112:$PATH TMPDIR=<your scratch>/tmp GOFLAGS=-mod=readonly GOTOOLCHAIN=local /home/andreaaazo/.local/share/mise/installs/go/1.27.5/bin/go test -count=1 ./...
After a change to the template, write the sheet again: `go run ./cmd/generate tokens generated/armorer.css > <a file of your scratch>`, then copy it over tokens/generated/armorer.css in your copy (without it, the check of the generated file fails first and hides the rest). The browser is chrome-headless-shell in that same folder; run it with --no-sandbox and a --user-data-dir in your scratch.

Do:
1. Four to six small faults, each alone, of kinds a person would make: a value changed, a condition inverted, an element left out, in the template, in the README rules, in the test page or in the Go test. Choose those most likely to pass unseen; put the file back after each. For each: the exact edit, the test that failed with its first message, or "survived".
2. The reliability of the browser test: run `go test -count=10 ./tokens` once, and say if any run fails, and how long it takes. Could the report be missing, cut or read from another moment than the print? Try, do not guess.
3. Each sentence and each rule of the README in those sections that is new or changed in the diff, taken word for word as a product would, tried in the pinned browser: on screen in light, dark and Brand, in a section inside a page of the other theme, on paper, in forced colours, and where the browser imposes dark (--blink-settings=preferredColorScheme=0|1,forceDarkModeEnabled=true; inForcedColors=true for forced colours). Which one is false, incomplete or harmful? A computed value is not a pixel: for a selection, a print or an imposed dark, look at an image.

Rules: no WebFetch, no command longer than a minute and a half, stop only what you started, never read ../assets/ or old sessions. No verdict on the change as a whole.

Reply in English: a table of the faults (number, file, edit, result), the reliability with its numbers, then the sentences of the README that fail, each with the evidence to rerun (the page, the command, what is seen), and what you tried that held.

## Reply M

I wrote nothing in the working tree. README.md and tokens/browser_test.go changed there at 00:18, while I worked: `opacity: 1` was added to `.button:disabled, .field:disabled`, with its assertion. I copied the tree again, and the survivors, the reliability run and findings A and C below were rerun on that version. Findings B, D and E concern lines that did not change.

Scratch: S = /home/andreaaazo/.claude/jobs/d19e74e6/tmp/fix2/trial (pages in S/pages, images in S/shots).
- `S/mut.sh name file old new` applies one fault to a fresh copy, regenerates the sheet when needed, runs all the tests and restores the copy.
- `S/n.sh settings url out [--pdf] [--nobg] [--js=] [--mouse=x,y,press]` drives the pinned browser over CDP. The command line of the browser always prints grounds, so `--nobg` is the only way to print as a reader does by default.

### 1. Faults

| # | File | Edit | Result |
| --- | --- | --- | --- |
| 1 | README.md | `@layer armorer, app;` → `@layer armorer app;` (comma left out, invalid CSS) | **survived** |
| 2 | README.md | `@page { background-color: var(--color-surface-page); }` → `--color-surface-raised` | **survived** |
| 3 | README.md | `a {` → `a:link {` | **survived** |
| 4 | README.md | `.button, .field`: `border: 1px solid …` → `border-top: 1px solid …` | **survived** |
| 5 | testdata/browser/page.js | the `product.textContent = "";` after `dressed` left out | **survived** |
| 6 | sheet.css.tmpl | `@media print` block moved after the contexts | failed: TestBrowserGivesTheSignedColors…/dark, "on paper, page {Context: Theme:}, section {Context:brand Theme:dark} : a native field is {Ground:rgb(255, 255, 255) Ink:rgb(0, 0, 0)}" |

**Why each one survives**
- **1:** the page puts the product's rules after the `<link>`, where they win with no order line at all. `drawBeside("", …)` in place of `asked.get("order")` survives too. The line matters only when the product's layer stands before the link. There, `armorer, app` gives `rgb(1, 2, 3)` and `armorer app` gives Void Black (S/pages/lay.html). That case is missing from the test.
- **2:** the test makes a PDF and never looks at it, and `@page` is not in a css block, so `readmeRules` skips it.
- **3:** the page has only an unvisited link. I did not see the effect on a visited one, since the browser hides it.
- **4:** only `border-top-*` is read.
- **5:** no colour changes today. It shows that the README rules are never read on paper.

**Also survived**
- `:root ::selection` → `::selection`; tokens.md and css.md already admit it.
- `print-color-adjust: exact` → `economy` in the README.
- `@media screen and (forced-colors: active)`; this one matters for finding A.

**Caught**
- `only` left out of `:root`, even with the three literals changed too: the run "light, where the browser imposes dark" fails.
- `@media print` → `@media screen`.
- `!important` off the light theme, and off Brand.
- `[data-context]` left out of the ground rule.
- `background-color: transparent` changed.
- `@layer armor, app;`.
- Each line of the forced-colours rule for disabled controls.
- `inForcedColors=false`.

### 2. Reliability

| Run | Result |
| --- | --- |
| `go test -count=10 ./tokens` | no failure, 2.9 s; 3.5 s on the later version |
| the same, pinned to one core | no failure, 16.1 s |
| `-count=40 -run Browser` | no failure, 12.6 s |
| `-count=20 -cpu 24,24 -run Browser` | no failure, 12.2 s |

That is about 600 starts of the browser with no failure.

- **Missing:** with `if (!matches)`, or on `afterprint`, no report comes out and the test fails with "gives no report while it prints".
- **Cut:** the report is about 480 KB on one line. Lines of 1, 5 and 20 MB came through whole.
- **Another moment:** read at load, or on `beforeprint`, the test fails "on paper … section dark". So it does tell a real print from the screen.
- **Not covered:** the forced-colours run ignores `Printed`.
- **Not tried:** a CI machine with more noise on stderr.

### 3. Sentences and rules of the README that fail

**A. "In forced colours", the css block: harmful on paper in Brand.** While it prints, the browser drops the forced colours but still answers `(forced-colors: active)`. The README rule then paints a black bar on Void Black, and the bar vanishes.
- Page: S/pages/fp.html, which has Brand, light and dark sections, the README rules word for word, and `print-color-adjust: exact` on the bar and the node.
- Command: `chrome-headless-shell --no-sandbox --user-data-dir=… --blink-settings=preferredColorScheme=1,inForcedColors=true --print-to-pdf=x.pdf file://S/pages/fp.html`. Image: S/shots/forcedprint.png.
- The bar is (0,0,0) on (3,3,6). Without the block it is (159,157,165).
- The node loses its violet for (0,52,159), with a black edge.
- Disabled text falls to Lc -34.8, where the role gives -61.7.
- S/pages/fplog.html logs the same while it prints: `mq:true`, ground `oklch(0.1015 …)`, bar `rgb(0, 0, 0)`.
- With `@media screen and (forced-colors: active)` the bar and the node are right again (fpscreen.html). No test tells the two forms apart.
- A forced palette with light text was not tried; blink-settings gave only the light one.

**B. "The edge of a native … progress bar takes no colour from a rule": false for a progress bar.** S/pages/progress.html and edge-*.html; images S/shots/progress.png and edges.png.
- `progress { border: 1px solid var(--color-border-control) }` does colour the edge.
- The bar then stops being native: green on grey (#808080), and `accent-color` is ignored. `border-color` or `background-color` alone also turns it green on grey.
- True for a checkbox, a radio button and a range: red borders changed nothing.

**C. `.field:disabled` on a `<select>`: already mended in your tree.** The browser gives a disabled select opacity 0.7. Before the fix its text was Lc 51.1 in light and -35.8 in dark, against 69.8 and -61.0 for a disabled input. With `opacity: 1` it is 69.8, -61.0 and -61.7 in Brand.

**D. `@page { background-color: … }` "gives them its ground": true, but incomplete.** S/pages/brand.html with `--print-to-pdf`; image S/shots/hdr.png.
- The browser prints its date, title, address and page number in black in those margins. On Void Black they cannot be seen, though `pdftotext` finds them. Without the rule they are black on #121212, no better.
- It works only with `data-context="brand"` on `<html>`. On `<body>` around the whole document, the margins stay white (brandbody.html).

**E. `.button`: incomplete.** A pressed native button changes (2686 pixels). A pressed `.button` changes 0 pixels, because its ground overrides the one of the browser. The sheet has `--color-surface-pressed` and `--color-border-control-pressed`, and the README does not mention them here. S/pages/states.html with `--mouse=50,25,press` and `--mouse=150,25,press`. For hover I saw no change on either, so nothing is shown there.

**Minor**
- "In a dark theme … the text of a disabled button [is] too faint": in light it is too faint too, Lc 31.6 against 69.8 for the role.
- `.node { border: 2px solid }` makes a 14 px node 18 px wide in forced colours and moves what follows by 4 px, unless it is `border-box` or already has its ring.

### What held, looked at in images

- **Imposed dark:** 0 pixels differ between imposed and not, on light and dark systems, with none, light, dark and Brand sections. Control: with `only` removed, 99.9% of the pixels change. On paper only the moving progress bar differs.
- **Every rule in place:** light, dark and Brand; a section inside a page of the other theme, both ways; `.field` on date, search, number, password, textarea and list selects.
- **Forced colours on screen:** bar, node, edges and GrayText are right in all four sections. A gradient ground is removed too.
- **Selection:** `:root ::selection` paints right in every section, in a field and under an imposed dark. The bullet on highlighted words and filled buttons is true; in forced colours the selection is seen on both.
- **Too faint in dark:** link Lc -54, placeholder -21, control edge -36. The edge of a range and a progress bar in light is 34, against 64 for a checkbox, so "both themes" and "a dark one" are right.
- **Paper without grounds:** the light values print, Brand keeps its ground, bars and nodes go, and `exact` brings them back. The margins of Brand are #121212 without `@page`, and with it they take the ground even with background graphics off. With `margin: 0` the second sheet starts at the edge.
- **Not testable here:** the proof before a print run, and the open list of a `<select>`.
