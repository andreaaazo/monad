<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the rules of the README, 2026-12-24: the trial

A part of `.ai-docs/reports/reviews/2026-12-24-implementation-readme-rules.md`. It holds, word for word, the brief and the reply of the mutation trial; only the level of its headings changed. The verdicts are in the report.

## Brief M

You run a mutation trial on a change you did not write: find a fault that the tests let pass, and a sentence of the README that is false in the browser. You change nothing in the working tree.

The project: Armorer, a design system in Go, in /home/andreaaazo/Dev/monad/.claude/worktrees/token-outputs/armorer/ (read only for you; the changes are not committed: `git -C /home/andreaaazo/Dev/monad/.claude/worktrees/token-outputs diff -- armorer/README.md armorer/CHANGELOG.md armorer/tokens` shows them). Read first, there: CLAUDE.md, .ai-docs/principles.md, README.md (from "Colours in a web page" to "On paper"), tokens/browser_test.go, tokens/sheet_test.go, tokens/testdata/browser/page.html and page.js, and "The tests" of .ai-docs/code/tokens.md, which still describes the tests before this change.

What the change does: a link inherits the colour of the words around it; a new class `.filled` has a rest, a hover and a press; a disabled control resets its whole edge; in forced colours highlighted words take the selection of the system on the screen, and native controls get their accent back on paper; the README says that Brand writes every role but one, and that the ring of focus stays the one of the browser. The browser test now reads all this, the ring of focus and the underline included, and starts the browser with two variables of its environment changed.

Your scratch, the only place where you write: /home/andreaaazo/.claude/jobs/d19e74e6/tmp/fix3/trial/ (create it; copy the armorer folder there, without .ai-docs, .claude, .codex and .agents). Never write in /tmp. Run the tests in your copy with the direct programs, never mise, task or git there:
  cd <copy>/armorer && PATH=/home/andreaaazo/.local/share/mise/installs/http-chrome-headless-shell/159.0.8154.112:$PATH TMPDIR=<your scratch>/tmp GOFLAGS=-mod=readonly GOTOOLCHAIN=local /home/andreaaazo/.local/share/mise/installs/go/1.27.5/bin/go test -count=1 ./tokens
The browser is chrome-headless-shell in that folder. Run it on pages of yours with --no-sandbox, a --user-data-dir of your scratch, --screenshot=FILE, --window-size=W,H or --print-to-pdf=FILE, and --blink-settings=preferredColorScheme=0 for dark or 1 for light, forceDarkModeEnabled=true, inForcedColors=true. Node is /home/andreaaazo/.local/share/mise/installs/node/26.15.0/bin/node, when you need a real press or a forced pseudo-state through the DevTools protocol.

Do:
1. Four to six small faults, each alone, of kinds a person would make: a value changed, a condition inverted, an element left out, in the README rules, in the test page or in the Go test. Choose those most likely to pass unseen; put the file back after each. For each: the exact edit, and the test that failed or "survived".
2. The reliability of the browser test: run it 15 times under load (several copies at once, never more than 24 browsers together), and say if any run fails, with its message. The ring of focus depends on when the page gets the focus: could it be read too early, or from another moment than the print?
3. Each sentence and each rule of the README in those sections that is new or changed in the diff, taken word for word as a product would, tried in the pinned browser: on the screen in light, dark and Brand, in a section inside a page of the other theme, on paper with and without grounds, in forced colours, and where the browser imposes a dark theme. Look at the images. Report each sentence that is false or misleading, and each combination of rules that leaves something unreadable.

Rules: no WebFetch, no command longer than a minute and a half, run independent parts at the same time, stop only what you started, never read ../assets/ or old sessions. No verdict on the change as a whole.

Reply in English: a table of the faults (number, file, edit, result), the reliability with its numbers, then the sentences of the README that fail, each with the evidence to rerun (the page, the command, what is seen), and what you tried that held.

## Reply M

