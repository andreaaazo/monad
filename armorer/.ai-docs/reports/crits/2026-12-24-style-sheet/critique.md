<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Critique of the crit of the style sheet, 2026-12-24

The part "Independent critique" of `.ai-docs/reports/crits/2026-12-24-style-sheet.md`: what each critic was asked and answered, word for word; only the headings of the replies stand two levels lower. "The lead" is the author of the report. The scratch folders the texts name are gone with the session; `source/` remakes the renders that count. ADRs 0033, 0034 and 0035 of this work, named here with the numbers of that day, are now 0038, 0039 and 0040.

### Brief A

You judge the fixes that answer the first crit of a web style sheet of colour roles (Armorer, a design system). This is a second crit: judge only the ten findings of the first one and their fixes, before and after, and what those fixes themselves worsen. You did not make the work.

Look first, with Read, before you open any other file. The renders are in /home/andreaaazo/.claude/jobs/d19e74e6/tmp/crit2/pack/renders/, all made in Chromium 159, headless, by a script, from the committed files. The face is the one of the machine: the type has no token yet, and is not judged.

- controls-light-page-scale-1.png: 780 x 1092, two columns of a page 390 px wide, scale 1. Left the browser alone, right with the rules that README.md gives a product. From above: a light page, a dark section in it, a Brand section in it. controls-light-page-scale-2.png is the same at scale factor 2.
- controls-dark-page-scale-1.png and -2.png: the same two columns, a dark page with a light section in it.
- imposed-dark.png: 1560 x 540, scale 1, four pages 390 px wide where the browser imposes a dark theme by itself. Light chosen on a dark system, before and after; dark chosen on a light system, before and after.
- paper-dark.png: 2385 x 560, a print to PDF without grounds, at 96 dpi, the first 560 px of an A4 page. Dark chosen: before; after; after, with one more rule of README.md.
- paper-brand.png: the same for a Brand page: before; after; after, with one more rule of README.md.
- paper-controls.png: 2385 x 760, the same print, a dark page with a Brand section: before; after; after, with the rules of README.md.
- state-focus.png: as controls-light-page, every control with the focus drawn at once. state-select-all.png: as controls-light-page, everything selected. state-select-field.png: the text of a field selected, in light, dark and Brand, with the rules. state-forced.png: forced colours, dark then light palette, without and with the rules. state-paper-with-grounds.png: a chosen dark printed with grounds, with the sample page and with the controls.

Write your first look. Then read the bar, in /home/andreaaazo/Dev/monad/.claude/worktrees/token-outputs/armorer/: CLAUDE.md, .ai-docs/crit.md, .ai-docs/craft.md, .ai-docs/agency.md, .ai-docs/principles.md (19 to 21 above all), .ai-docs/topics/design.md, .ai-docs/topics/colour.md, the signed brief .ai-docs/reports/briefs/2026-12-19-colour-language.md, the chosen route .ai-docs/reports/directions/2026-12-20-colour-language.md, the level references that "Level references" of .ai-docs/topics/design.md names, and the decisions .ai-docs/decisions/0025-*.md, 0033-*.md, 0035-*.md and 0036-*.md. "The user decided" stands: name the better practice, and do not count it as a defect.

Then the first crit, .ai-docs/reports/crits/2026-12-23-style-sheet.md: read its "Findings" (its renders are in /home/andreaaazo/.claude/jobs/d19e74e6/tmp/crit2/pack/first-crit/). Then README.md, from "Colours in a web page" to the end of "On paper". Last, the rationale of the author: .ai-docs/reports/reviews/2026-12-23-implementation-style-sheet.md; ignore any verdict in it.

The question: find what is wrong. For each of the ten findings: fixed, fixed in part, or not, at a precise place of a render. Then what the fixes worsened, and what they cost the character of the work. Give the creative rubric of .ai-docs/crit.md, one judgment per criterion, at a precise place, and say where the work stands against the level references. Each finding with its gravity by "Gravity and the verdict", its kind, the render and the place, evidence anyone can rerun, the concrete fix, and how the fix will be seen.

You may measure and render more. Contrast: APCA, by craft.md. The browser is the path written in /home/andreaaazo/.claude/jobs/d19e74e6/tmp/crit2/browser (use --no-sandbox and a --user-data-dir in your folder); the pages that made the renders are the source/ folders beside the two implementation reports of 2026-12-23 in .ai-docs/reports/reviews/; the sheet is tokens/generated/armorer.css. Write only in /home/andreaaazo/.claude/jobs/d19e74e6/tmp/crit2/va/, never in /tmp and never in the repository. No WebFetch, no command longer than a minute, stop only what you started. Never read ../assets/. Reply in the shape your instructions give.

