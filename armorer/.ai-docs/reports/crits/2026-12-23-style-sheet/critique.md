<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Critique of the crit of the style sheet, 2026-12-23

The part "Independent critique" of `.ai-docs/reports/crits/2026-12-23-style-sheet.md`: what each critic was asked and answered, word for word. "The lead" is the author of the report. The scratch folders the texts name are gone with the session; `source/` remakes the renders that count. ADRs 0033, 0034 and 0035 of this work, named here with the numbers of that day, are now 0038, 0039 and 0040.

### Brief A

You are the visual critic of a piece of design work that is built. Your definition says how you work: look at every render first, write your first look, then read.

The work is a style sheet, `tokens/generated/armorer.css`, commit `eef0b31`. It gives each colour role of a design system a custom property, light and dark, and one context, Brand, that is dark in both. It replaces a signed sheet of the same colours, `.ai-docs/reports/systems/2026-12-21-colour-foundations/source/pages/armorer.css`. No product uses it yet, and no component exists: the pages in the renders are samples made to see the sheet, not the work.

Worktree, read only: `/home/andreaaazo/Dev/monad/.claude/worktrees/token-outputs/armorer`. Paths below are from there. Scratch copy of the commit, for trials: `/home/andreaaazo/.claude/jobs/d19e74e6/tmp/crit/copy/armorer`. Write only in a new folder of your own under `/home/andreaaazo/.claude/jobs/d19e74e6/tmp/`, and use it as `TMPDIR`.

The renders, in `/home/andreaaazo/.claude/jobs/d19e74e6/tmp/crit/renders/`. Where two versions stand side by side, the signed sheet is on the left, or above, and the new one on the right, or below. A phone page is 390 px wide; "scale 2" is the same page at two pixels per pixel.

- `automatic-`, `chosen-`, `brand-`, `sections-in-light-`, `sections-in-dark-`, `misuse-`, each `-scale-1.png` and `-scale-2.png`: a sample page. Rows of `automatic`: no attribute, on a light system, then on a dark one. Of `chosen`: light chosen, then dark. Of `brand`: Brand, on a light and on a dark system. `sections`: a page with a section of the other theme and one of Brand. `misuse`: a light section inside Brand, which is not supported, then Brand beside a product's line `:root { color-scheme: light dark }`. The same pages alone, at scale 2 and 1:1 (780 × 1080 or 1360), are in `../out/shots/`.
- `native-light-`, `native-dark-`, `native-brand-`: what the browser draws by itself, with no style of a product, at scale 1 side by side; the new one alone at scale 2, in two tiles at 1:1.
- `forced-colours-page.png`, `forced-colours-sections.png`: the forced colours of the platform.
- `print-*.png`: the first half of an A4 page at 96 dpi, signed above, new below, without the grounds, as a browser prints by default, and with them.
- `width-320-new.png` (light, dark, Brand), `width-1440-light-new.png`, `width-1440-dark-new.png`.
- `signed-page-in-use-light.png`, `-dark`, `-brand`, `signed-page-roles-dark.png`: pages of the signed design, 1440 × 900, drawn with the signed sheet above and with the new one below. Their typefaces are not in the repository.

All were made in Chrome headless shell 159.0.8154.112 on Linux; the face of the sample pages is the one of the machine.

Your bar, to read after your first look, whole: `CLAUDE.md`; `.ai-docs/crit.md`, with the creative rubric, "Default design" and "Design QA of what is built"; `.ai-docs/craft.md`; `.ai-docs/agency.md`; principles 19 to 21 of `.ai-docs/principles.md`; `.ai-docs/topics/design.md` ("What is supported", "Accessibility target", "Level references", "Direction"); the brief, `.ai-docs/reports/briefs/2026-12-19-colour-language.md`; the route the user chose, B, in `.ai-docs/reports/directions/2026-12-20-colour-language.md`. The level references are images in `~/.local/share/armorer/references/`, their names in "Level references": for this work, those of "Colour in controls" and "Colour in evidence".

