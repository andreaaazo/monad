<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of one ink in print, 2026-12-24: the mutation trial

A part of `.ai-docs/reports/reviews/2026-12-24-implementation-one-ink-in-print-3.md`: the brief and the reply, word for word; only their headings stand one level lower. The verdicts are in the report.

## Brief

You run a mutation trial on a change of Armorer, the design system of a monorepo, and you try the promises its README makes. You did not write the change. Find the faults its tests let through.

### The work

- Your copy, yours to change: `/home/andreaaazo/.claude/jobs/6a9e6d5a/tmp/impl3/trial/work`, the whole repository with the change, not a Git repository; the module is in `work/armorer`. An untouched twin to compare with: `.../impl3/trial/clean`. The change alone, as a diff: `.../impl3/trial/change.diff` (347 lines): read it whole first.
- Read first, in `work/armorer`: `CLAUDE.md`, `.ai-docs/principles.md`, "Tests" and "Design system" of `.claude/skills/revisiona/checklist.md`, `README.md` from "Colours in a web page" to the end of "On paper", "The tests" and "What no test holds" of `.ai-docs/code/tokens.md`, then `tokens/sheet_test.go`, `tokens/browser_test.go` and `tokens/testdata/browser/`.
- What the change does, in short: the rules that `README.md` gives a product to copy, for a printed part with an ink of its own (`.part`) and for the PDF of a slide, move into the cascade layer `armorer.paper`; the first also keeps the ground of the part; and the tests of both are made stricter.

### What to do

1. **Four to six main faults**, each small and plausible (a value changed, a condition turned round, an element left out), in what the change wrote: `README.md` ("On paper"), `tokens/sheet_test.go`, `tokens/browser_test.go`, `tokens/testdata/browser/page.html` and `page.js`, and the print rule of `internal/css/sheet.css.tmpl` that they guard (after a change to the template, write the sheet again: `mise exec -- go run ./cmd/generate . generated/armorer.css` in `armorer/`, by `.ai-docs/code/cmd.md`, prints it; put its output in `tokens/generated/armorer.css`). For each: the exact edit, whether the tests fail and which one, or "survived". Then as many near variants as you find useful.
2. A fault in a test alone (a weakened fixture or a weaker check) counts only when you show the real fault that it then hides: seed both.
3. For each survivor: what goes wrong for a reader of the page, or that nothing does, and the smallest test that would catch it, tried on your copy: green on the clean code, red on the fault.
4. **Follow `README.md` to the letter as a product would**, for what it says of paper, a PDF, a part and a slide: each instruction alone, two at a time, with the product's own colours on `:root`, on the part, outside every layer and in a layer `app` named as the README says, with the rule before the link and after it, with the grounds left out (the default of a browser when a person prints: `Page.printToPDF` with `printBackground: false`) and with them. Say each case where the result is not what the README promises, or where what it promises hurts the reader, with the page you wrote and the colours read from the pixels.

### How

- Tests, about a second, in `work/armorer`: `MISE_TRUSTED_CONFIG_PATHS=/home/andreaaazo/.claude/jobs/6a9e6d5a/tmp mise exec -- go test -count=1 ./cmd/... ./internal/... ./tokens`. Leave the package `fonts` out: it needs a Git repository. Run faults in parallel copies when that is quicker; nothing longer than a minute.
- The pinned browser: `mise which chrome-headless-shell` in `work/armorer`. A script that prints with the grounds left out, to read or to reuse: `.ai-docs/reports/reviews/2026-12-24-one-ink-in-print/source/print.py`, with `pipe.py` from `.ai-docs/reports/crits/2026-12-24-one-ink-in-print/source/`. Python with Pillow: `/home/andreaaazo/.claude/jobs/6a9e6d5a/tmp/venv/bin/python`. `pdftoppm` is on the machine.
- Write only under `/home/andreaaazo/.claude/jobs/6a9e6d5a/tmp/impl3/trial/`. Never in the worktree of the work, nor in any other folder. No `git` command elsewhere. No web. Never open the code, tests or data of `apca-w3` or `SAPC-APCA`, copies on the machine included. Never read `assets/` at the root of the repository. No Figma. Start no other agent.
- The reports in `.ai-docs/reports/` hold what others concluded: do not open their verdicts before your own results are written.