### Reply A

**Given:**
- All the renders in `pack/renders/`, the first crit's renders, the bar, the brief, the route and the four ADRs.
- The first crit, `README.md` and the rationale, opened after my first look.
- Of the level references, I looked at the four for controls and evidence: bootstrap, primer, atlassian-states, datawrapper.

**Not given:** the Figma file live, a real printer, any browser but the pinned one.

**Ignored:** the rationale marks all ten points "done". I did not use that.

**Limit:** the dark section of `controls-light-page` is the same view as the page of `controls-dark-page`, so I cite either.

**Tools:** Read, Bash, WebSearch (not used), SubagentHandback.

**First look**, written before any other file was opened:
1. It says: the browser's blue is not ours. Every native control now speaks one ink, and a chosen theme holds on paper and under an imposed dark.
2. To whom: developers building Monad pages, and through them people who read measurements and fill fields.
3. What makes it different: a monochrome set of controls where the only chroma is one violet dot and three muted status words. The untouched disabled field and the buttons still look like the browser's.

My scratch is `/home/andreaaazo/.claude/jobs/d19e74e6/tmp/crit2/va/`. To rerun, from that folder: `node run.mjs <armorer worktree>` and `python3 apca.py TEXT:GROUND`. The script reproduces the two known pairs, 63.06 and −68.54.

#### New findings

| # | Finding | Gravity | Kind | Seen in | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 1 | **The cure for the grey frame of a Brand page breaks every sheet after the first.** `README.md` says `@page { margin: 0 }` "and the page then needs a padding of its own". That padding is drawn once, at the start and end of the page, not on each sheet. From sheet 2 the text starts at the paper's edge, where most printers cannot print. `paper-brand.png` shows only the first 560 px of sheet 1, so it hides this. **Fix:** keep the margins and colour them: `@page { background-color: var(--color-surface-page); }`. It needs no padding and no zero margin. **How it will be seen:** a Brand page of three sheets printed without grounds, with sheet 2 shown. **Cost to the character:** none. Void Black fills the sheet, and the type keeps its margins. | important | execution | `paper-brand.png`, right column. Mine: `va/edge.png` (above: the README rule; below: the fix) and `va/longall.png` (row 2: the README rule; row 5: the fix) | 59 paragraphs, body padding 24 px, `printBackground: false`. On sheet 2 at 96 dpi the first ink is at y = 6 px (1.6 mm), measured with `magick z2.png -colorspace gray -threshold 40% -format "%@" info:`. With the fix it is at y = 44 px. The margin and the inside are both `#030306`; without any rule the margin is `#121212`. I tried the fix with `margin: 10mm` in the same rule. `box-decoration-break: clone` on the body also works (row 3), but it needs the zero margin. | measured | A second sheet printed by the README rule with its top margin intact |
| 2 | **The fix of the field leaves the disabled one behind, and in dark the disabled field is now the loudest.** The enabled field becomes a quiet violet-black box with square corners. The disabled one stays a filled slab of pure grey with round corners. Before, the two matched. The eye goes first to the control that cannot be used. A field that becomes disabled also grows by 2 px and moves what is below it. The disabled button keeps a filled grey too. The signed foundations say "a disabled control is dashed with no fill". **Fix:** in the block of `README.md`, add `.field { border: 1px solid var(--color-border-control); }`, then `.field:disabled { border-style: dashed; background-color: transparent; color: var(--color-text-disabled); }`, and give `button:disabled` `border: 1px dashed var(--color-border-control); background-color: transparent;` beside its colour. This also answers the first crit's worry that a disabled field with the enabled edge looks enabled: the dashes and the missing fill separate them. **How it will be seen:** `controls-*` again, and `state-forced.png`, since I did not try the fix under forced colours. **Cost to the character:** none. It brings back a form the route already signed. | important | composition | `controls-dark-page-scale-2.png`, right column, Filled against Disabled, and the second Compare. Mine: `va/dis.png` (columns: browser alone, README, fix) | Ground `#3B3B3B` against `#1E1F26` for the enabled field. Heights 32 px enabled and 34 px disabled; both were 34 before. With the fix both are 32. Text of the disabled field Lc −48 in the browser's `#AAAAAA`, while the disabled button beside it takes the role: two greys for one state. Rule: `.ai-docs/reports/systems/2026-12-21-colour-foundations.md`, line 85. | measured | A signed decision that a disabled field keeps the browser's form |
| 3 | **`README.md` says the faint edges are a matter of dark, and leaves out two controls.** In light the empty part of a range and of a progress bar is also under the target of Lc 45, so the end of the scale is hard to see. A progress bar is not named at all, though the first crit named it. In dark the enabled native button has no edge: its fill is Lc −24 on the page. **Fix:** replace the last bullet with "The edge of a native checkbox, radio button, range or progress bar takes no colour from a rule. Draw your own with `--color-border-control`: a range and a progress bar in both themes, a checkbox and a radio button in a dark one. A native button has no edge in dark: give it one with the same role." Add the light tracks to the open point of `design.md`. **How it will be seen:** in the words, and later in the render of each component. **Cost:** none. | important | execution | `controls-light-page-scale-2.png`, right column, Range and Progress, right half of each track. `controls-dark-page-scale-2.png`, first Compare | Light track edge `#B2B2B2`: Lc 33.6 on the page `#F3F1F4`, 32.1 on its own fill `#EFEFEF`. Dark edge `#858585`: −36.5 on the page. Button `#6B6B6B`: −24.5 on `#121319`. The role edge in dark: −49.1. The dark checkbox, radio and track are already open points; the light tracks and the button are not. | measured | A ruling that an empty track is not a graphical object under the target |
| 4 | **Where the browser imposes dark on a page with no attribute, on a light system, the new rules do worse than the browser alone.** The edge of a field almost goes, and selected words turn white on mid grey. The page being free is the user's decision (ADR 0025) and is not counted. The added loss is not written anywhere. **Fix:** add both values to the open point in `.ai-docs/code/internal/css.md`, and one line in `README.md`: a page that must keep these colours under an imposed dark sets `data-theme` from the preference of the system. **How it will be seen:** `imposed-dark.png` with a third pair, no attribute, with the controls. **Cost:** a script in the product. | minor | execution | Mine: `va/auto.png`, first and second columns | Field edge `#4E4C50` on `#121319`: Lc −12, where the browser's own `#858585` gives −36. Selection: −67 on `#8D8B8E`, from −92 on `#1D4BAB`. On a dark system nothing is lost (columns 3 and 4). | measured | The same page keeping its edge at 45 |