The rationale of the author, only after your first look: `.ai-docs/reports/reviews/2026-12-23-implementation-css-and-json-outputs.md`, and `README.md`, "Colours in a web page", which is what a product reads.

The question: find what is wrong with what people will see on a page that links this sheet, and with what it lost from the signed one. Each finding with a render and a place, and evidence anyone can rerun. Compare every pair of renders side by side, and say what got better too. A choice marked "the user decided" in a doc or an ADR is a fact, not a finding; what the user was not told about it can be one. Judge the sheet; a fault of the sample pages alone counts only if it hides something of the sheet.

A contrast is computed by APCA 0.0.98G-4g: `python3 /home/andreaaazo/.claude/jobs/d19e74e6/tmp/crit/kit/apca.py name,TEXTHEX,GROUNDHEX`.

Rules: no `WebFetch`, no long test, nothing written in the worktree, nothing read in `../assets/`, `~/.cache/armorer-research` or old sessions. Never open the page Typography of the Figma file. Stop only the programs you started.

Return the shape your definition gives, in English.

### Reply A

- **Given:** the renders, both sheets, the scratch kit and the whole bar. After my first look I also read the rationale, `README.md` and ADR 0033. **Not given:** a real product, the typefaces, any other browser, and paper. The rationale calls its own renders good ("Every text reads on its ground"); I ignored that. I saw files named `crit/diff/fix-*`, `crit/more/fix-*` and `crit/report/`, which look like the author's own trials, and did not open them.
- **Tools:** Read, Bash, WebSearch (not used), SubagentHandback. My trials are in `/home/andreaaazo/.claude/jobs/d19e74e6/tmp/critic-visual/`. `run.mjs` prints and shoots the signed and new sheets, and `run2.mjs` does the same with my fixes. Nothing was written in the worktree.
- **First look,** written before any reading:
  1. It says: one set of quiet tinted neutrals with a violet node, which follows the reader's system and now takes the browser's own controls dark with it.
  2. To whom: people who read measured results, and the developers who link one file.
  3. What makes it different: the periwinkle rule, the violet node and ink-only actions. The browser's grey fields and blue marks beside them belong to someone else.

APCA values come from `crit/kit/apca.py`. Colours were sampled from the pixels, at scale 2 on screen and at 288 dpi in print.