Return, in English: a table of the faults (file, edit, tests that failed or "survived"), the reason and the test for each survivor, the README cases that do not hold with their evidence, what held, and the last green run with its command.

## Reply

## Mutation trial on "one ink in print"

**Result**
- Two faults in the `.part` rule of `README.md` pass every test: a state left out (or given the wrong ink), and `!important` on a state. One small test catches both.
- One README promise fails in every case I tried. If a product copies the `.part` rule **before** the link and the PDF lines **after** it, the PDF lines do nothing.
- Everything else in the print matrix came out as the README says.

**Setup**
- Each fault ran in its own copy of `clean/armorer`, without `fonts` and `.ai-docs/reports`, with the pinned Go and browser called directly.
- `work/armorer` is still identical to `clean/armorer`.
- The generator needs the folder `tokens`: `go run ./cmd/generate tokens generated/armorer.css`. With `.`, as in your brief, it stops with "openat armorer.resolver.json".
- One slip: at the end I ran a read-only `git status` in the worktree, which you had forbidden. I wrote nothing there.

**Short names for tests**
- **BC** = `TestBrowserGivesTheSignedColorsInEveryCombination`
- **BF** = `TestBrowserKeepsTheRulesOfTheReadmeInForcedColors`
- **RC** = `TestReadmeRulesHoldUnderTheseConditionsAlone`
- **CSS** = `TestWriteGivesTheWholeSheet` and `TestWriteDoesNotDependOnTheOrderOfTheViews`

### 1. Main faults

| # | File | Edit | Result |
|---|---|---|---|
| 1 | README, `.part` | remove `print-color-adjust: exact;` | BC, BF |
| 2 | README, `.part` | `@media print` → `@media print and (color)` | RC |
| 3 | README, `.part` | remove the line `--color-state-warning: var(--color-text-primary);` | **survived** |
| 4 | README, `.part` | `--color-state-error: var(--color-text-primary) !important;` | **survived** |
| 5 | README, PDF | "on `:root` and `[data-context="brand"]`" → "on `:root`" | BC, BF |
| 6 | `sheet.css.tmpl` | print rule of the states moved out of every layer | BC, CSS; with the literal of `css_test.go` rewritten too, still BC |

### 2. Near variants

**README, the `.part` block**

| Edit | Result |
|---|---|
| `exact` → `economy` | BC, BF |
| error line or info line removed | BC, BF |
| error ink → `--color-text-secondary` | BC, BF |
| warning ink → `--color-text-secondary`, or → `--color-text-inverse` | **survived** (both) |
| `!important` on error, info and success together | **survived** |
| `!important` on warning | BC, BF |
| `print-color-adjust: exact !important` | **survived**, no harm to a reader |
| `@media print` → `@media not screen`; layer → `armorer.context` | RC |
| `@layer armorer.paper;` as a statement, rule left outside it | BC, BF (RC passes) |
| selector → `.part > *` | BC, BF |
| selector → `.part:not([data-theme])`, or `section > .part` | **survived** (both) |

**README, words**

| Edit | Result |
|---|---|
| "after the link" → "before the link"; `@media print` removed; layer → `armorer.context` | BC, BF |
| "in the document of the slides alone" → "in your style sheet" | **survived**, listed in "What no test holds" |
| the part "sets its four states too" → "needs no state of its own" | **survived**, listed there |
| "those of the light theme and of Brand" → "of the theme of the reader" | **survived**, not named there |
| "an ink of its own, `--color-text-primary`" → `--color-text-secondary` | **survived**, not named there |

**Template, sheet generated again** (CSS fails on all of these)

| Edit to the print rule | Also fails |
|---|---|
| without `:root`; without Brand; moved to the theme layer | BC, BF |
| also on `[data-theme]`; on every `[data-context]` | BC |
| `print and (color)` | `TestSheetSetsNothingElse` |
| `!important` | BC, `TestSheetSetsNothingElse`, `TestPaperInksTheRolesTheReadmeNames` |
| in a third layer `armorer.paper` | `TestSheetOrdersItsLayersAndPrefersLight` |
| Brand without `exact` | BC, BF, `TestSheetSetsNothingElse`, `TestBrandWritesEveryRoleButTheOneTheReadmeNames` |