#### The ten findings of the first crit

| # | State | Place, and what it cost |
| --- | --- | --- |
| 1 | **Fixed** | `paper-dark.png` and `paper-controls.png`, middle columns: the slabs are gone and every word is ink. In Brand the native empty field stays faint until it takes the roles, as ADR 0035 accepts. Cost: the filled button's label goes from ink to pale grey ("Compare the runs", `paper-dark.png`, middle), cured only by the advice of 10. |
| 2 | **Fixed** | `imposed-dark.png`, columns 2 and 4: light stays light and the first bar is back in both. Column 4 also gives the primary button its pale fill back. |
| 3 | **Fixed** | Right columns of `controls-*`: ink and underline in all three grounds. The lost look of a visited link is the user's decision (ADR 0036). |
| 4 | **Fixed in part** | The placeholder, the enabled field's edge and the disabled button's text are cured. Native marks are only advised, and the words are incomplete (new finding 3). The disabled field got worse beside its neighbour (new finding 2). |
| 5 | **Fixed, by words** | `@layer armorer, app;` ahead of the link is right and short. Nothing to see in a render; I read the text and did not rerun the test. |
| 6 | **Fixed** | Marks, Range, Progress and Selected in the right columns, in each section. `:root ::selection` is better than the rule the first crit gave: `state-select-all.png` shows it right in light, dark and Brand. |
| 7 | **Fixed in part** | On one sheet the frame is gone (`paper-brand.png`, right). From the second sheet the cure is worse than the frame (new finding 1). |
| 8 | **Fixed, by words** | Three bullets cover a variable, an inherited property and `@property`. Not visible in a render; not rerun. |
| 9 | **Fixed, by words** | One bullet, and the field rule now follows it by setting its ink. Not rerun. |
| 10 | **Fixed, by advice** | `paper-dark.png`, right: node, bars and button are back. The sheet alone still prints an empty ring and no bars (middle), so each component must carry the rule. |

#### Creative rubric