| # | Finding | Gravity | Kind | Seen in | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 1 | **A page in chosen dark, or in Brand, prints with unreadable native fields. The signed sheet did not do this.** By default the browser drops the page ground but keeps the fields' dark fill, and it darkens their text. An empty field becomes a black bar, and a filled value goes grey on dark grey. A4, on screen and printed, is a supported medium. The user was told only that "a chosen dark prints dark" (`design.md`, "Open points"). That is false at the browser's default setting: the paper is white, the ink pale and the fields black. `README.md` does not mention print. **Fix, tried:** in layer `armorer.theme`, `@media print { [data-theme="dark"] { color-scheme: light !important } }`; for Brand, whose values are fixed, `print-color-adjust: exact` in print. **Gives:** a dark page prints as the light theme, and Brand keeps its Void ground. **Costs:** a dark page can no longer be exported dark, and Brand uses much ink. The user should choose. | blocking (essential content, principle 21) | execution | `print-dark-no-grounds.png` and `print-brand-no-grounds.png`, lower half, "A native field, empty". My `p-dark-all.png` and `p-brand-all.png` show all controls: signed on the left, new in the middle. My `fix-all.png` shows, from the left, new dark, fixed dark and fixed Brand. | New sheet: placeholder `202020` on `3b3b3b`, Lc 0; filled value `ababab` on `3b3b3b`, −48.6; disabled value, −8.3; button, −30.8. The signed sheet prints a filled value as black on white, 106. Rerun `node run.mjs`, then `pdftoppm`. Page text prints at Lc 53 (`9c9b9d` on white) in both sheets: an older fault, cured by the same fix. | measured, in the pinned Chrome's PDF output | Another print path that drops the fields' fill too, or the user ruling that dark and Brand pages are never printed |
| 2 | **In dark and Brand, an unstyled link is under the text target and takes a violet of the browser's own.** The new link is periwinkle and the visited one lavender. They sit beside the structure rule and the node, where the brief wants "one meaning for the violet". `README.md` warns only about the empty field, so a developer will think links are safe. No role or line says what colour a link is. **Fix:** one line in `README.md`: `a { color: var(--color-text-primary) }`, underline kept. That is Lc −96, and `design.md` already keeps the underline for links only. **Costs:** a visited link no longer looks different. | important | execution, and a gap of the system | `native-dark-scale-1.png` and `native-brand-scale-1.png`, right half, first two lines; `native-dark-new-scale-2-top.png` | `9e9eff` on `121319`, Lc −54.4; visited `d0adf0`, −65.0; on Void, −55.0. Body text needs at least 75. The signed sheet was far worse: −13.4 and −7.5. Light passes, at 80.2 and 86.5. | measured | A line telling a product how to colour links, or a signed link role |
| 3 | **The user accepted one native fault, the empty text field, but the same fault is in more controls.** In dark, unchecked boxes and radios and the empty tracks of range and progress have the same weak edge. The disabled button is under the lowest floor. ADR 0033 and `README.md` name only the field, and three roles on a field do not cure these. **Fix:** make the `README.md` line cover them: "In dark, the native edge of every control and the text of a disabled button are too faint: draw checkbox, radio, range and button from the roles." Name `--color-border-control` and `--color-text-disabled`, and add these controls to the open point of `design.md`. | important | execution | `native-dark-new-scale-2-bottom.png`, rows Marks, Range, Progress and the second "Compare" | Edge `858585`: −36.5 on the page and −29.0 on its own fill; the target is 45 on each side. Disabled button `6e6e6e` on `363636`: −19.8; the floor is 30. The signed sheet had 9.0 there. The light disabled button is 31.6 in both sheets. | measured | A text the user read that names these controls |
| 4 | **Beside the roles, native controls look like another product.** The fields are pure grey, the marks and progress sky blue, and selected text royal blue. The signed design selects in reverse ink, and brief principle 5 refuses neutral grey. The roles exist, but `README.md` never says to use them here. In the good reference, `github-primer`, the dark field belongs to its page; here it does not. The signed sheet had the same gap, with white fields. **Fix:** two lines in `README.md`: `::selection { background: var(--color-surface-highlight); color: var(--color-text-inverse) }`, taken from the signed page `inuse.html:70`, and `accent-color: var(--color-action-primary)`. Not in the sheet: the user decided that it styles no control. I did not render the `accent-color` line. | minor | composition | `native-dark-scale-1.png`, right half, Marks to "Selected words"; against `signed-page-in-use-dark.png`, "Selected text is set in reverse" | Sampled: field `3b3b3b` against `surface.raised` `1e1f26`; marks `99c8ff`; selection `0337a3` | seen and measured | The user saying that native controls are meant to stay the browser's |
| 5 | **A theme inside Brand now fails halfway.** This is unsupported, and `README.md` says so. But the roles stay Brand while the browser turns light, so there are white fields and near-invisible links on Void. The signed sheet gave a whole, readable light section. **Fix, tried:** `[data-context="brand"] [data-theme] { color-scheme: only dark !important }`. The mistake then has no visible effect. | minor | execution | `misuse-scale-1.png`, top right; with links, my `misuse.png`, right half; fixed, `fix-all.png`, far right | Link `0000ee` on `030306`, Lc −14.0 | measured | none |
| 6 | **When grounds are printed, a second black frames the page.** The browser fills the margins with its own `121212`. The edge shows clearly around Brand and faintly around dark. The signed sheet left a white margin. **Fix:** for dark, finding 1 removes it. For Brand, a product that prints covers sets `@page { margin: 0 }` and pads inside; say so in `README.md`. I did not try that line. | minor | execution | `print-brand-with-grounds.png` and `print-dark-with-grounds.png`, lower halves, outer frame | Margin `121212` against page `030306` in Brand and `121319` in dark | measured | A print path that leaves the margins white |

