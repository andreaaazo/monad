<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Crit of the space and shape foundations, 2026-12-24: the critics' briefs and replies

A part of `../2026-12-24-design-systems-space-and-shape-foundations.md`, which holds the verdicts. Word for word, but for the headings, set lower to nest here. The paths under `crit2/` were scratch; what is needed to run them again is in `source/`.

The decisions of this work had the numbers 0033 to 0046 when this was written. They shipped as 0062 to 0075, in the same order.

## Brief A

You are asked to find what is wrong with a piece of design before the client signs its next step. Work in `/home/andreaaazo/Dev/monad/.claude/worktrees/space-and-shape/armorer` (call it R). The work is a set of foundations of space and shape for Armorer, the design system of the brand Monad: distances, the place of the text on a page, edges, corners, and what covers a page (a menu, a dialog).

The request, as the user gave it: "landscape spazio e forma nei design system: scala degli spazi, densità, griglia, raggi, bordi, elevazione", then "design the foundations of the system" from the chosen route. Limits the user set: only universal foundations of Armorer; the shell of monadOS and every single application stay out; not to be reopened: the colours, the four families Barlow, Inter, Literata and JetBrains Mono, the brief and the route of the type.

STEP 1, before any other file: look at every render with `Read`, in `R/.ai-docs/reports/systems/2026-12-24-space-and-shape-foundations/`. Sizes of use, scale factor 1 unless said:
- a window 1440 px wide: `evidence-light.png`, `evidence-dark.png`, `product-light.png`, `product-dark.png`, `menu-light.png`, `menu-dark.png`, `dialog-light.png`, `dialog-dark.png`, `prose.png` (a long page, first 2600 px), `edges-forced.png`; `edges.png` is two such windows side by side, light and dark; `covers-forced.png` is three, in forced colours; `groups-as-bars.png` is two, with each line of text replaced by a grey bar.
- `evidence-1920.png`: a window 1920 px wide. `evidence-windows.png`: windows of 390, 768 and 1024 px side by side. `evidence-390-text-200.png`: a phone with the reader's text at 200%. `covers-phone.png`: 390, 320, 390 and 390 px side by side. `brand.png`: 1440 and 390 px side by side.
- `cv.png`: a page of A4 at 96 dpi. `print.png`: five printed sheets of A4, reduced to 480 px each. `slide-network.png`: a slide seen at 1280 px. `slide-cover.png`: two slides at 1280 px and a cover seen at 390 px in a feed.
- comparisons the author made, options side by side: `choice-gap.png`, `choice-rows.png`, `choice-unit.png`, `choice-cover.png`, `choice-widest.png`. The grey bands are only separators.
A large image reaches you reduced: judge pixels only in tiles at 1:1, cut in a scratch folder.

STEP 2: write your first look: three lines, what it says, to whom, what makes it different. Also do this test on `groups-as-bars.png` and on `cv.png` before you read anything: mark the groups you see, in order, and say which thing seems to go with which. Return both.

STEP 3: read the bar, each file whole: `R/CLAUDE.md`, `R/.ai-docs/crit.md`, `R/.ai-docs/craft.md`, `R/.ai-docs/agency.md`, principles 19 to 21 of `R/.ai-docs/principles.md`, the signed brief `R/.ai-docs/reports/briefs/2026-12-23-space-and-shape.md`, `R/.ai-docs/topics/design.md`, the chosen route, route A of `R/.ai-docs/reports/directions/2026-12-24-space-and-shape.md`, and the ADRs 0031, 0033, 0034, 0035, 0036, 0037 and 0038 in `R/.ai-docs/decisions/`. The level references are images in `~/.local/share/armorer/references/`; the table "Level references" of `design.md` gives the start of each file name. Look at those of the media you judge, in the same conditions.

STEP 4: only now you may open the rationale of the author, `R/.ai-docs/reports/systems/2026-12-24-space-and-shape-foundations.md`. Check its claims on the renders.

Then judge: the creative rubric of `crit.md`, one judgment per criterion at a precise place; the craft; the default design list; the level references, by a visible element. Find what is wrong. Each finding with evidence anyone can rerun: the render, the place in pixels, a measure or a crop and its command; its gravity by "Gravity and the verdict" of `crit.md` (blocking, important, minor, preference), its kind (concept, composition, execution), the concrete fix, what the fix may cost the character, and how the fix will be seen. Say too what gives the work its character. Does the work do what was asked, no less and no more? A choice marked "the user decided" stands: name the better practice if there is one, and do not count it as a defect, but do count its consequences the user was not told.

Rules: change no file of the repository. Write only in a new scratch folder under `/home/andreaaazo/snap/chromium/common/armorer-space-system/crit2/visual/`. If you want to try a fix, the sources that made the renders run in `/home/andreaaazo/snap/chromium/common/armorer-space-system/check/`: copy that folder first into your scratch folder, then `python3 src/build.py` and `node src/shoot.mjs trials/<list>.json <folder> 9471` (the lists show the format; use ports 9471 to 9474 only; Chromium runs without a window). No command longer than a minute; run independent ones together. No `WebFetch`, no reading of web pages, no long test. Never open `../assets/`, nor the code, tests or data of the packages `apca-w3` or `SAPC-APCA`; measure contrast only from the values already in `source/trials/contrast.txt`. Never read old sessions nor `~/.cache/armorer-research`. Never raise your privileges.

Return the shape your own instructions give, in English, the most serious finding first, numbered A1, A2 and so on, at most 14 findings, no filler. Your words go into the report as you write them.

## Reply A

- **Given:** the renders, the bar, the user's limits, the route, the ADRs and, after my first look, the author's rationale. **Not given:** an author's verdict to conclude from. I had to read that "signed by the user" is already written in the report and in ADRs 0037 and 0038; I did not take it as proof of quality. Paper, a screen reader and a real forced-colours theme were not seen. I looked at 16 of the level references, reduced, not at all of them.
- **Tools:** Read, Bash, WebSearch (not used), SubagentHandback. No repository file was changed.
- **Verdict by `crit.md`: revise.** One blocking finding. The four distances and the 14 px between claim and proof hold. What fails is what a cover hides, forced colours, and the grouping on the CV.