| Criterion | Judgment, at a place |
| --- | --- |
| Idea | Holds, and is clearer. With the blue gone, the node is the one bright chroma beside the title (`imposed-dark.png`, column 4), and it now survives on paper (`paper-dark.png`, right). |
| Distinctiveness | Better, not whole. Links, ticks and selection are Monad's; the grey buttons and the disabled slab are any browser's (`controls-dark-page-scale-2.png`, bottom row). |
| Specificity | The sample page passes the swap test by the node, the blue rule and the violet greys. The controls page alone does not: ink on tinted grey, with no node or rule in it. |
| Fit | Holds: calm and exact, for people who read measures (`controls-light-page-scale-1.png`, right). |
| Simplicity | Holds in the sheet: three small changes and no new role. `README.md` now carries many warnings, each earned. |
| Coherence | Fails in one place: square and round corners, violet grey and pure grey, side by side in Filled and Disabled (new finding 2). |
| Craft | Holds on screen at 1 and 2 for what the roles draw. Fails on the second sheet of a Brand print (new finding 1). |

**Against the level references**
- **Controls:** above `bootstrap-buttons-variants`, which gives a hue to each meaning. The enabled field reaches `github-primer`, whose dark field belongs to its page. The disabled field, the unchecked marks and the native button stay behind it. `atlassian-color-states` is not reached: selected and focused share one ink here, told apart by shape only, and no hover or pressed state was shown.
- **Evidence:** with a theme chosen, the bars are back at the level of the grey bars `datawrapper-colors` marks "better". There is no highlight and no direct label, so not above it.
- **Brand composition:** not judged; the excellent reference is missing and no cover was made.

This is correct and careful work, and still ordinary where the browser draws. The first real component would raise it: a field and a button with every state drawn from the roles.

**Character:** paper one step under white; ink for every word and action; Flux Blue for structure alone; one violet node; Void Black for Brand, to the edge of the sheet. The fixes cost none of this on screen. They give up the look of a visited link and a dark PDF of a dark page, both the user's decisions. My fixes touch none of it, and the second brings back the signed dashed form.

**Runner-up:** put the native rules in an optional layer or a second file of Armorer, instead of a block to copy from `README.md`. Its strongest case is what these renders show: every good right-hand column depends on a paste, and the sheet alone gives the left one, with links at Lc 54 in dark. A file would be tested and would improve for every product at once. The user chose words for the link (ADR 0036) and no styled control in the sheet (ADR 0033), so this is named as the better practice and not counted.

**Right as it is** (tried and not broken):
- Focus stays clear on every control in the three grounds, with a gap between ring and ink on a checked box and radio (`state-focus.png`).
- Text selected in a focused field reads in light, dark and Brand (`state-select-field.png`).
- Forced colours: the rules override no colour of the platform, in either palette (`state-forced.png`).
- A Brand section inside a chosen dark page prints black, while the page around it prints in light (`paper-controls.png`).
- A chosen dark printed with grounds gives the light page, whole (`state-paper-with-grounds.png`).
- With the rules and no attribute, on a dark system with an imposed dark, nothing is lost (`va/auto.png`, column 4).
- Disabled button text: Lc −55 in dark and 63 in light, over the floor of 30.

### Brief B

You judge the change that answers the first crit of a web style sheet of colour roles (Armorer, a design system written in Go). This is a second crit: judge only the ten findings of the first one, the diff that answers them, and what that diff itself breaks. You did not make the work. The question: find what is wrong. Each finding with evidence anyone can rerun.

What you get:
- The diff, whole: /home/andreaaazo/.claude/jobs/d19e74e6/tmp/crit2/pack/change.diff (commit c212c34 to 99c55f1, without the reports).
- A copy of the project at 99c55f1, where you may write: /home/andreaaazo/.claude/jobs/d19e74e6/tmp/crit2/vb/armorer. Its Go commands run by /home/andreaaazo/.claude/jobs/d19e74e6/tmp/crit2/vb/run, for example "run test -count=1 ./..." (a second), or "run run ./cmd/generate tokens generated/armorer.css" to write the sheet from its template. The project before the change is in /home/andreaaazo/.claude/jobs/d19e74e6/tmp/crit2/before/armorer, read only.
- The renders, in /home/andreaaazo/.claude/jobs/d19e74e6/tmp/crit2/pack/renders/: controls-* (left the browser alone, right with the rules of README.md; 390 px pages at scale 1 and 2), imposed-dark (light chosen before and after, dark chosen before and after, where the browser imposes dark), paper-* (a print without grounds: before, after, after with a rule of README.md), state-* (focus, forced colours, selection, a print with grounds). Look at them with Read before you read the words that explain them.
- The browser of the tests: the path written in /home/andreaaazo/.claude/jobs/d19e74e6/tmp/crit2/browser (--no-sandbox, and a --user-data-dir in your folder). A dark theme imposed: --blink-settings=preferredColorScheme=1,forceDarkModeEnabled=true for a light system, 0 in place of 1 for a dark one.