**What got better,** side by side with the signed sheet:
- With no attribute on a dark system, the page is now readable. The signed one put pale text on white (`automatic-scale-1.png`, lower left against lower right).
- With no attribute on a light system, the page has its paper ground, so the raised panel separates (same image, top).
- Fields, scrollbars, marks and menus no longer glare white in dark (`native-dark-scale-1.png`; `signed-page-roles-dark.png`, scrollbars).
- Default links in dark went from Lc −13 to −54.
- An automatic page on a dark system prints as light, with readable text (`print-automatic-on-dark-no-grounds.png`). In both sheets, inverse text on a filled button prints pale once its fill is dropped.

**Character to keep:** paper one step under white; ink for every word and action; the periwinkle rule for structure only; one violet node; Void Black for Brand. My fixes touch none of these on screen. The print fix gives up a dark sheet of paper, and the link fix gives up the visited colour.

**Runner-up:** the signed blocks with `color-scheme` added.
- **For it:** its values are plain colours, so a script reads a colour and not `light-dark(…)`. A part of a product that sets its own `color-scheme` keeps its roles and its ground together. A browser without `light-dark()` still gets every colour.
- **Against it:** ADR 0033 records that a card set at `:root` falls to Lc 0 in a nested section, and that the dark values are written three times. It would also have findings 1 to 4, because they come from `color-scheme: dark`, not from `light-dark()`.
- The choice holds.

**Right as it is:**
- **No role colour moved.** Across the signed pages `inuse`, `data`, `node` and `brand`, signed and new differ by at most 4 levels of 255 per channel. `roles` in light is identical; in dark and Brand it differs across the frame, and by eye only the scrollbars change.
- **Chosen themes hold:** light on a dark system and dark on a light one both draw right.
- **Brand holds,** on both systems and beside a product's `:root { color-scheme: light dark }`.
- **Sections** of the other theme and of Brand draw their own ground, ink and controls in both pages.
- **The `README.md` answer for the field works:** placeholder and edge are clearly stronger, on screen and in print. The role edge measures −49.1 on the page and −47.8 on the raised ground.
- **Focus** on a native field stays clear in light, dark and Brand.
- **Forced colours** look the same with both sheets. The missing bars and button edge there belong to the sample page.
- **320, 390 and 1440 px, scales 1 and 2:** I saw no fault of the sheet.

**Not seen:** the first frame before the sheet loads on a dark system, other engines, real paper, and the project's own typefaces.

### Brief B

You are the critic of the system behind a piece of design work that is built. You did not make it.

The work is a style sheet, `tokens/generated/armorer.css`, commit `eef0b31`. It gives each colour role of a design system a custom property, light and dark, and one context, Brand, that is dark in both. It replaces a signed sheet of the same colours, `.ai-docs/reports/systems/2026-12-21-colour-foundations/source/pages/armorer.css`. No product uses it yet, and no component exists: the pages in the renders are samples made to see the sheet, not the work.

Worktree, read only: `/home/andreaaazo/Dev/monad/.claude/worktrees/token-outputs/armorer`. Paths below are from there. Scratch copy of the commit, for trials: `/home/andreaaazo/.claude/jobs/d19e74e6/tmp/crit/copy/armorer`. Write only in a new folder of your own under `/home/andreaaazo/.claude/jobs/d19e74e6/tmp/`, and use it as `TMPDIR`.

The renders, in `/home/andreaaazo/.claude/jobs/d19e74e6/tmp/crit/renders/`. Where two versions stand side by side, the signed sheet is on the left, or above, and the new one on the right, or below. A phone page is 390 px wide; "scale 2" is the same page at two pixels per pixel.