Paths:
- `R` = `/home/andreaaazo/Dev/monad/.claude/worktrees/space-and-shape/armorer/.ai-docs/reports/systems/2026-12-24-space-and-shape-foundations/`
- `W` = `/home/andreaaazo/snap/chromium/common/armorer-space-system/crit2/visual/work/`, my copy of the sources with my trials. Run every command from there.

### First look, written before any doc

- **What it says:** one vertical seam holds the page. A big figure or name hangs on the left and its explanation starts on the right. Everything else is flat, square and ruled.
- **To whom:** engineers who check a number's conditions, and people judging the author by his rigour.
- **What makes it different:** figure and caption meet at an off-centre seam, with no cards, shadows or rounded corners.

**Groups test, `groups-as-bars.png`, left:**
1. The header.
2. The title.
3. Big block A with its four lines.
4. Big block B with its four lines. A and B read as one pair.
5. Loose paragraphs.

Each claim goes with its own lines. This passes.

**Groups test, `groups-as-bars.png`, right:**
1. The header.
2. The title.
3. A ruled list. Row 2 holds three sub-rows that look alike; row 4 holds a line and a button.
4. Three headed option groups.
5. A pair of buttons.

**Groups test, `cv.png`:**
1. "Andrea" goes with "Experience…" and "Zorzi" with "Complex ideas…", so the name reads as two labels.
2. Under "Selected work": monados, 7.34 s with 15 s, 273 Mbit/s, 209 MiB, Armorer and Monad, all as siblings. Nothing says the figures belong to monados. **This fails.**
3. "Where monados is slower", with one entry.

### Findings