Read, in the copy: CLAUDE.md, .ai-docs/principles.md, .ai-docs/crit.md ("The system rubric", "Design QA of what is built", "Gravity and the verdict"), .claude/skills/revisiona/checklist.md, .ai-docs/topics/design.md, .ai-docs/decisions/0025-*.md, 0033-*.md, 0034-*.md, 0035-*.md and 0036-*.md, then "Findings" of .ai-docs/reports/crits/2026-12-23-style-sheet.md. Read the doc of each path before its code: .ai-docs/code/internal/css.md and .ai-docs/code/tokens.md; write what they say the change does, then find where the code does otherwise. Last, the rationale of the author: .ai-docs/reports/reviews/2026-12-23-implementation-style-sheet.md; ignore any verdict in it. "The user decided" stands: name the better practice, and do not count it as a defect.

Answer:
1. For each of the ten findings: fixed, fixed in part, or not, with the proof you ran.
2. The system rubric of .ai-docs/crit.md, each row PASS, FAIL, NOT SEEN or NOT APPLICABLE, with its proof.
3. Each sentence and each rule of README.md, from "Colours in a web page" to the end of "On paper", in the browser: which one is false, incomplete or harmful for a product that follows it word for word, in light, dark, Brand and nested sections, on screen, on paper, in forced colours, and under an imposed dark.
4. The tests: which condition of the change no test holds, and whether a test asserts the wrong thing.
5. The docs and the decisions: where they no longer say what the code does.
Each finding with its gravity by "Gravity and the verdict", its file and line or its render and place, the evidence, the fix, and how the fix will be seen.

Rules: write only in /home/andreaaazo/.claude/jobs/d19e74e6/tmp/crit2/vb/, never in /tmp and never in the repository. No WebFetch, no command longer than a minute, stop only what you started. Never run mise, git or task. Never read ../assets/. Reply in the shape your instructions give.

### Reply B

- Given: the diff c212c34..99c55f1, a writable copy at 99c55f1, the project before the change, the renders, the docs, the ADRs and the first crit. Not given: a real printer, Firefox or Safari, a phone, the Figma file. I looked at the renders (scale 1 only, not the two at scale 2) before the author's rationale, and ignored any verdict in it.
- Tools: Read, Bash, WebSearch, SubagentHandback. WebSearch was not used, so where I cite an ADR or a doc I read it in the copy, and I checked no W3C text.
- One slip: my first probes, `node -v` and `python3 -c`, resolved to mise shims, which you had ruled out. After that I used only direct binaries: Node 26.15.0 and `/usr/bin/python3`. I wrote only in `/home/andreaaazo/.claude/jobs/d19e74e6/tmp/crit2/vb/`.
- Verdict by "Gravity and the verdict": **ready with fixes**. No blocking finding. Findings 1 to 5 are important, and each has a fix.

My scripts are `vb/a.mjs` and `vb/b.mjs`, run with the direct Node. Their pages and images are in `vb/t/`. The mutated copy is `vb/mut`, run by `vb/runm`.