- `automatic-`, `chosen-`, `brand-`, `sections-in-light-`, `sections-in-dark-`, `misuse-`, each `-scale-1.png` and `-scale-2.png`: a sample page. Rows of `automatic`: no attribute, on a light system, then on a dark one. Of `chosen`: light chosen, then dark. Of `brand`: Brand, on a light and on a dark system. `sections`: a page with a section of the other theme and one of Brand. `misuse`: a light section inside Brand, which is not supported, then Brand beside a product's line `:root { color-scheme: light dark }`. The same pages alone, at scale 2 and 1:1 (780 × 1080 or 1360), are in `../out/shots/`.
- `native-light-`, `native-dark-`, `native-brand-`: what the browser draws by itself, with no style of a product, at scale 1 side by side; the new one alone at scale 2, in two tiles at 1:1.
- `forced-colours-page.png`, `forced-colours-sections.png`: the forced colours of the platform.
- `print-*.png`: the first half of an A4 page at 96 dpi, signed above, new below, without the grounds, as a browser prints by default, and with them.
- `width-320-new.png` (light, dark, Brand), `width-1440-light-new.png`, `width-1440-dark-new.png`.
- `signed-page-in-use-light.png`, `-dark`, `-brand`, `signed-page-roles-dark.png`: pages of the signed design, 1440 × 900, drawn with the signed sheet above and with the new one below. Their typefaces are not in the repository.

All were made in Chrome headless shell 159.0.8154.112 on Linux; the face of the sample pages is the one of the machine.

Your bar, whole: `CLAUDE.md`; the system rubric and "Design QA of what is built" of `.ai-docs/crit.md`; `.ai-docs/principles.md`; `.claude/skills/revisiona/checklist.md`, above all "Design system", "What is seen" and "Tests"; "What is supported" and "Accessibility target" of `.ai-docs/topics/design.md`; ADRs 0006, 0007, 0010, 0018, 0025, 0033 and 0034 in `.ai-docs/decisions/`.

How to read the work: `git -C /home/andreaaazo/Dev/monad/.claude/worktrees/token-outputs show eef0b31 --stat`, then the sheet, `internal/css/`, `tokens/sheet_test.go`, `tokens/browser_test.go`, `tokens/testdata/browser/`, `README.md`, `CHANGELOG.md`, `.ai-docs/code/internal/css.md`, `.ai-docs/code/tokens.md`. Look at the renders before you open the rationale of the author: `.ai-docs/reports/reviews/2026-12-23-implementation-css-and-json-outputs.md`.

The question: find what is wrong. Judge each row of the system rubric (fidelity, completeness, generativity, accessibility, behaviour, words) with its proof: PASS, FAIL, NOT SEEN with what would show it, or NOT APPLICABLE. For the fidelity of the docs, read what `README.md` and `.ai-docs/code/internal/css.md` promise to a product, then find where a page does otherwise, in the pinned browser. Each finding with evidence anyone can rerun. A choice marked "the user decided" is a fact, not a finding; what the user was not told about it can be one.

Tools: the unit tests, in the scratch copy: `cd /home/andreaaazo/.claude/jobs/d19e74e6/tmp/crit/copy/armorer && MISE_TRUSTED_CONFIG_PATHS=/home/andreaaazo/.claude/jobs/d19e74e6/tmp/crit/copy mise exec -- go test ./...`. The browser: `mise which chrome-headless-shell` in the worktree; it needs `--no-sandbox` and a `--user-data-dir` of its own; `--dump-dom`, `--screenshot` and `--blink-settings=preferredColorScheme=0` (dark) or `=1` (light) work with a page on disk. A contrast, by APCA 0.0.98G-4g: `python3 /home/andreaaazo/.claude/jobs/d19e74e6/tmp/crit/kit/apca.py name,TEXTHEX,GROUNDHEX`.