| # | Finding | Gravity | Kind | Seen in | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- | --- | --- |
| A1 | **A group blanked by a menu can still be focused and clicked while invisible.** With the menu open, Shift+Tab walks onto invisible controls and no focus ring shows. A click in the blank space, meant to close the menu, changes a setting nobody can see. The report presents opacity only as a gain for screen readers. **Fix:** close the menu when focus leaves it, and set `pointer-events: none` on `[data-blank]`; opacity then still serves the screen reader. **Cost to character:** none. **Seen by:** the same key and click test. | blocking (principle 21, focus) | execution | `R/menu-light.png`, blank area above the menu, x 958 to 1300, y 635 to 750; `W/k/tab.png` | `node src/k.mjs trials/k.json k 9473`. Focus goes to "Copy the result", "Compare the run", then "Seconds", each at opacity 0 with the menu open. In the click trial I enabled and checked "Milliseconds" by script; one click at (1000, 630) left "Seconds" checked and the menu closed. Cause: `src/page.css`, `[data-blank] { opacity: 0 }` | measured | The same run with focus never on an element at opacity 0, and the click changing nothing |
| A2 | **In forced colours, the buttons behind a dialog keep full ink, so they read as live.** The words around them turn to GrayText; the button labels stay black. This is the specimen the report says was fixed after the sign-off. `covers-forced.png` stops at 900 px and hides it. **Fix:** in the forced-colours block, give `.btn` and `.in` behind a dialog GrayText for ink and edge, at a specificity above the `.btn` rule. I tried it on `.btn` and it works. **Cost:** none. | important | execution | `R/edges-forced.png`, "Copy the result", x 748 to 905, y 1291 to 1335; `W/mine/dlg-forced.png`, buttons at y 887 to 989 | `trials/m2.json`, job `fopen`: all four buttons compute `rgb(0, 0, 0)`; in light (`lopen`) they compute `rgb(105, 103, 114)`. Opening the dialog also moves "More" up one row, since the first button loses 2 px of width (170.4 to 168.4). Fix seen in `W/f/forcedfix.png` | measured | A forced-colours render, 1100 px high, with the four labels in GrayText |
| A3 | **In forced colours, the first button at rest is pixel-identical to an ordinary button under the pointer or pressed.** One shape carries three meanings, and the primary action loses its rank. The report admits only that hover and pressed look the same. A field in error also has the same edge as a hovered one there; only its message tells them apart. **Fix:** at rest, fill the first button with CanvasText and write it in Canvas, as the chosen ring already does; keep Highlight for hover. **Cost:** one more filled area in that mode. | important | execution | `R/edges-forced.png`, (402, 305) against (402, 447) and (748, 305) | PIL `ImageChops.difference` on crops (400,303,574,351) against (400,445,574,493), and against (746,303,920,351): `None` both times | measured | A crop that differs |
| A4 | **The CV breaks its own grouping rule, and the audit cannot see it.** The figures of monados stand 25 px apart, and Armorer stands the same 25 px from the last of them. ADR 0035 asks for 50 around a group whose inner gap is 25. The audit passes because "monados and its results" was never listed as a group. **Fix:** list it as a group; put 12.5 between its entries and 50 before Armorer and before Monad. I tried it: monados now reads as one block and the page still fits, but the last line passes the bottom margin by about 2 px, to be recovered. **Cost:** the top of the list gets tighter. **Seen by:** the bars test on the CV, which has none today. | important (criteria 1 and 2 of the brief) | composition | `R/cv.png`, y 336 to 927 | `trials/m2.json`, job `cv`. Boxes: monados ends 437.5, claims 462.5 to 560.8, 273 at 585.8 to 635.8, 209 at 660.8 to 710.8, Armorer from 735.8. Every gap is 25. Fix seen in `W/m2/cvfix.png` | measured | A reader who has not seen the source and marks the four results as part of monados |
| A5 | **The CV splits a person's name into two labels and opens on a placeholder.** The device that ties a claim to its proof ties "Andrea" to "Experience, education and contacts are added by the owner." and "Zorzi" to the summary. That false tie is made by the system's strongest signal, in the largest type of the sheet. **Fix:** set the name as one block over the seam, or both lines of it beside one paragraph only; remove the placeholder until the content exists. **Cost:** the name loses its two-line lock with the text. | important | composition | `R/cv.png`, x 85 to 745, y 60 to 235 | Seen in my first look. `src/pages/cv.html`: the two spans of the `h1` are placed in rows 1 and 2, one paragraph each. `craft.md`, "Finishing": "no placeholder text" | seen | A cold reader who pairs the whole name with both paragraphs |
| A6 | **Opening "More" wipes out the primary action and a whole setting.** "Compare the run", "Copy the result" and "Unit of time" vanish, while "More" and "Add a run" stay. The controls look deleted, not covered. The user signed "groups go blank whole", but the report names only "Unit of time", never the first action. **Fix:** put "More" first in its row or on the side where its menu opens over free ground, and add the rule "a menu never blanks the first action of its view; it opens on another side or its button moves". **Cost:** one more rule of placement. | important, a consequence not told | composition | `R/menu-light.png`, x 958 to 1300, y 635 to 931, against `W/mine/prod1100.png` | `trials/m2.json`, jobs `mopen` (1440 px) and `mopen390`: `data-blank` is true on "Unit of time", "Compare the run" and "Copy the result", and false on "More" and "Add a run" | measured | The user confirming this exact picture, before and after |
| A7 | **A dialog erases the page's title and all five runs to show a box of 480 × 482 px.** What remains is a form on the left and greyed settings on the right, with no sign of what lies under. Told by a mid-grey edge on the same ground, it reads as another page rather than as something on top. Whoever adds a run cannot see which runs exist. The ground and the edge are the user's choice and stand; this consequence was not shown. **Fix:** open the dialog at the top of the group it replaces (y 299), so the title stays. I tried it: it takes the list's place, as the route says. **Cost:** no longer centred in height; short windows need the present fallback. | important | composition | `R/dialog-light.png` and `R/dialog-dark.png`, x 240 to 902, y 120 to 900 | `trials/m2.json`, job `lopen`: `data-blank` is true on the opening and on the list. The title ends at about y 245 and the dialog starts at 209. Fix seen in `W/f/dlgfix.png` | measured | A cold reader who names the dialog as "on top" in dark and says what it covers |
| A8 | **In print, the seam breaks where the evidence is.** The tables start at the left margin while their headings still end on the seam. "Wi-Fi" stands 241 px to the right of "Speed", which it heads, and lines up with nothing near it. One table also leaves a single row on the next sheet, under repeated column names but without its title "Speed". **Fix:** in print, a heading followed by a full-width table starts at the left margin with it, and at least two rows travel together. **Cost:** the seam holds only where there is text beside it. | important (criterion 9) | composition | `R/print.png`, sheets 2 and 3; at 96 dpi, "Wi-Fi" at x 288, "Speed" at x 47, y 701 and 736 | `pdftoppm -r 96 -png final/evidence-print.pdf <out>`; my copy is `/home/andreaaazo/snap/chromium/common/armorer-space-system/crit2/visual/t/p23.png`. `src/page.css`, `@media print`: `.figures-box { grid-column: 1 / -1 }`. The report admits the lone row, not the heading | measured | A print where each heading shares an edge with its table |
| A9 | **From 896 to 1199 px, and on A4, the claim no longer meets the start of its proof.** At 1024 px "38 ms" is 41 px tall beside a proof of 99 and hangs on its last two lines. Its sentence, "for a packet to cross…", begins 56 px above it. So "the figure reads as the start of its sentence", the reason given for 14 px, is false at those sizes, and so is "a claim is as tall as its lines". **Fix:** where the claim is shorter than its proof, align the tops. I tried it and the sentence reads from the figure again. **Cost:** the last lines no longer meet there. | important | composition | `R/evidence-windows.png`, third window, x 1405 to 2120, y 205 to 405; `R/print.png`, sheet 1 | PIL ink rows on that window: claim 263 to 303, proof 207 to 305. Fix seen in `W/f/alignfix.png` | measured | A render at 1024 px with claim and proof of one height |
| A10 | **In Product the idea disappears.** In the chosen run, "7.34 s" and "15 s" have the same face, size and column as the run names "Audio" and "Disks", so a result looks like one more entry. With no claim on the page, what is left is ruled rows and square boxes that would hold under any careful maker's name (the swap test). `form-interface-things` ranks its view by place at once; this does not. **Fix:** set the two results of the chosen run as two-line claims of 59 px, with their proof on two lines. I tried it: Product then shares the form of Evidence, for about 5 px of height as I set it. That sketch needs `space.within` restored under the last claim. **Cost:** the list is less even. | important | concept | `R/product-light.png`, x 316 to 743, y 500 to 580 | Seen in the bars as three alike sub-rows. `src/pages/product.html`: both results carry the class `heading`, as the names do. Fix seen in `W/f/claimfix.png` | seen | A cold reader who tells results from run names in the bars |
| A11 | **The first action is under the fold in the author's own window.** At 1440 × 900 only 13 px of "Compare the run" show. The title takes two lines of 64 px although there is room for one. **Fix:** let a title in Product run past the measure; on one line the actions rise to y 823 and the first is whole. The spaces do not change, by "fewer things over tighter things". **Cost:** the title passes the right edge of the list. | important | composition | `R/product-light.png`, y 125 to 245 and y 887 to 900 | `trials/f.json`, job `prodfix`: the top of the first button goes from 887 to 823 | measured | A render at 900 px with the action whole |
| A12 | **The top bar jumps 208 px between two pages of one site.** "Work" starts at x 598 in Evidence and at 390 in Product. The report states that the seam falls in two places; it does not say that the brand and the navigation move with it at each click. In Brand and on the page of edges the bar is also away from a title that starts at the margin (56). **Fix:** give the bar one place in every context, the page margin. **Cost:** in Evidence the first line leaves the seam, so show both versions side by side. | important, a consequence not told | composition | `R/evidence-light.png` against `R/product-light.png`, y 45; `R/brand.png`; `R/edges.png` | `trials/m2.json`, jobs `evtop` and `rows`: links at 598, 669.7, 747 against 390, 461.7, 539 | measured | The user accepting it after flipping between the two pages |
| A13 | **"Every gap is one of the set" is not true, and the audit hides it.** An error mark stands 8 px from its word, while `space.within` (14) is described as "a mark and its word", and a ring does stand 14 from its own. Menu rows have 8 px above and below. The audit whitelists both values. Yet the same report refuses table rows of 43 px because 7 is off the set, while accepting menu rows of 44. **Fix:** set the error mark at `space.within`; state the padding of a 44 px target as a named, derived exception, in the report and in the audit's output. Then judge the 57 px row on reading alone. **Cost:** error text moves 6 px right. | important (a value outside the tokens) | execution | `R/product-light.png`, octagon to "Not loaded", (407, 801), against ring to word, (976, 355); `R/menu-light.png`, rows | `trials/m2.json`, job `rows`: error gap 7.98 px, option gap 14 px. `src/measure.js`, list `own`: `(target - lh) / 2` and `0.4444 * em` | measured | An audit without those two entries that still passes |
| A14 | **A menu row under the pointer answers with its ground alone.** The change is `#F3F1F4` to `#FDFBFE` in light, almost nothing to see, against the rule in `design.md`: "An edge that … answers … is a border or an outline, never a ground … alone". Every other control gets 2 px. **Fix:** a 2 px bar in `border.control.hover` at the left end of the row, so it is not mistaken for the focus ring. **Cost:** one small new form. | important | execution | `R/menu-light.png`, "Copy the commit", (1200, 775); `R/edges.png`, "Menu", row 2 | Pixel at (1200, 775) is `#fdfbfe`; the page ground is `#F3F1F4`. `src/page.css`, `.item:hover` changes only the background | measured | A rule that exempts menu rows, with its reason |