#### Findings

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **The advice for a Brand page on paper puts text on the edge of the sheet from page 2 on.** `README.md`, "On paper", third bullet: `@page { margin: 0 }` plus "a padding of its own". Padding on the body applies once, not on each page. The text then starts and ends flush with the paper, where most printers cannot print. `@page` also takes the margins from every light page and section in the same document. **Fix:** `@page { background-color: var(--color-surface-page); }`, with the margins kept. It removes the grey frame on every page, also with grounds switched off. Say that it is for a document that is Brand as a whole. ADR 0035, "Consequences", repeats the harmful advice. **Seen by:** a Brand print of two pages or more in `paper-brand.png`; today's image has one page, so it hides this | important, execution (new in this diff) | `vb/t/p3.pdf`, pages 2 and 3 (the README's rule, 70 lines, `printBackground: false`): "Line 31" and "Line 64" touch the top edge. `vb/t/v1.pdf` (the fix): `(3,3,6)` in the corner and in the middle of pages 1 and 2, margins kept | reproduced | a multi-page Brand print by the README's rule that keeps a margin at each page break |
| 2 | **The test "on paper" asserts the wrong thing for a page with no attribute on a dark system.** `onPaper` in `tokens/browser_test.go` changes the theme only when one was chosen, so it demands dark. The browser prints that page light, as `css.md` says. The script only turns `@media print` to `all`; it never prints. So the claim "the browser prints it in light by itself" has no test, and the wrong expectation blocks a correct rule. `.ai-docs/code/tokens.md`, "117 of them again on paper", hides it. **Fix:** expect light on paper wherever nothing is chosen, and read the values during a real print. A `matchMedia('print')` change listener sees them. If that costs too much, leave those cases out and name them under "What no test holds". **Seen by:** the test passing with a light rule for `:root` in print, and failing if the browser stops printing light | important, execution | Real print, `preferredColorScheme=0`, no attribute: ground `oklch(0.96 0.0053 313.27)`, which is light (last line of `b.mjs`). Mutation: `:root { color-scheme: light }` added inside `@media print` fails only the "dark" case: "on paper, page {Context: Theme:} … is oklch(0.2 …), want oklch(0.95 …)" | reproduced | a real print of that page in dark |
| 3 | **A page with no attribute still loses its strongest bar under an imposed dark, on a light system, and the reason written for it is not in the ADR.** `css.md` says "by design", and the review says "the user chose a page that stays free (ADR 0025)". ADR 0025 says only: the choice, then the preference of the system, then light. Here the system prefers light and the page is dark, so its order is broken. The filled button vanishes too. The test makes this the expected result (`unchosen: "dark"`). `README.md` says the page is "light or dark as the system prefers", with no exception. **Fix:** ask the user, with this evidence. The option nobody compared is `color-scheme: light dark only` on `:root`, one word. If the user keeps today's form, say so in `README.md` and correct the reason. **Seen by:** a column with no attribute in `imposed-dark.png` | important, execution (older than the diff; the diff documents it and pins it in a test) | `vb/t/m1.png`. Second panel, today: bar `#403e42` on `#1e1f26`, Lc 0; button fill on the page, Lc 0. Fourth panel, with `only`: page `#f3f1f4`, bar `#4a4954`. A dark system is unharmed in both forms | reproduced | a decision of the user that a page with no attribute must follow an imposed dark. If you accept the open point as a valid reason, by the rule this no longer stands |
| 4 | **"These rules give them the roles" is not true of all the controls it names.** In dark: a disabled `<input type="submit">` is not reached by `button:disabled`. The edge of an enabled `<select>` stays faint, and an enabled native button shows its fill only faintly. The last bullet names the checkbox, radio button and range, and leaves out the select, the progress bar and the button. The old text also said that the placeholder is faint; the new introduction drops it. **Fix:** `:is(button, input):disabled` for the text, limited to button types; let `.field` name a select too, or say to draw it; add select, progress and button to the last bullet; put the placeholder back. **Seen by:** a select and a disabled submit added to `controls-*` | important, execution | `vb/t/c.png`, `a.mjs`. Disabled submit: `rgba(255,255,255,0.3)` on `#363636`, Lc 21.6, floor 30. Select edge `#858585` on the page: Lc 36.5, target 45. Enabled button fill `#6b6b6b` on the page: Lc 24.5 | reproduced | those controls at target with the README's rules alone |
| 5 | **In forced colours, bars and marks drawn as a ground disappear, and `README.md` warns only about paper.** ADR 0018 decided: "the node drawn with an edge, rules and bars in `CanvasText`". A product that follows the README loses its chart and its node. **Fix:** a short "In forced colours" section: give a bar `background-color: CanvasText` under `@media (forced-colors: active)`, and give the node a real `border`, not a shadow. **Seen by:** the sample page with bars and node in `state-forced.png`, which today shows only controls | important, execution (a gap the diff did not make) | `vb/t/v2c.png`: a bar in `data-series-1` and a node with a `box-shadow` ring, forced colours active. Only the letter "x" is left | reproduced | a line of the README that covers it |
| 6 | **A field changes size when it is disabled.** The 1 px border is on `.field:enabled` alone, so a disabled field takes back the browser's 2 px. What follows it moves by 2 px. **Fix:** put `border-width: 1px; border-style: solid` on `.field`, and only the colours on `:enabled`. **Seen by:** equal heights in `controls-*` | minor, execution (new) | `a.mjs`: enabled 203×19, disabled 205×21. Visible in `controls-dark-page-scale-1.png`, right column, Filled against Disabled | reproduced | equal boxes |
| 7 | **`.field:enabled` beats a product's one-class error state.** Its specificity is two classes, so `.err { border-color: red }` loses without a word, though the README says "Your own rules win". **Fix:** `.field:where(:enabled)`. **Seen by:** a field with an error class in the trial page | minor, execution (new) | `b.mjs`, v3: the border stays `oklch(0.6 0.0141 296.73)` with `.err { border-color: rgb(255,0,0) }` declared after it | reproduced | the red border drawn |
| 8 | **A selection over highlighted text or a filled button cannot be seen.** Both use the same two colours as the selection. **Fix:** one sentence in the README, or accept it and write it as an open point | minor, composition | `vb/t/s.png`, "chosen row words"; `vb/t/m5.png`, "Compare" with a theme chosen | reproduced | a visible difference there |
| 9 | **The rules of the README can regress with every test green.** I put `::selection` for `:root ::selection`, `@layer app, armorer;` for the right order, and `.field` for `.field:enabled`, all together. `tokens.md` admits that no test holds the rules, but the first of these makes a selection invisible. **Fix:** the browser test loads the CSS block of the README and reads the computed values. The selection needs pixels, so it stays with the renders | minor, execution | `vb/mut/README.md` with the three faults: `ok … armorer/tokens` | reproduced | a test that fails on one of them |
| 10 | **Docs out of line.** `.ai-docs/topics/design.md`, "Open points", still gives a disabled button at 20 with no mention that the README's rule now lifts it (55 by the review, not measured again). `css.md`, "Open points", carries the wrong reason of finding 3 | minor | the lines named | verified | – |