Rules: no `WebFetch`, no long test, nothing written in the worktree, nothing read in `../assets/`, `~/.cache/armorer-research` or old sessions. Stop only the programs you started.

Return, in English, the most serious first: a first line with what you were given and what you were not; your tools; a table `# | Finding | Gravity | Kind | Seen in | Evidence | Sure | Refuted by`, with the gravities of `.ai-docs/crit.md` (blocking, important, minor, preference); the system rubric; then what you tried to break and could not, one line each. Under 1,200 words.

### Reply B

- Given: commit `eef0b31`, the signed sheet, the renders, the bar and a scratch copy. Not given: a product, a component, another browser, or the typefaces. I saw the renders before the author's report, but after the sheet and the README. I opened 17 renders. I did not open `chosen-`, `sections-in-dark-`, `print-automatic-…-with-grounds`, `print-brand-no-grounds`, `width-1440-`, two of the signed pages, or most scale 2 images.
- Tools: Read, Bash, WebSearch (unused), SubagentHandback. My trials are in `/home/andreaaazo/.claude/jobs/d19e74e6/tmp/critic-sys/`, called `T` below. Browser: the pinned 159.0.8154.112.

| # | Finding | Gravity | Kind | Seen in | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 1 | **A reader who chose light gets the whole dark theme when the browser imposes dark.** Brand has `only`; `[data-theme="light"]` does not. `README.md` says the choice "wins over the preference of the system", and ADR 0025 puts it first. `internal/css.md` explains `only` for this very case and does not say light lacks it. Fix: `color-scheme: only light !important`, with a browser test under forced dark. | important | execution | `T/fd.png`, row 2: signed left, new right. The signed sheet also turns dark there, so this is not a regression. | `T/fl.html` with `--blink-settings=preferredColorScheme=1,forceDarkModeEnabled=true`: scheme `light`, ground `oklch(0.19 0.0118 277.88)`, pixel #121319. With `only light` (`T/fix.css`): #F3F1F4, on both systems. | reproduced with the Blink setting; that a reader meets it through a browser's automatic dark is inferred | the same page staying #F3F1F4 without `only`, or the user accepting that the browser may win |
| 2 | **"Your own rules win over the file" is false for a product that uses cascade layers.** If its layers are declared before the link, the sheet wins over its ground, ink and role overrides, with no warning. The README gives the layers as the reason the product wins, so it misleads exactly those authors. The browser test tries only a rule outside layers. Fix: say that rules outside layers win, and that a product's layers must be declared after `armorer.theme, armorer.context`; test both orders. | important | execution (docs) | no render | `T/lay-before.html`: `@layer app { section { background-color: rgb(1,2,3) } }`, then the link: the section computes `oklch(0.19 …)`, and the root keeps its ground, ink and `--color-text-primary`. `T/lay-after.html`: `rgb(1, 2, 3)`. | reproduced | `lay-before.html` giving `rgb(1, 2, 3)` |
| 3 | **A chosen dark page, printed as browsers do by default, has an unreadable native field: a regression.** The browser drops the page's ground but keeps the field's dark fill, and darkens its text. The signed sheet printed this field readable. The open point in `topics/design.md` says only that "a chosen dark prints dark"; neither it nor the README names this. Fix: decide print now, for example the light scheme in `@media print` for `data-theme="dark"`; or write this consequence in the open point and the README. | important | execution | `print-dark-no-grounds.png`, "A native field, empty", above and below | Pixels of the lower field: ground #3B3B3B, darkest text #202020, Lc 0.0 by `apca.py`. | verified on the render; a filled field not tried | the same print with readable field text, or a record that the user was told |
| 4 | **The README names two faint native parts in dark; there are more, and one is content.** An unvisited link is #9E9EFF, Lc 54 on the dark page, under the 60 that the ADR gives for the placeholder from the roles. A disabled button's text is Lc 20. An unchecked box's edge is Lc 36 outside and 29 inside, against the target of 45. The link is also a blue-violet, where the route sets "every word" in ink and the brief gives violet one meaning. The sheet has no link role, and the README does not say which role a link takes. Fix: name the role of a link (`--color-text-primary`, underlined) and extend the list, or say that every native part needs roles. | important | execution (docs), with a gap of the system | `native-dark-scale-1.png`, right: first line, "Marks", second "Compare"; `native-dark-new-scale-2-bottom.png` | `apca.py l,9e9eff,121319 d,6e6e6e,363636 e,858585,121319 i,858585,3b3b3b` gives −54.4, −19.8, −36.5, −29.0. The link colour is computed in `T/probe.html`. The signed sheet's dark link was worse, Lc 13. | reproduced; no ARC lookup by size and weight was run | a doc that already gives links a role, or a record that the user accepted these parts as well as the field |
| 5 | **A dark or Brand PDF with grounds gets a third dark around the sheet.** The margins take the browser's #121212, not `surface.page`. Around Brand it shows as a grey frame on Void Black, and A4 PDF is a supported medium. The signed sheet left the margins white, so it was framed too. Fix: decide it with finding 3. | minor | execution | `print-brand-with-grounds.png`, below; faint in `print-dark-with-grounds.png` | Pixels (18,18,18) in the margin, (3,3,6) on the page. Again with `--print-to-pdf`: `T/pr.png`. | reproduced | a print whose margin equals the page |
| 6 | **"Set on `:root` it follows a theme" fails for a product's own variable registered with `@property`.** It freezes at the light colour. The README forbids registering "a role" only. Inherited properties set on `:root` from a role freeze too: `fill` stays #15161C in a dark section, dark on dark. Fix: one sentence covering both. | minor | execution (docs) | no render | `T/probe.html`: in the dark section `--mine` gives #F3F1F4, unregistered `--card` gives #121319, and `fill` computes #15161C. | reproduced | the same page giving #121319 for `--mine` |
| 7 | **A product that sets only its ground gets light ink on it on a dark system.** `body { background-color: white }` is a common line, and with the sheet linked its text disappears. The README says the product's rules win, not that ground and ink go together. Fix: "set both, or neither". | minor | execution (docs) | no render | `T/own.html` on a dark system: ground `rgb(255, 255, 255)`, paragraph `oklch(0.95 …)`. | reproduced | README text that already says it |