### Creative rubric, one judgment each

- **Idea:** nameable and seen in `evidence-light.png`, two claims with two proofs; lost in `product-light.png` (A10).
- **Distinctiveness:** real on the slide and in Evidence at 1440 px; ordinary in `prose.png` and Product.
- **Specificity:** the claim as tall as its lines passes the swap test. The square 1 px box does not, though its reason is written.
- **Fit:** right for technical readers. The conditions are at reading size.
- **Simplicity:** strong; nothing decorative.
- **Coherence:** holds between slide, CV and Evidence; breaks in the printed tables (A8) and the top bar (A12).
- **Craft against the references:**
  - *A page that proves:* above `form-brief-oxide-rfd` in tying claim to proof; behind `form-page-distill`, where all parts of a figure share one width.
  - *Data:* near the owner's Performance evidence, whose hairlines between groups say more than the equal gaps of the CV.
  - *What covers:* behind `form-home-linear`, whose panel has its own ground and leaves the page in place.
  - *A4:* behind `type-nature-page`, where everything stands on the column edges.
  - *Slide:* reaches the level of `type-deck-evans`.

### Does it do what was asked?

- **No less:** scale, density, grid, corners, edges and elevation are all answered.
- **No more:** the shell and single applications stay out, and no colour, face or type route is reopened.
- **The user's choices stand.** Better practice exists on two of them:
  - A ground of its own for what covers would tell a dialog from the page at first glance.
  - A role of its own for "out of reach" would keep "disabled" apart. In `dialog-light.png`, "Milliseconds", truly disabled, now looks the same as "Entry before".
- **The failing cover** was named to the user, so I do not count it.

### Character

- **What gives the work its character:** the figure and its proof locked at the seam, 14 px apart and of one height; the off-centre axis; the empty left column; square edges with no box around groups; one violet node.
- **What must survive:** that lock above all. A9 and A10 extend it. A12 must not weaken it in Evidence.

### Runner-up

- **28 px between claim and proof, with 56 between results.** In `choice-gap.png` the middle option gives the large "s" of "ms" air beside small text, which 14 px does not. It failed only because the distance around it was left at 28. With 56 it meets ADR 0035 inside the same set, with no value added. It loses on height, and on the pair, which would read less as one comparison. The report names this case for 42 px, but never tries it for 28.
- **The step of 4 px.** The author's own `choice-unit.png` shows no visible gain for the line in a window, and every tool speaks 4. The line still wins on slide and paper, and the report says so honestly.

### Right as it is

- 14 px at 1440 px: in the grey bars each claim goes with its own lines, at once.
- The order of the distances, 14, 28, 56 and 112: groups read without boxes in Evidence, and in the settings.
- Light and dark hold equally; in the author's list no pair of colours fails.
- Focus against hover on buttons and fields: the 2 px gap tells them apart in every mode.
- Disabled by a dashed edge: it stays in forced colours.
- Phone at 390 and 320 px: one column, nothing cut, and the claim stands over its text.
- Text at 200%: nothing is lost, though the site links take three rows, as the report says.
- The centred page at 1920 px: better than hung to the left in `choice-widest.png`.
- Both slides: title, proof and source share one line of alignment, and the numbers are read first.
- No shadow and no radius: consistent in every render I saw.

## Brief B

You are asked to prove wrong the design of a part of a design system before it is built. Work in `/home/andreaaazo/Dev/monad/.claude/worktrees/space-and-shape/armorer` (call it R). The work: the foundations of space and shape of Armorer, the design system of the brand Monad, as a design before code: `R/.ai-docs/reports/systems/2026-12-24-space-and-shape-foundations.md`, its renders and its sources in the folder of the same name (`source/tokens/` the token files, `source/src/` the page, the generator, the audit and its judge, `source/trials/` the lists of renders and the recorded results), and what it changed with it in commit HEAD: `R/.ai-docs/decisions/0037-*.md`, `0038-*.md`, the register `R/.ai-docs/decisions/README.md` and `R/.ai-docs/topics/design.md` (`git show HEAD -- armorer/.ai-docs/topics armorer/.ai-docs/decisions`, run from the root of the worktree).