#### 1. The ten findings of the first crit

| # | State | Proof |
| --- | --- | --- |
| 1 paper | fixed | Real prints without grounds: a chosen dark prints light, Brand stays black. With the print rule or `exact` taken away, the browser test fails |
| 2 imposed dark | fixed as asked, for a chosen theme | `vb/t/m5.png`: light and dark hold on both systems. The page with no attribute is my finding 3 |
| 3 link | fixed | `controls-*`, right: ink and underline in light, dark and Brand |
| 4 native parts | in part | The field, its placeholder and `<button disabled>` are cured; my finding 4 is what is left |
| 5 layers | fixed | `@layer armorer, app;` before the link: the rules of `app` win on ground, ink, `print-color-adjust` and a role; `color-scheme` stays `dark only` |
| 6 blue | fixed | `controls-*` and `state-select-all.png`, in each section |
| 7 grey frame | in part | The frame goes, but the remedy harms from page 2: my finding 1 |
| 8 frozen variables | fixed, in words | Read against the sheet; I did not run the `@property` and `fill` cases again |
| 9 ground without ink | fixed, in words | The sentence is right; `.field` now sets both |
| 10 grounds on paper | fixed | `paper-dark.png`, right; and my prints: a bar with `exact` stays, a button without it prints pale |

#### 2. The system rubric

| Criterion | Result | Proof |
| --- | --- | --- |
| Fidelity | PASS | Unit tests green (`run test -count=1 ./...`); the sheet written again from the template is identical |
| Completeness | FAIL | No render of a select, a disabled submit, bars in forced colours, a Brand print of several pages, or a page with no attribute under an imposed dark |
| Generativity | FAIL | A product needs rules the README does not give: findings 1, 4 and 5 |
| Accessibility | FAIL | Findings 3, 4 and 5; no contrast test yet, which is a known open point |
| Behaviour | NOT SEEN | Focus is visible in `state-focus.png`. Keyboard order, 320 px and text at 200% are not in the pack; a component page would show them |
| Words | PASS | Clear and short; the false or incomplete sentences are listed below |

#### 3. `README.md`, sentence by sentence

- False or incomplete:
  - "light or dark as the system prefers" (finding 3);
  - "These rules give them the roles" and the list of edges (finding 4).
- Harmful: `@page { margin: 0 }` (finding 1). `.field:enabled` has two side effects (findings 6 and 7).
- Missing: forced colours (finding 5).
- True where I ran it: the attribute table; your rules win outside the layers; the `@layer` line; "Only the `color-scheme` … stays"; a role on `:root` does not reach Brand; a dark theme prints light; Brand keeps its ground; other grounds are left out; `print-color-adjust: exact` keeps a bar.
- Read, not run again: the bullets on `--card`, inherited properties, `@property`, scripts, the bare `::selection`, and `color-scheme` on a part.

#### 4. The tests