**System rubric**

| Criterion | Judgement | Proof |
| --- | --- | --- |
| Fidelity | **FAIL**, on the docs and the imposed scheme | Values: PASS. The browser test compares 30 roles in 123 combinations on each system, and passes here. The roles and in-use pages I opened show no visible difference in their roles. Promises: findings 1, 2, 4 and 6. |
| Completeness | **FAIL** for the sheet | Themes, Brand, sections and forced colours are present. Print (3, 5) and an imposed scheme (1) have no decided form. Component states: NOT APPLICABLE. |
| Generativity | **FAIL**, narrowly | A page with one link needs a rule the system does not give (4). The other samples are made from the roles alone. |
| Accessibility | **FAIL** | Findings 3 and 4. The empty native field is also under target, which the user decided. No unit test computes contrast from the tokens yet: a declared open point. |
| Behaviour | **NOT SEEN** | Native focus shows in the renders. Keyboard order, 200% text and the longest content need a component or a real page. Motion: NOT APPLICABLE. |
| Words | **PASS** on clarity, except the sentences in 2, 4 and 6 | Read whole. `/copy-scrive`'s rules were not in my bar, so voice is NOT SEEN. |

- Runner-up: the signed blocks with `color-scheme` added. Their colours do not depend on the used scheme, so an imposed scheme or a part's own `color-scheme` cannot swap the roles. They still lose on a variable set at `:root`, and the dark values are written three times. `only light` removes most of that advantage.

**Tried and could not break**