Mutation trial done, with no verdict on the whole. I wrote only in my scratch, `S=/home/andreaaazo/.claude/jobs/d19e74e6/tmp/fix3/trial`. At the end README.md, CHANGELOG.md and tokens/ in the worktree were still identical to the copy I tested.

**Main results**
- **A false README sentence:** the ring of focus on `.filled` cannot be seen in light, dark or Brand.
- **A hole in the test:** the rings are read only while the browser prints. A rule that removes the ring on the screen passes every test.
- **Reliability:** no run failed.

### 1. Faults
Each fault was alone, in a fresh copy (`$S/faults/<letter>/`, output in `out.txt`).

| # | File | Edit | Result |
|---|---|---|---|
| B | README, `@media screen and (forced-colors: active)` | added `.button, .field { outline: none; }` | **survived**. On the screen in forced colours, buttons and fields lose the ring (`out/B.png`, below; computed outline `3px none`) |
| B2 | README | added `@media screen { :focus { outline: none; } }` | **survived** (same cause) |
| Q | README | added `[data-context="brand"] :focus { outline: none; }` | **survived**. Rings are read only with no attribute on the section |
| E | README | added `a:hover { text-decoration: none; }` | **survived**. No hovered link is read |
| E2 | README, `a` | added `text-decoration-color: transparent;` | **survived**. Only `text-decoration-line` is read |
| K | README, `a` | added `outline-offset: -4px;` | **survived**. `outline` does not include the offset |
| C | page.js | `rules.textContent = ""` moved after `nativeRings = focus()` | **survived**. The ring comparison then compares a thing with itself: with C, `.button:focus { outline: 1px solid var(--color-border-structure) }` passes; without C it fails, with 15 messages |
| J | README, `.filled` | added `border: 0;` | **survived**. The edge of an enabled filled button is not read |
| A | README | `@media print and (forced-colors…)` changed to `@media (forced-colors…)` | **survived**, and looks harmless: on the screen the browser already paints its own accent |
| N | browser_test.go | the two environment variables removed | **survived** on this machine |
| D | README, `.filled:hover` | added `color: var(--color-text-primary)` | failed, both browser tests, but only through `.filled.pressed` (the colour of the hover itself is not read) |
| F | README, forced `.highlight` | `color: HighlightText` removed | failed, ForcedColors |
| G | README, disabled | `border: 1px dashed …` changed to `border-style: dashed` | failed, both browser tests |
| H | README | `but for --color-mark-node` changed to `--color-mark-ring` | failed, TestBrandWritesEveryRoleButTheOne… |
| I | README | `.filled:active` changed to `.filled:focus` | failed, both browser tests |
| M | README | `screen and` removed | failed, ForcedColors (192 messages) |
| P | README, print block | `input,` removed | failed, ForcedColors |

I also tried two weaker ones, L (the ring comparison in Go made vacuous) and T (`forced-color-adjust: none` on the highlight). Both survived.

To rerun: `. $S/env.sh; export S; cd $S; /usr/bin/python3 -I fault2.py B Q E`. Use `/usr/bin/python3`: the plain `python3` is a mise shim that changes PATH. It broke one batch, so I reran every fault without it. The table is from that rerun.

### 2. Reliability
- **Test runs:** 40 runs of the package, 4 at once (up to 20 browsers of mine), at a load average of 47 to 72 on 24 threads. **40 passed, 0 failed.** Other sessions had about 18 browsers open at the start, so the machine's total may have passed 24.
- **When the page gets the focus:** a probe (`pages/focus.html`) ran 120 times, 12 at once.

| Moment | Ring present |
|---|---|
| while the page's script runs | 81 of 120; in the other 39 `hasFocus()` is false and the outline is `none` |
| at `load` | 120 of 120 |
| at the print, where the test reads | 120 of 120 |