- Caught by a test other than the literal: the print rule removed; the print rule made stronger than Brand; `exact` removed; `only dark` removed, by `TestSheetSetsNothingElse` alone.
- Wrong assertion: finding 2. Pinned against ADR 0025: finding 3.
- Held by nothing: the README's rules (finding 9), and light on paper with no attribute (finding 2).

- Runner-up: for a page with no attribute, `color-scheme: light dark only`. It is native, one word, and follows ADR 0025 to the letter. It gives back the bar and the button, and lets the README keep its sentence with no exception. Against it: a reader who asked the browser for dark gets a light page until they choose. That is a real cost, and the user should weigh it. The same case holds for `@page { background-color }` against `margin: 0`, and there I found no cost in the pinned browser; other browsers were not tried.
- Right as it is:
  - Brand beside a chosen dark, on one element, stays dark on paper: the order of the rules holds, and a test fails without it.
  - `exact` is not `!important`: a product can still save the ink (tried: `economy` wins).
  - `:root ::selection` paints right in light, dark and Brand sections.
  - `accent-color` on `input` and `progress` follows each section.
  - Under an imposed dark, a chosen light, a chosen dark and Brand all print as they should.
  - A disabled field left to the browser is the right choice: it does not look enabled, in forced colours either (`state-forced.png`).
  - A link in ink, the ink used by Brand on paper, and nothing nested inside Brand are the user's decisions: not counted.

### Verdicts

The number in brackets is the one of the finding in the report.

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| A1 (1) | Accepted | The lead's print of 59 lines, `paper-brand-two-sheets.png`: with today's rule sheet 2 starts at the edge; with the fix margin and page are both `#030306`, and the margin stays | held: `.ai-docs/craft.md`, "Render the worst case too: the longest text" |
| A2 (3) | Accepted | `controls-scale-1.png`: `#3b3b3b` against `#1e1f26`; 34 px against 32 (computed). The signed line is there: `.ai-docs/reports/systems/2026-12-21-colour-foundations.md`, line 85. The fix was made again, under forced colours too: words at Lc 61, 32 px both | held: `.ai-docs/crit.md`, "Design QA of what is built": compared with its design |
| A3 (4) | Accepted | APCA run again: `#b2b2b2` on `#f3f1f4`, 33.6; `#858585` on `#121319`, 36.5; `#6b6b6b` on `#121319`, 24.5 | held: `.claude/skills/revisiona/checklist.md`, "rendered on every link and control the browser draws by itself" |
| A4 (2) | Accepted, with the fix of B3: one word in the sheet, in place of a script in each product | `no-attribute-imposed-dark.png`; the edge `#4e4c50` on `#121319`, 12.3 | none owed: minor |
| B1 (1) | Accepted | As A1 | held: the same line |
| B2 (5) | Accepted | The lead's own print, with a listener of `matchMedia("print")`: light on both systems, with and without an imposed dark. `onPaper` in `tokens/browser_test.go` keeps "dark" for that page | bar: "A test that stands in for a real condition (a print, a setting of the browser, a device) is compared once with the real one, and names what it cannot see." In the checklist of `/revisiona`, "Tests"; the user said yes |
| B3 (2) | Accepted; the user decided (ADR 0037) | `no-attribute-imposed-dark.png`: bar and button at Lc 0, then 88 and 97. ADR 0025, read again, does not name a browser that imposes dark | held: `.ai-docs/principles.md`, principle 15: the reason named a source that does not say it |
| B4 (4) | Accepted | `controls-scale-2.png`, middle: the disabled Send, `#6e6e6e` on `#363636`, Lc 20 where the critic computed 21.6. The `<select>` takes the roles when it is a `.field` | held: as A3 |
| B5 (6) | Accepted | `forced-colours.png`: bar and node are not there today, and are with the rules. The first try of the lead failed, since the rule stood before the one that draws the bar: the order is in the fix | held: `.ai-docs/craft.md`: "no meaning carried by a background or a shadow alone" |
| B6 (3) | Accepted | As A2 | none owed: minor |
| B7 (7) | Accepted | Computed: the border stays `oklch(0.6 0.0141 296.73)`; with one class it is `rgb(255, 0, 0)` | none owed: minor |
| B8 (10) | Accepted | The critic's image looked at: the selected words of the highlighted row look as the others | none owed: minor |
| B9 (9) | Accepted | The critic's changed copy run again: `ok armorer/tokens` | none owed: minor |
| B10 | Accepted, mended in this run | The lines named, read | none owed: minor |

### Rebuttal

None: no finding was rejected.