- Unit tests in the scratch copy: all six packages pass.
- No attribute on a dark system: readable now, where the signed page left light text on white.
- Brand under forced dark: keeps #030306.
- Brand beside `:root { color-scheme: light dark }`: holds, native field included.
- A light section inside Brand, unsupported: its text stays readable; only its native field turns light.
- An unlayered product ground on a themed section: wins, as promised.
- An unregistered variable on `:root`: follows a dark section, and gives the dark page in Brand, as the README says.
- Default print with no choice made, on a dark system: prints in light ink roles, better than the signed sheet.
- Forced colours: signed and new look the same, and all text reads. The bars and the button's edge vanish in both, because the sample page does not draw them; the sheet is not the cause.
- 320 px in light, dark and Brand: nothing clipped.
- The documented Lc 21 and 36 of the empty field: reproduced, −21.4 and −36.5.

### Verdicts

The number of the report is in brackets.

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| A1 (1) | Accepted | The lead's own render and pixels: `#202020` on `#3b3b3b`, Lc 0; a filled field 48.6, a disabled one 8.3; signed 103, 106 and 82. The fix was made again, on the sample page and on every native control: `paper-dark.png`, `paper-dark-controls.png`, `paper-brand.png`. The gravity is A's: principle 21 fails, and paper is supported | bar: `.claude/skills/revisiona/checklist.md`, "What is seen", the line on every control, paper and an imposed dark, added in this run; its case waits for the fix |
| A2 (3) | Accepted | `#9e9eff` on `#121319`, Lc 54.4; visited 65.0; signed 13.4 and 7.5; the fix, 96.0, in `controls-dark-scale-2.png` | bar: the same line |
| A3 (4) | Accepted | `#858585`: 36.5 on the page, 29.0 on its fill; `#6e6e6e` on `#363636`, 19.8 | bar: the same line. "Contrast of text and of the parts of controls, per theme" already asked the measure, and the implementation measured one control |
| A4 (6) | Accepted, minor | `#99c8ff` and `#0337a3` read from the pixels; `accent-color`, which A did not render, was rendered: it takes the ink of the action in light, dark and Brand | |
| A5 | Rejected, minor | ADR 0018, Decision: "nothing nests inside a Brand section", and its risk names a markup check with the first product; `README.md`: "Nothing goes inside a Brand section: no theme, and no other context". The rule proposed makes the mistake invisible, which principle 11 refuses. B tried the same case: "its text stays readable" | |
| A6 (7) | Accepted, minor | Margin `#121212`, page `#030306`; white with the signed sheet. `@page { margin: 0 }`, which A did not try, was tried: the black reaches the edge, `paper-brand.png`, below right | |
| B1 (2) | Accepted | New pages of the lead: a chosen light gives `oklch(0.19 …)` with the setting on, `oklch(0.96 …)` with `only light`, on both systems. The render shows more: the first bar is `#403e42` on `#1e1f26`, Lc 0. The setting of the browser and the protocol (`Emulation.setAutoDarkModeOverride`) agree | bar: the same line |
| B2 (5) | Accepted | New pages of the lead: a layer declared before the link loses the ground and `--color-text-primary`; after it, `rgb(1, 2, 3)` and `rgb(9,9,9)` | work: a sentence of `README.md` said more than the test showed; the test tries only a rule outside layers |
| B3 (1) | Accepted | As A1 | bar: the same line |
| B4 (3, 4) | Accepted | As A2 and A3 | bar: the same line |
| B5 (7) | Accepted, minor | As A6 | |
| B6 (8) | Accepted, minor | New page of the lead: registered `oklch(0.96 …)`, plain `oklch(0.19 …)`, `fill` `oklch(0.2 …)` in a dark section | |
| B7 (9) | Accepted, minor | New page of the lead: ground `rgb(255, 255, 255)`, text `oklch(0.95 …)` | |

### Rebuttal

None: the one rejected finding is minor.