- **Too early?** Not where it is read now. Moved to the script's own run, it would fail about one time in three. After `load` a reading on the screen is reliable too.
- **From another moment?** Yes, and this is the hole. At the print the ring is always `1px auto rgb(16, 16, 16)`. On the screen it is `rgb(238, 238, 238)` in dark and `rgba(0, 65, 198, 0.8)` in forced colours. So all five runs read the same light ring of paper, never one a reader sees.

### 3. README sentences that fail

**3.1 False: "The ring of focus stays the one of the browser … it shows a reader who uses the keyboard where they are."**
- On `.button.filled` the ring has the colour of the fill, with no gap. The focused button only loses its grey edge and gets round corners.
- With real Tab presses, comparing focused and unfocused, these pixels change by at least 3:1:

| Ground | `.filled` | `.button` |
|---|---|---|
| dark, Brand | 7 | 143 |
| light | 110 | 260 |

- A native button without these rules shows a clear ring, so `.filled` is what hides it. In forced colours the ring is visible.
- It also goes against the description of `color.focus.ring` in `tokens/theme/light.tokens.json`: "a 2 px ring of ink with a 2 px gap of the surface … never against the fill of the control".
- `checkRings` cannot see this, because the computed outline is identical.
- To rerun: `chrome-headless-shell --no-sandbox --user-data-dir=$S/prof/x --blink-settings=preferredColorScheme=1 --window-size=200,60 --screenshot=$S/out/x.png file://$S/pages/ff-dark.html` (also `ff-light`, `ff-brand`). Of three buttons, the middle one has the focus.
- `out/z3.png` shows it all. Rows: native, `.button`, `.filled`, `.filled` with `outline-offset: 2px`. Columns: light, dark, Brand. In the last row the ring can be made out, but the grey edge fills the gap.

**3.2 False in forced colours, harmless: "A link takes the colour of the words around it … nothing else says that it is one."**
- On plain words the browser forces its own link colour: words `rgb(0, 0, 0)`, link `rgb(0, 0, 238)`, a visited link purple; yellow in the dark palette. It is readable.
- On a highlight the sentence holds.
- See `out/s-none-forced.png` and `out/c-forceddark.png`.

**3.3 A gap, not a false sentence: `.filled` in forced colours.**
- At rest it looks the same as `.button`, so nothing marks the primary action. The README's list of what to give back does not name it.
- Same two images.

**3.4 A detail of "the light words that stood on one print pale".**
- True (about #aaa on white). The underline of a link in those words also disappears.
- With `print-color-adjust: exact`, as the README asks, both are right.
- See `out/n-none-1.png` against `out/n-none-exact-1.png`.

### What held
All pages use the README's rules word for word (`$S/gen.mjs`), and I looked at the images.
- **Screen:** light, dark and Brand, in the page and in sections of the other theme. Links, visited links, links on a highlight, fields, disabled controls and native controls are all readable.
- **Imposed dark:** no visible change from the same page without it (188 to 382 pixels differ, probably the moving progress bar).
- **Real mouse hover and press:** `.filled` takes its two roles. A disabled filled or plain button does not change, even while it matches `:active`. Links keep their colour and underline.
- **Brand and `:root`:** with every role set on `:root`, only `--color-mark-node` of 30 reaches a Brand section. All 30 reach a section with a theme.
- **Forced colours, light and dark palettes:** highlight, links on it, bar, node and the grey of disabled controls are readable.
- **Paper, with and without grounds:** dark prints as light, Brand keeps its ground, and `.filled` keeps its fill. The `@page` rule fills the margins of a Brand page.
- **Paper in forced colours:** the `accent-color: auto` rule is needed. Without it a checked box disappears on Brand (light palette) and on the page (dark palette); with it both are seen.
- **Selection:** it cannot be seen on a highlight or on a filled button at rest, as written. In forced colours it can.
- **Layers:** all the rules inside `@layer app`, after `@layer armorer, app;`, look the same.

Not tried: other browsers, a real Windows high-contrast theme, a real printer.