The request, as the user gave it: "landscape spazio e forma nei design system: scala degli spazi, densità, griglia, raggi, bordi, elevazione", then "design the foundations of the system" from the chosen route. Limits the user set: only universal foundations; the shell of monadOS and every single application stay out; not to be reopened: the colours (ADR 0018), the families (ADRs 0028, 0029), the brief and the route of the type (ADRs 0030 to 0032); scope of this design: space and shape only, on the type measures already signed on the branch `worktree-type-foundations-landscape` (read it with `git show "worktree-type-foundations-landscape:armorer/<path>"`).

The bar, read each file whole first: `R/CLAUDE.md`, `R/.ai-docs/principles.md`, `R/.ai-docs/crit.md` (the system rubric), `R/.ai-docs/craft.md`, `R/.ai-docs/README.md`, `R/.claude/skills/revisiona/checklist.md`, the signed brief `R/.ai-docs/reports/briefs/2026-12-23-space-and-shape.md` (its success criteria and accessibility target), the chosen route, route A of `R/.ai-docs/reports/directions/2026-12-24-space-and-shape.md`, the ADRs 0031, 0033, 0034, 0035, 0036, 0037 and 0038, and `R/.claude/skills/sistema-progetta/SKILL.md` for what a system report owes.

The question: find what is wrong. Each finding with evidence anyone can rerun. Judge each row of the system rubric of `crit.md` (Fidelity, Completeness, Generativity, Accessibility, Behaviour, Words): PASS, FAIL, NOT SEEN with what would show it, or NOT APPLICABLE, with its proof. In particular:
- Do the tokens say what the pages do? Read `source/tokens/`, `source/src/tokens.py` and `source/src/page.css`: every value, mode, resolution order, name, description and type; what the modes `medium` and `context` give in each combination; what a second consumer would misread.
- Do the measures of accessibility hold on the pages, by the ADRs (targets, distance between paragraphs and blocks of text, groups, margins, text at 200%, the reader's own spacing, focus, forced colours, keyboard)? Measure in the browser, do not trust the recorded results.
- Is the audit (`measure.js`, `groups.js`, `judge.py`) sound? What can it not see, what does it allow, who decides which groups exist? Plant faults of your own, four to six, not those in `trials/seeds.json`, and report which survive.
- Generativity: make one new screen of another kind from the tokens and the rules of the report, with no new rule, and say where it needed one.
- Every claim of the report, of ADRs 0037 and 0038 and of `design.md`: recount the numbers, rerun what can be rerun, open the renders it names.
- The plan, the doors and the tests: can each increment ship alone and green? What breaks for a consumer?
Does it do what was asked, no less and no more? A choice marked "the user decided" stands: do not count it as a defect, but do count a consequence the user was not told.

How to run it: the sources run in `/home/andreaaazo/snap/chromium/common/armorer-space-system/check/` (the same sources with the fonts beside them). Copy that folder first into a new scratch folder `/home/andreaaazo/snap/chromium/common/armorer-space-system/crit2/system/`, and work only there: `python3 src/build.py`, `python3 -I src/relations.py`, `node src/shoot.mjs trials/<list>.json <folder> 9481` (the lists show the format, a job with `eval` runs a script in the page and writes its JSON; use ports 9481 to 9484 only; Chromium runs without a window), `python3 src/judge.py <folder>`. For the official schemas and the reader of the tokens, the code is on `origin/main`: `git show origin/main:armorer/<path>`. No command longer than a minute; run independent ones together.

Rules: change no file of the repository. No `WebFetch`, no reading of web pages, no long test. Never open `../assets/`, nor the code, tests or data of the packages `apca-w3` or `SAPC-APCA`; contrast is measured only by Armorer's own Go (`internal/contrast` on `origin/main`) or read from `source/trials/contrast.txt`. Never read old sessions nor `~/.cache/armorer-research`. Never raise your privileges, never push or commit.

Return the shape your own instructions give, in English, the most serious first, each finding numbered B1, B2 and so on, with its gravity by "Gravity and the verdict" of `crit.md` (blocking, important, minor, preference), its evidence with the command, the concrete fix and how the fix will be seen; then the table of the system rubric; then the planted faults with what caught them; then the new screen with what it needed. At most 16 findings, no filler. Your words go into the report as you write them.

## Reply B

- Given: the report, its renders and sources, HEAD (73101e1), the bar, the runnable scratch copy. Not given: any verdict of the author. A brief for a critic says "prove wrong"; I took it as a task, not a conclusion.
- Tools: Read, Bash, WebSearch (not used), SubagentHandback.
- Where I worked: S = `/home/andreaaazo/snap/chromium/common/armorer-space-system/crit2/system/`, my scripts in `S/mine/`. One step outside the folder you named: an export of `origin/main` in `/home/andreaaazo/snap/chromium/common/armorer-space-system/crit2/go/`, to run its token tests. `git status` of the repository is clean.
- R = `/home/andreaaazo/Dev/monad/.claude/worktrees/space-and-shape/armorer`. REP = `R/.ai-docs/reports/systems/2026-12-24-space-and-shape-foundations.md`. Its sources are in `R/.ai-docs/reports/systems/2026-12-24-space-and-shape-foundations/source/`.
- **Verdict: revise.** Three blocking findings, B1 to B3. The scale is sound. The pages break it in places the audit cannot see, because the author marks which groups exist.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| B1 | **The first case of the brief fails again, on two signed renders, and the audit says "ok".** In Product at 1440, each result stands 14 px from its proof and 20 px from the other result: 1.43 times, where ADR 0035 asks 2. At 896 and 1024 it is 14 against 17. The token says "two results compared" take `space.next`; the page gives `space.within`. On the CV the two results are 25 apart and 25 from the text before them, so they do not hold as a pair. Neither group is marked, so neither is judged. **Fix:** `space.next` between the two results in `.run`; `space.group` around `.duo` on the sheet; mark both. **Seen by:** both groups marked and judged "ok", and the two pages rendered again. | blocking (accessibility value of ADR 0035) | `source/src/page.css`, `.run .got + .head`; `product-light.png`, row Boot; `cv.png`. `node src/shoot.mjs mine/res.json mine/res 9481` gives `inside 14, between 20`. `mine/cvd.json` only adds `data-group` to `.duo`; the author's judge then says `FAIL group results: 25 inside, 25 to A NixOS system…` | reproduced | a list of groups, written before the drawing, that says two compared results are not groups; the Evidence page marks them |
| B2 | **At 200% text on a phone the dialog is cut, and no cover was ever tried at 200% or with the reader's spacing.** At 390 px the dialog's content is 326 px wide in 314. The field runs to x 352 where the edge is at 354, so its padding is gone. At 320 it is 326 in 244, and the field ends at 310, past the dialog's edge at 284. The result is the same with a real default font of 32 px. REP says "text at 200% and window edges, 25 renders, 0 failed"; only 9 of the 25 are at 200%, and none opens a cover. **Fix:** `minmax(0, 1fr)` and `min-width: 0` in the form and the fields; add menu and dialog to `text200.json` and `spacing.json`. **Seen by:** the judge "ok" on `dialog-390-200` and `dialog-320-200`. | blocking (ADR 0031, "text to 200% … with nothing lost") | `node src/shoot.mjs mine/cov.json mine/cov 9484; python3 src/judge.py mine/cov` gives `FAIL dialog-390-200 … cut: DIALOG. 326 in 314`, and the same for 320. Image `S/mine/cov/dialog-390-200.png`. Real font size: `node mine/font.mjs` | reproduced | a dialog with no side scroll at 390 and 320, 200% |
| B3 | **Paragraphs in lists stand 14 px apart, where ADR 0033 asks 26.5.** The items of `contributing.html` hold `<p>` elements of up to 7 lines at 390 px. Five pairs of neighbouring items are 14 px apart, for example "CI: every pull request…" (6 lines) and "monadOS: after a merge…" (6 lines). The token says the next of the same kind takes `space.next`. The audit passes it, since 14 is in the set, and no check measures ADR 0033. **Fix:** `space.next` between items longer than one line, or a rule for lists signed by the user; and a check of the gap between paragraphs. **Seen by:** no `p` pair under 26.5 at 390 and 1440. | blocking (ADR 0033) | `source/src/page.css`, `.text li + li`. `node src/shoot.mjs mine/list.json mine/list 9483`; `mine/list/l390.json` lists gap 14 with the lines of each item | reproduced (the distance); inferred (that a `p` in an item is a paragraph of ADR 0033) | the user saying that list items are outside ADR 0033 |
| B4 | **The audit cannot confirm what the report and ADR 0037 say it confirms.** (a) It judges only what the author marked `data-group`. (b) Its 2.25 px allowance applies to every group, not only "where two boxes share a baseline", and it is doubled: at an inner gap of 14 it accepts 23.5, which is 1.68 times. (c) With the reader's spacing it accepts a gap around that is equal to, or up to 2.25 px smaller than, the one inside; REP says it "asks only that a group stays nearer to itself". No recorded render uses that room. (d) It records `strayGaps`, `frames` and `noWhy`, and the judge never reads them: 84 in Brand; 18.5, 20 and 34 in Product at 1440. (e) It skips `.page`, `.slide`, `.cover`, `dialog` and others in the check of declared values. **Fix:** a list of groups per page kept as data and written first; fail on an unlisted result, field or heading; the allowance only on shared baselines; judge or explain each recorded field. **Seen by:** F2, F6 and F10 below caught. | important | `source/src/judge.py:9`, `:18-24`, `:27-31`; `source/src/measure.js`, `strayGaps`, `out.declared`; REP "Two limits of the audit" | reproduced | the same faults caught by the audit as shipped |
| B5 | **"Every declared margin, padding and gap is one of the set" is false.** The mark and the word of an error stand 8 px apart (`0.4444em`), and so does the gap inside a button. `space.within` names "a mark and its word" as its own case: 14 px. The audit passes it because `0.4444 * em` is written in its list of allowed values, with other formulas. ADR 0037 says "the audit refuses" a fifth distance; it hides one. **Fix:** use `space.within`, or sign the exception as a token with its reason; remove the formula from the allowed list. **Seen by:** the audit run with only the tokens allowed. | important (a value outside the tokens) | `source/src/page.css`, `.error`, `.btn`; `source/src/measure.js`, `own`; `mine/m/prod.json`: `markWord 7.98`; `edges.png`, "Field, error" | verified | a description of `within` without "a mark and its word", and the 8 px declared |
| B6 | **Blanked groups are invisible and still answer.** They go blank by opacity alone. With the menu open, a click on empty ground beside it fired the hidden "Seconds" choice at 1440, 1024 and 390 px. That choice was already on, so nothing changed here; any other control there would act unseen. This happens where a reader clicks to close the menu. REP tells that a screen reader still finds the group, not that a pointer does. **Fix:** no pointer events on blanked groups while the cover is open, still in the accessibility tree. **Seen by:** a browser test that clicks each blanked control and records no event. | important | `source/src/page.css`, `[data-blank]`. `node mine/act.mjs` gives `clicked empty ground at 967 518 fired ["Seconds"]` | reproduced | a run where no blanked control receives the click |
| B7 | **The hover shown for a row is not the hover the page has.** The specimen draws a ring of 2 px by the class `.hover`. A real pointer changes only the ground; the ring stays 1 px. In forced colours the ground is white before and after, so nothing shows. This breaks "2 px edge: hovered" of REP, and "never a ground alone" of `design.md`. Also, choosing Network leaves the node and the raised ground on Boot. **Fix:** `.run:hover .ring` with `edge.active`, and the chosen row drawn from `:checked`; render states with a real pointer. **Seen by:** the computed ring at 2 px under a real pointer, forced colours too. | important | `source/src/page.css`, `.hover .ring` against `.run:hover`. `node mine/act.mjs` gives `ring 1px` at rest and on hover, `specimen .hover ring 2px`; after the click, `checked Network row marked Boot` | reproduced | a rule that thickens the ring on `:hover` |
| B8 | **The seam does not stand where the tokens say, and the unit test hides it.** `page.names` says the seam stands "where this column, the gap, the measure and the two margins fit". With the `narrow` tokens that is 320 + 14 + 576 + 36 = 946 px, not 896. At 896 the text is 526 px wide, not 576. The Python test replaces the narrow measure by at most 512, so it passes. No token or description holds 56 rem; the resolver names only 75 rem. **Fix:** state both thresholds in the token files, correct the description, remove the `min(…, 512)`. **Seen by:** the test failing on today's values, then passing. | important | `source/tokens/medium/narrow.tokens.json`; `source/src/relations.py`, `judge`, `min(px(got["page.measure"]), 512)`; `mine/list/l896.json`: `measure 526` | verified | a token or description that gives 56 rem |
| B9 | **Increment 2 cannot be green as written, and it forgets a file.** With the token files placed in `origin/main`, `TestEachFileTypesItsColors` and `TestEachFileHoldsItsOwnKind` fail because they accept only colours and primitives. Teaching the reader `dimension` does not change them. The plan names neither those tests nor the public `Token`, which holds only a `Color`. ADR 0038 says the description of `color.text.disabled` changes with these tokens; `theme/light.tokens.json` and `theme/dark.tokens.json` are not in the increment. **Fix:** name `tokens/tokens_test.go`, the reader's `Token` type and the two theme files in the plan, or say which the type ships first. **Seen by:** `go test ./tokens/` green on a trial of increments 1 and 2. | important | REP "Plan", 2; in the export, `go test ./tokens/`; `git show origin/main:armorer/internal/dtcg/dtcg.go`, `Token`; `origin/main:armorer/tokens/theme/light.tokens.json:125` | reproduced (the failures); inferred (that the type does not already fix them) | the type work changing those two tests before this increment |
| B10 | **A choice group under a heading has no legal distance.** Its inner gap is 28, so ADR 0035 asks 56 to its heading. The rules give a heading `within`, 14. On my new screen the audit fails it, and the group's own name lands above the seam heading, out of line with it. **Fix:** a rule for a group that opens a part: its name is the seam heading, or `space.group` parts them. **Seen by:** the settings page below judged "ok". | important (a gap of the system) | `S/mine/new/settings-1440.png`; the judge: `FAIL settings-1440 … group Keep: 28 inside, 20 to What is kept`; at 390, 14 | reproduced | a rule of REP that places it |
| B11 | **Slides and covers receive the measures of a window in silence.** In `slide` and `cover`, `page.margin`, `.names`, `.measure` and `.widest` resolve to 3.5, 33, 32 and 90 rem. The group's description says those media place their parts by composition, but a consumer that reads resolved values gets numbers. On `sheet`, the margin is still described as the distance "to the edge of the window". **Fix:** a test that refuses `page.*` in those two media, or a statement in the resolver; a description for the sheet. **Seen by:** that test. | minor | `mine/m/slide.json`, `mine/m/coverr.json`; `source/tokens/medium/sheet.tokens.json` | verified | a reader that reports `page.*` as absent there |
| B12 | **The keyboard of the specimens is unfinished, and the report does not say so.** The menu has `role="menu"`, but opening it leaves the focus on More, and the down arrow moves nothing. On `network.html`, 5 tables are tab stops while none scrolls, at 1440 and at 390. Components are a non-goal, so this is minor. **Fix:** say it under "Not verified"; make a table a stop only when it scrolls. **Seen by:** a keyboard trial recorded with the report. | minor | `node mine/act.mjs` in its first form: `after ArrowDown: More`; `mine/m/net1440.json` and `net390.json`: `focusable 5, scrolling 0` | reproduced | the arrow moving the focus to an item |

- Runner-up: **the step of 4 px** has a stronger case than the report gives it. REP admits that in a window the line "shows almost nothing". The five-media argument is thin on a slide and a cover, where `page.*` and the main positions are set by hand (`--names: 1010px`, `inset … 248px` in `source/src/page.css`). The pages already needed an 8 px gap that the four steps lack (B5), and 8 is on the other scale. It still loses on names and on one rule for A4 and slides. For the claim, **28 px** wins on air, and would pass if two results stood two lines apart; the report says so. Both choices are the user's and stand.

- Right as it is:
  - The audit reproduces byte for byte: 33 renders, only `cover` fails. Seeds 11 of 11, relations 6 of 6, window edges and 200% 0 of 25, spacing 0 of 9, rejected options 3 failures, as recorded.
  - The four distances are ½, 1, 2 and 4 lines in the five media. There are 13 tokens and 45 pairs, as said. I read the contrast list and did not measure it again.
  - The official schemas take every file: `go test -run Official ./tokens/` passes.
  - Modes resolve as intended in a window and on a sheet: a narrow window or a sheet wins over Product.
  - The seam falls at 598 and 390 px at 1440, as said.
  - No claim is taller than its proof on the pages measured: 96.6 against 97.1, 193.9 against 194.2, 110.6 against 110.8.
  - The menu stayed in the window at five widths and three scroll positions, and blanked the right groups at five sizes: 0 wrong.
  - Side margins are 18 px on a phone. In Evidence, Brand and the CV, paragraphs that follow each other directly meet ADR 0033.
  - The failing cover, the unread Figma file and the missing trials on paper and with a screen reader are declared.
  - Scope: nothing signed is reopened, and the shell stays out.

**The system rubric**

| Criterion | Judgment | Proof |
| --- | --- | --- |
| Fidelity | FAIL | B5: 8 px outside the tokens. B7: the drawn hover is not the real one. B8: the description does not give the seam |
| Completeness | FAIL | `edges.png` shows the states in light and dark, `edges-forced.png` in forced colours. Covers have no render at 200% (B2). NOT SEEN: scale factor 2 beyond the edges, which needs one render of each page at 2 |
| Generativity | FAIL | B10, and the new screen below |
| Accessibility | FAIL | B1, B2, B3. Targets, side margins and the recorded contrast hold |
| Behaviour | FAIL | B2 (largest text), B6 (pointer), B12 (keyboard). Focus rings are drawn. Reduced motion: NOT APPLICABLE, nothing moves |
| Words | PASS on what I read | sentence case, plain labels, errors that say what happened ("No run has this commit. A commit here has 12 characters."). I did not run the rules of `/copy-scrive` line by line |

**Planted faults**, none from `seeds.json`. Lists: `S/mine/plant.json` and `S/mine/plant2.json`; judged by the author's `judge.py`. I planted more than the six asked and report all but one, F8, a 21 px block added inside a pair, which was caught by the group rule.

| Fault | Result |
| --- | --- |
| F2 · two results 14 px apart, their group marks removed | **survived** |
| F4 · no focus ring anywhere | **survived** |
| F5 · inks and an edge colour replaced by values outside the tokens | **survived** |
| F6 · paragraphs 14 px apart, under ADR 0033 | **survived** |
| F10 · paragraphs pulled 9 px closer by `position: relative` | **survived** |
| F1 · proof moved 23 px from its claim by position | caught, by the group rule |
| F3 · 24 px between two results | caught, as a declared value only; the group rule let 24 against 14 pass |
| F7 · edges of buttons and rows made transparent | caught by a side effect: groups lose their parting line. Nothing says a control has no edge |
| F9 · second result moved up 3 px | caught, by the outer group only (59 inside, 113 around); the pair itself, now 25 against 14, passed |
| F11 · the columns of Product moved 40 px off the seam | caught, twice |

F4 and F5 are outside what the audit claims to check. They matter because no other browser test in the plan covers them.

**The new screen**: a page of settings in Product, with two fields, a group of checkboxes, save with its status, and a deletion. Built with the existing classes and tokens, at 1440 and 390 (`S/mine/new/settings-1440.png`, `settings-390.png`).

- Worked with no new rule: the seam, parts, fields, buttons, margins, and the fold to one column.
- Needed a rule:
  1. A choice group under a heading (B10). The audit fails it at both widths.
  2. The place of a field's name: it is a name, so it should end on the seam; it is also a label, so it stands over its field. Both read as `space.within`. I followed the dialog.
  3. The width of a short field: "3" sits in a field of 512 px, since only `page.measure` exists.
  4. The distance from the last field to the actions: the dialog uses `next` twice, 56, and no rule says it.

## Rebuttal, to A

Finding A10 (important) is rejected: keep it or withdraw it, with your reason. The other 13 are not in question here.

Counter-evidence:
1. Your fix sets the two results of the chosen run as claims of 59 px. The type foundations, signed by the user, say of Product: "On a wide page of Product and of Brand the title is 58 px [...]: a task and a work open the page, and no claim stands there. In Evidence it stays at 30, under its claims." To read them, from the worktree: git show "worktree-type-foundations-landscape:armorer/.ai-docs/reports/systems/2026-12-23-type-foundations.md", section "B. The scale". A claim of 59 px under a title of 58 gives the page two openings, and the type is signed and out of the scope of this work.
2. The space report does not say that a claim stands in Product. What the route asks of Product is that names end and text starts on the seam, and that holds (x 376 and 390 in product-light.png).
3. That the two results read as three alike sub-rows with the name is a true observation. Its measurable part is counted elsewhere: the results are 20 px apart with 14 inside, under the twice that ADR 0035 asks, and that is an accepted finding with its own fix (one line between them).

If you keep it, say what is left once point 3 is fixed, seen at the size of use, and give a fix that stays inside the signed type: no claim in Product, no new size. Change nothing in the repository. Keep the answer under 250 words and return it by the same means as your first report.

## Answer of A

**A10: withdrawn.**

**Why**
- **My fix breaks a signed choice.** I read the type foundations at the reference you gave: "a task and a work open the page, and no claim stands there". The title is 58 px, so results of 59 px would give the page a second opening. My first report did not know that text. The fix is out of scope.
- **The gravity rested on that fix.** I called the idea "lost in Product" because no claim stands there. That absence is signed, and the seam does hold (names end at 376, text starts at 390).
- **The spacing part is counted elsewhere.** Keeping it here would count it twice.

**What is left once point 3 is fixed**

I rendered it with one line (28 px) between the two results, at 1440 × 900: job `next` of `trials/a10.json`, crop `a10/c.png`, both under `/home/andreaaazo/snap/chromium/common/armorer-space-system/crit2/visual/work/`.
- The results still share the face, size and column of the run names.
- At the size of use I no longer take them for runs. They have no ring, they carry a unit, and the drawn lines and the raised ground hold them inside Boot.

I see no harm to use there, so I propose no other fix.

**What I still hold, as an opinion and not a finding:** Product is the least recognisable of the contexts with the name covered. ADR 0036 already accepts that loss of recognition for the whole route.

In my first report, please also strike the parts that rest on A10: "lost in `product-light.png` (A10)" under Idea, and "A9 and A10 extend it" under Character, which becomes "A9 extends it". The verdict stays "revise", because of A1.

I changed nothing in the repository.