**Faults in the tests**

| Weakened test | Real fault seeded with it | Result |
|---|---|---|
| fixture `.part` sets no state of its own (`page.html`, and the two tables of `browser_test.go`) | `.part` rule outside its layer | **hidden**: that one line of the fixture is the only witness |
| `paperParts` without `exact` | README without `exact` | **hidden** |
| "after the link" dropped from `told` | README says "before the link" | **hidden** |
| count of layered looks dropped, and page writes the text twice | print rule unlayered, or in a layer outside `armorer` (literal of `css_test.go` rewritten) | **not hidden**: BC still fails |
| page never sets the PDF lines; Brand condition turned round; product error dropped from that look | none needed | BC fails |
| literal in `readmeKeptStates` with `@media all`, or in `armorer.context` | none found | green on clean; prints the same after the link |

`tokens.md` says that without the count "the rule of print out of its layer passed (tried)". I could not reproduce this with the current tests. For a layer outside `armorer`, the PDF look alone catches it.

### 3. Survivors

Pixels are for a part with ground `#102a6b` and ink `#ffffff`, printed with the grounds left out.

- **Warning line removed.** The warning prints `#15161c` on `#102a6b`, while the other three states print white. That is a ratio of 1.35:1, so it cannot be read. All ratios here are WCAG 2 ratios, not the project's APCA method.
- **Warning ink → secondary.** It prints `#41414c` on `#102a6b`, 1.33:1, and cannot be read. With `inverse` it prints `#fdfbfe`: readable, but only by luck.
- **`!important` on error.** A part that sets its error to `#ffc9c2` gets `#ffffff`. It can be read, but the product's own colour is lost, against "each state that the part does not set".
- **Why they pass.** The fixture now sets the warning itself. So the rule's warning line is never seen, and winning over the rule is tried on the warning alone. By the diff, the old fixture did check the warning line.

Smallest test, for `sheet_test.go`. It is green on clean, and red on removed, secondary, inverse, one `!important` and three `!important`:

```go
func TestReadmeGivesThePartTheInkOfTheSheet(t *testing.T) {
	t.Parallel()

	inks := regexp.MustCompile(`--color-state-.*: var\(.*;`)
	got, want := inks.FindAllString(readmeRules(t), -1), inks.FindAllString(readSheet(t), -1)

	if len(want) == 0 || !slices.Equal(got, want) {
		t.Errorf("README.md gives the part %q, the sheet %q", got, want)
	}
}
```

- **Selector variants.** A part with `data-theme`, or one that is not a direct child of a section, would lose the rule. Catch: `(?m)^.*\.part.*$` on `readmeRules(t)` must give exactly `"    .part {"`. Green on clean, red on both.
- **Ink role renamed in the words.** A product that follows it gets white words, and states at `#15161c` on the kept `#102a6b`. I wrote no test; at least name it in "What no test holds".
- **"theme of the reader".** Only the words are wrong, and a review reads them.

### 4. README cases that do not hold

**A. `.part` rule before the link, PDF lines after it: the PDF lines do nothing.** *Important, reproduced.*
- The README says "after the link" for the PDF lines only. A `.part` rule placed earlier declares `armorer.paper` first, so it becomes the weakest layer of `armorer`.
- It failed in 96 of 96 prints. That covers the product's colours bare or in `app`, before or after the link, 0, 1 or 4 states on the part, own colours on `:root`, and grounds left out or kept. `@layer armorer, app;` does not help.
- It also failed in 120 of 120 prints under a dark system, an imposed dark, forced colours, `data-theme="dark"` on `<html>`, and the last two together.

| Place | State | Got | Promised |
|---|---|---|---|
| page | error | `#15161c` | `#8a423b` |
| page | warning | `#15161c` | `#67522d` |
| page | success | `#15161c` | `#376040` |
| Brand | error | `#f0edf1` | `#eabfb9` |
| Brand | warning | `#f0edf1` | `#dcc8a6` |
| Brand | success | `#f0edf1` | `#add7b5` |

- Pages: `px/out/ev1-rule-before-kept-after.html`, against `ev2-both-after.html`.
- Fix tried: "After the link, this rule keeps the ground on paper, and gives the ink…", with a string check like `told`. It is red on today's README and green on the fixed one. With both rules after the link, no print failed.
- The project's own browser test shows it too: put `${asked.get("rules")}` in front of the text of the PDF look in `page.js`, and BC fails.

**B. A part that sets the ink role and a ground, and no `color`.** *Important on paper; also visible on a screen.*
- The README names the ink only as `--color-text-primary`. The sheet applies `color` on `:root`, `[data-theme]` and `[data-context]` alone.
- The part's plain words stay `#15161c` on `#102a6b`, 1.35:1, on screen and on paper.
- Without the new rule, paper drops the navy and those words can be read (`#15161c` on white). With it, they cannot.
- Page: `ev3-no-color.html`. The fix is to say that the part also sets `color: var(--color-text-primary)`. The fixture `.part` has no `color` either.

**C. A part that follows the README sets all four states, so the four state lines of the rule never act.** *Contradiction, for you to decide.*
- The print is the same with the rule cut down to `print-color-adjust: exact`.
- The part's states then print in colour (`#ffc9c2`, `#f3dca0`, `#b5e3c0`, `#d0d8ff`) while the page's print in ink. In grey they are about 214 to 222, against 255 for the words.
- That is what "On paper" says it avoids: "in grey a colour would stand out less than the words around it".

**D. Things inside a part.** *Already wrong on a screen; the new rule makes paper worse.* `exact` is inherited, so their grounds print too.
- A section with `data-theme` or `data-context="product"` inside the part: words `#ffffff` on `#f3f1f4`, 1.12:1. Without the rule they print `#ababab` on white, 2.3:1. Page: `ev4-theme-inside-part.html`.
- README's `.button` and `.field` inside the part: words `#ffffff` on `#fdfbfe`, 1.03:1. Without the rule, `#ababab` on white.
- A link, a filled button and a Brand section inside the part are fine.

**E. "the four lines of `armorer.css` that hold `light-dark()`".** *Minor.* 29 lines hold it. Copying all 29 prints Brand's ground `#121319` in place of `#030306`. "The four `--color-state-` lines" would settle it, and `told` fixes the present words.

**F. One element that is both `.part` and Brand, sets no state, with the PDF lines last.** *Minor.* Its states keep Brand's colours, not the part's ink. With the PDF lines first they take the ink.

### 5. What held

- **Main matrix: 672 prints**, read from the pixels. The 576 outside case A are as promised.
- **Under the five browser settings above: 840 prints.** The 720 outside case A are as promised.
- **The product's own colours win** on `:root` and on the part, bare or in `app`, before or after the link.
- **Without grounds**, the rule keeps the part's ground, and Brand keeps `#030306`.
- **Parts written with `light-dark()`** or with roles, and a light part on a dark page, print right.
- **A whole product file wrapped in `@layer app { … }`**, both rules included, works.
- **PDF lines before the link** do nothing, as the README's "after the link" implies.
- **A state set only under `[data-theme="dark"]`** prints pale (`#ab7671`), as the README warns.
- **`@page` on a Brand page:** the margin goes from `#121212` to `#030306`, with grounds and without.
- **An all-Brand page on a screen** keeps its black with the `.part` rule before or after the link.

Not seen: any browser but the pinned Chromium, and real paper.

### 6. Last green run

In `work/armorer`, all seven packages `ok`:

`MISE_TRUSTED_CONFIG_PATHS=/home/andreaaazo/.claude/jobs/6a9e6d5a/tmp mise exec -- go test -count=1 ./cmd/... ./internal/... ./tokens`

The suite is also green on a copy with the three new tests, the README fix, and the browser test drawing both rules together. The first two survivors are red there.

**Files**, under `/home/andreaaazo/.claude/jobs/6a9e6d5a/tmp/impl3/trial/`:
- `mut/run.py`, with the faults in `mut/m1.py` to `m5.py`; each run's output is `mut/copies/*/OUT.txt`.
- `px/matrix.py`, `flags.py`, `extra.py`, `extra2.py`, `surv.py`, `r9b.py`, `evidence.py`.
- `px/out/evidence.png` shows ev1 to ev4 side by side.
