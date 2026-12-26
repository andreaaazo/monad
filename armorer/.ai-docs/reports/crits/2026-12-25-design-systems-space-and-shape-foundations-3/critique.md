<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The critics of the crit of the space and shape foundations, 2026-12-25: briefs and replies

A part of `../2026-12-25-design-systems-space-and-shape-foundations-3.md`. Word for word, but for the headings, set lower to nest here, and the paths of the computer, named as the worktree and the scratch folder.

## Brief A

You are Critic A. Write a letter A before each number of your findings (A1, A2). The project is `armorer/` in the worktree: work there, change nothing in it, and compose or scale images only in `critic-a/` of the scratch folder (make it). Do not open `.ai-docs/reports/crits/2026-12-25-design-systems-space-and-shape-foundations-3*`: another reader writes there.

The request of the user, word for word (2026-12-25), who has reopened decisions already signed, those of the ADRs marked "Decided by: user" included, and asked not to be agreed with by default:

«Voglio riaprire una revisione critica delle foundations di Space & Shape di armorer/.
Ho la sensazione che alcune decisioni precedentemente approvate siano concettualmente coerenti e ben documentate, ma che la loro validità pratica sia ancora da dimostrare.
Autorizzo esplicitamente la rivalutazione delle decisioni già approvate, inclusi gli ADR pertinenti. Considerale ipotesi progettuali che possono essere confermate, modificate o superate.
Voglio una revisione indipendente e critica. Evita di difendere le decisioni esistenti semplicemente perché sono state approvate, e non assecondare automaticamente le mie perplessità.
In particolare voglio rivalutare quanto segue.
1. GRID & LAYOUT: La seam come principio compositivo. Le proporzioni delle colonne e lo spazio riservato ai titoli. L'utilizzo effettivo dello spazio disponibile. La flessibilità della griglia nei diversi contesti. Il comportamento responsive e i salti tra breakpoint. La possibilità di avere più composizioni ufficiali che condividano gli stessi principi e le stesse foundations. L'opportunità di introdurre una griglia modulare sottostante.
2. SHAPE & CORNERS: La decisione di utilizzare angoli squadrati ovunque. La solidità della motivazione che ha portato a questa scelta. La possibilità di introdurre radius token. La possibilità che la geometria dipenda dalla funzione, dalla dimensione e dalla natura del componente. Il rapporto tra geometria, identità visiva e usabilità.
3. BORDERS & INTERACTION STATES: Spessori dei bordi. Doppi bordi negli stati pressed. Bordi tratteggiati negli stati disabled. Rumore visivo prodotto da molti controlli simultaneamente. Distinzione tra hover, focus, pressed, selected e disabled. Coerenza tra le decisioni di Space & Shape e Motion.
4. SPACING & DENSITY: Adeguatezza della scala 14, 28, 56, 112. Necessità di distanze inferiori. Rapporto tra ritmo tipografico e spaziatura dei controlli. Possibilità di densità differenti. Applicabilità delle regole di raggruppamento alle UI dense.
5. ELEVATION & DEPTH: Assenza di ombre. Sovrapposizione delle superfici. Separazione visiva di menu, popover, dialog e finestre. Riconoscibilità della gerarchia dei livelli.
[...] Identifica eventuali assunzioni non validate, vincoli autoimposti, generalizzazioni e decisioni estetiche presentate come necessità funzionali. [...]
Voglio vedere le foundations applicate a casi reali: Landing page di prodotto. Articolo tecnico e documentazione. Pagina di benchmark. Dashboard con tabelle e grafici. Pannello delle impostazioni. Applicazione Desktop. Form complessi, menu contestuali e dialog. [...]
Per ogni decisione formulami una raccomandazione motivata: Keep, Refine, Replace, Remove, Needs validation. [...]
L'obiettivo è preservare l'identità distintiva di Armorer e assicurarsi che le sue regole siano sufficientemente flessibili, solide e giustificate per sostenere tutti i prodotti che dovranno utilizzarle.»

The work to judge: the space and shape foundations of Armorer, as designed in three rounds; the third is the one in force, and where it has no render of a page the second is. Judge the DECISIONS that the renders show, not the round.

The renders, all light at scale factor 1 unless the name says otherwise. A sheet with two images side by side shows "before" at the left and the design in force at the right.
- `.ai-docs/reports/systems/2026-12-24-space-and-shape-foundations-3/`: `distances.png` (window 1440 px), `distances-390.png` (phone 390 px), `dialog.png`, `dialog-dark.png`, `dialog-forced.png` (window 1440 × 900), `dialog-phone.png` (390 px; the last two at text 200%), `menu.png`, `menu-scrolled.png`, `menu-dark.png`, `menu-forced.png`, `menu-text-200.png`, `settings-390.png`, `states-light.png`, `states-dark.png`, `states-forced.png` (columns: at rest, hover, pressed, focus), `cv.png` (A4 at 96 px per inch), `cover.png` (1200 × 630), `print.png`.
- `.ai-docs/reports/systems/2026-12-24-space-and-shape-foundations-2/`: `evidence.png` (1440), `evidence-1024.png`, `product.png`, `product-dark.png`, `product-390.png`, `settings.png`, `phone.png`, `menu-places.png`, `voice.png`, `brand.png`, `list-items.png`, `parts-2x.png` (scale factor 2), `states-light.png` (all the parts).
- `.ai-docs/reports/systems/2026-12-24-space-and-shape-foundations/evidence-1920.png` (window 1920; its top bar was changed later).
- What the user chose between: `.ai-docs/reports/directions/2026-12-24-space-and-shape/`: `side-evidence.png`, `side-product.png`, `side-covers.png`, `side-phone.png`, `side-cv.png`, `side-slide.png`, and the `A-*`, `B-*` and `C-*` images each is made from.

Write your first look before you open any other file. Then read the bar: `CLAUDE.md`, `.ai-docs/crit.md`, `.ai-docs/craft.md`, `.ai-docs/agency.md`, principles 19 to 21 of `.ai-docs/principles.md`, `.ai-docs/topics/design.md`, the level references it names. Then the rationale: `.ai-docs/reports/systems/2026-12-24-space-and-shape-foundations-3.md`, `-2.md`, `2026-12-24-space-and-shape-foundations.md`, `.ai-docs/reports/directions/2026-12-24-space-and-shape.md`, and the ADRs 0056, 0061, 0079 to 0092, 0101.

Find what is wrong with each decision of the five themes, as it would stand in the seven real cases of the request, and say which render shows it, or that no render shows that case. Judge too the three routes side by side: did the images let the user judge each choice (the line, the distances, the corners, the edges, what covers) on its own, or did each route change many of them at once? Say what is measurable, what is taste, and what only people who use it could settle. Each finding with evidence anyone can rerun. Say also what holds, and what must survive. No WebFetch, no long test, nothing written in the working tree.

## Reply A

**Given and not given.** I was given the renders of the three rounds and of the routes, the bar, the reports, the ADRs and the tokens. I was not given any sheet that isolates one choice, or a render for four of the seven cases (see "The seven real cases"). Nobody suggested a verdict to me. I also opened two renders outside your list as evidence: `choice-rows.png` and its siblings of the first round, and `table-1440-light.png` of the data foundations. I saw the A, B and C routes mainly through the `side-*` sheets, and the level references as reduced sheets. I read some long documents in part.

- **Tools:** Read, Bash, WebSearch (not used), SubagentHandback. Scratch files are in `critic-a/` of the scratch folder. I changed nothing in the working tree.

**First look** (written before the bar and the rationale)
1. It says that a figure and the sentence that qualifies it meet on a line nobody draws. Everything else stays quiet.
2. It speaks to a technical reader who takes in one result or one document at a time. It does not speak to someone operating a screen full of data.
3. What makes it different is the figure ending where its text starts. The square 1 px boxes, taken alone, belong to nobody.

**Paths.** All are under `.ai-docs/reports/`, in the worktree. `F1`, `F2` and `F3` are `systems/2026-12-24-space-and-shape-foundations/`, `-2/` and `-3/`. `R` is `directions/2026-12-24-space-and-shape/`.

#### Findings

| # | Finding | Gravity | Kind | Seen in | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- | --- | --- |
| A1 | **The primary button draws hover and focus as the same figure.** Both are dark line, light line, dark fill. With the pointer near it, a keyboard user cannot trust the ring. The system's own rule says a state is never told by a ground alone; here only a slightly lighter fill and 4 px of outer size on each side tell them apart. **Fix:** hover on a filled button changes the fill only, or adds an outer edge with no inner light line. Keep "ring after a gap" for focus alone. | important | execution | `F3/states-light.png`, second row, columns 2 and 4; same in dark | Pixels along one row. Hover: `2C2D36`×2, `FDFBFE`×2, `2C2D36`. Focus: `15161C`×2, `F3F1F4`×2, `15161C`. Seen enlarged in `critic-a/btnall.png`. `results/forms.txt` compares rest, hover and pressed, never focus | measured | people naming the two states correctly without seeing them side by side |
| A2 | **One 2 px ink box means four things.** It means hover on a button or field, focus on a menu entry or row, and "its menu is open" on "More". With the menu open, two identical boxes are on screen and only one is the focus. **Fix:** give focus one form everywhere: a ring with a gap, inset where there is no room outside. Show "open" by another sign, such as the pressed ground. | important | composition | `F3/menu.png` right, "Copy the result" and "More"; `F3/menu-dark.png` | Both edges are `15161C`×2. The description of `edge.active` lists "hovered, focused, in error, or over the page" | measured | a keyboard user finding the focus at once, five times in five |
| A3 | **Hover, pressed and chosen rows share one ground, and hover and chosen share one 2 px ring.** Sweep the pointer down the list and each row dresses as the chosen one. Only the violet inside an 18 px ring differs. The same view then marks "chosen" in black on the options at the right. **Fix:** no ground on hover (ring or edge only), and the raised ground for "chosen" alone. Decide whether violet or ink means chosen, and write why. | important | execution | `F3/states-light.png`, last row; `F2/product.png`, Boot against "NixOS default" | Hover, pressed and chosen row are all `FDFBFE` on `F3F1F4`; that ground is Lc 0 against the page by the APCA formula. No render shows a chosen row under the pointer | measured | a render of chosen, hovered, and both, told apart at 1:1 |
| A4 | **The double line is a solution to forced colours applied to everyone.** On a filled button it makes five concentric bands. In an 18 px ring or box it leaves a small target figure close to a radio dot or a mixed checkbox. ADR 0092 accepts that likeness because "it lasts as long as the press", which is an assumption. On touch, press is the main feedback and hover does not exist. **Fix:** pressed is the pressed ground plus the 2 px edge in normal colours. Keep the double line inside `forced-colors` only, where it was needed. | important | execution | `F3/states-light.png` and `states-dark.png`, column 3; `critic-a/ring3x.png` | First button pressed: `41414C`, `FDFBFE`, `41414C`, `FDFBFE`, `41414C` within 8 px. ADR 0092, "Rejected", proves the ground fails in forced colours only | seen; the misreading is inferred | users pressing on a phone who do not take it for "chosen" |
| A5 | **What covers has no level of its own, and in dark the order is upside down.** Menu and dialog use the page's ground. The chosen row and the buttons under them are lighter than the thing on top. `craft.md` asks that in a dark theme a higher surface be lighter. The dialog reads as an outlined form in the page. **Fix:** add one role, `color.surface.cover`, lighter than raised in dark. In light, where paper leaves no room above, separate it by a stronger ink edge and a veil. Show a shadow beside it as a comparison, not as a principle. | important | composition | `F3/menu-dark.png`, `F3/dialog-dark.png`, `F3/dialog.png` | Dark: page `121319`, menu `121319`, dialog `121319`, chosen row `1E1F26`. Light: dialog and page both `F3F1F4`. The cover edge `817F88` is the grey of every resting control | measured | someone with no context saying "this is over the page" from `dialog.png` |
| A6 | **Blanking tells the user that things were deleted.** With the dialog open the list of five runs shows one, "Network", at the foot of a hole. With the menu open, "Unit of time" vanishes, heading and all, to protect words nobody was reading. This exists because the cover has no level of its own, so it is a constraint the system set for itself. It also needs groups marked in every page and a script counted at each frame. **Fix:** let the cover cut what lies beneath, and recede the page as a whole under a dialog. `craft.md` already allows it: "or the page under it recedes". Under a menu, change nothing. Drop the blanking. | important | concept | `F3/dialog.png` right; `F3/menu.png` and `menu-scrolled.png`; `F1/choice-cover.png`, third panel, where the unblanked menu is perfectly readable | Compare `F2/product.png` with `F3/dialog.png`: four of five runs gone. ADR 0089, "Consequences": "nobody can read the runs, the chosen one included" | seen | a user who, with the dialog open, can say how many runs exist |
| A7 | **There is no rule for a cover over a cover, and complex forms need one at once.** A select, a date field or a help popover inside a dialog is exactly that case. So are two desktop windows, a tooltip on a menu and a submenu. With one ground and one edge, two levels are two equal rectangles. **Fix:** define an order of levels (page, raised, menu, dialog, window) and what tells each pair apart. Prove it with a select open inside a dialog, and with two overlapping windows. | important | concept | no render shows it | ADR 0084 rejects a ground of its own and says it would win if "a cover had to stand over another cover"; that is also its "Revisit when" | seen in the ADR; the effect is inferred | a render of a select open in the dialog, readable in dark |
| A8 | **The seam is sold as the law of every page, but the pages already leave it.** The top bar is at the margin. The Brand title is at the margin. The benchmark table and its headings are at the margin while its prose is on the seam. On paper "Cable" sits on the seam and "Wi-Fi", its sibling, at the margin. The composition of slides and covers is outside it too. The seam works for claim and proof, and for name and text. **Fix:** make it the signature of the reading composition. Publish three or four official compositions on shared columns: reading, table or full width, tool (list and detail), opening. | important | concept | `F2/evidence.png`, `F2/brand.png`; `F3/print.png`, sheet 2; `systems/2026-12-24-data-foundations-3/table-1440-light.png`, "Desktop, NVMe" and "Sound" | Read at 1:1; ADRs 0086 and 0088 | seen | one rule, in one sentence, that predicts where each of these headings stands |
| A9 | **The column of names is a large empty reserve for most of the page.** In Evidence 528 px are kept for figures that occupy two rows. Below them the column is blank, and the right side is blank too. The text stays 512 px wide at every width from 1200 up. A tool that hangs on the seam gets less: Settings is a thin strip with labels far from the left edge. **Fix:** size the column by its content (names 12 to 16 rem; the wide one only where a claim of three or four lines exists). Give the free side to notes, contents, figures and tables. | important | composition | `F2/evidence.png`, `F2/settings.png`, `F1/evidence-1920.png` | Ink covers 5.9% of `evidence.png` at 1440, 4.3% at 1920, 2.0% of `settings.png` (`critic-a/m.py`). Free space right of the text: 330 px at 1440, 570 at 1920 | measured; the harm is partly taste | a reading test where the narrow layout is no slower to scan |
| A10 | **At 1200 px everything jumps, and the text narrows as the window widens.** From 1199 to 1200 in Evidence the seam moves 246 px (352 to 598), the line falls from 576 to 512, the margin goes from 18 to 56, and a claim of four lines goes from 58 to 138 px. At 895 px there is one column with 301 px unused beside it. No supported window class lies between 390 and 1440, so nobody is obliged to look here. **Fix:** let margin and names grow continuously between two bounds, keep one measure, and add 768, 1024, 1200 and 1920 to "What is supported". | important | composition | `F2/evidence-1024.png` against `F2/evidence.png`; no render at 1199 and 1200 side by side | Computed from `tokens/space.tokens.json`, `medium/narrow.tokens.json` and `context/product.tokens.json`; claim sizes from `type.tokens.json` (3.625 and 8.625 rem) | measured (computed) | a recording of a window dragged across 1200 with no visible leap |
| A11 | **The layout answers to the window, never to the space it is given.** The switch is `@media (width < 75rem)`. In a desktop application, a 600 px pane in a 1440 px window would still get 528 px of names and 56 of margin. A dashboard cell has the same problem. **Fix:** decide the composition by container, and keep the window for the page shell alone. | important | concept | no render shows a pane | `tokens/generated/armorer.css`, line 154 | inferred from the style sheet | a split pane rendered correctly with the tokens as they are |
| A12 | **There is no modular grid, so every page invents its columns.** The dashboard case cannot be laid out from the tokens: nothing says how wide two charts side by side are, or where a second column starts. In Product the second column starts at 958 px because the list happens to end at 902. **Fix:** a light grid under the compositions, for example 12 columns with a 28 px gutter from 1200 up, 8 and 4 below, with the seam falling on one of its lines. Try it on three pages before adding any token. | important | concept | `F2/product.png`; no dashboard render | `page.*` holds only margin, names, measure and widest. The system's rubric on generativity asks: "Can a new screen be made from the system with no new rule?" No | inferred | a dashboard of four charts and a table built from today's tokens alone |
| A13 | **Nothing exists under 14 px, so the scale is already leaking.** `icon.gap` is 8 px, the data tokens use 1, 2, 4 and 6, the edge gap is 2, motion uses 1, 4 and 10, and the audit carries a list of allowances. The needs are real: icon and word, badge, toolbar buttons, value and unit, dense cells. **Fix:** add two small roles, about 4 and 8 px (a seventh and two sevenths of a line; call them what they are). Give them to the inside of controls and cells, and keep the four big ones between things. | important | concept | `F1/choice-rows.png`: the 43 px row is refused because "7 is outside the set" | `F1` report, "The rows of a table"; `F2` report, "What it lets pass"; `data.tokens.json` | measured | a toolbar, a badge and a filter bar drawn with 14 as the least gap and still compact |
| A14 | **One density rules out the dashboard.** A table row is 57 px, so from y 236 a 900 px window holds 11 rows. At 43 px it holds 15. The compact table in the project's own reference folder shows roughly 18 with a toolbar and banners above. The rule "a second density when a product asks with a real case" is circular, because the case was never drawn. The user now names it. **Fix:** a compact mode for tables, lists and toolbars, of about 36 to 40 px a row by pointer, and never under 44 by touch. It changes the inside of controls only, not the distances between groups. | important | concept | `F1/choice-rows.png`; `data-foundations-3/table-1440-light.png`: 15 measures fill more than a screen | (900−236)/57 = 11.6; /43 = 15.4. Reference `form-live-cloudscape-compact`, rows counted on a reduced sheet | measured; what the user needs is inferred | a real monitoring task done as fast with 11 rows in view |
| A15 | **44 px is applied where its reason does not hold, and options pay more than that.** The 44 is a choice above the 24 of level AA that the ADR itself cites; the ADR accepts it "loses to 24 on the rows a view can hold". Choices stand at a 56 px pitch while menu entries stand at 44, so 12 px in each option answer nothing. Seven controls and three buttons take 1,420 px of height. **Fix:** make 44 the floor for touch and the default, 32 to 36 the floor for a fine pointer in compact. Let options stand at 44. | important | concept | `F2/settings.png`; `F2/product.png`, right column | "NixOS default" at y 290 and "Entry before" at 346 (`product-dark.png`); menu entries 44 apart | measured | an error rate on a mouse higher at 32 than at 44 |
| A16 | **The rule "twice around a group" makes dense views explode.** Starting from 14 the levels are 14, 28, 56, 112. A panel with sections, groups, fields and labels uses all four, and the largest is an eighth of the window. The law it cites comes from patterns of dots; the ADR says so. **Fix:** keep "at least twice" between groups on a page. Inside a panel start from 4 or 8, or let one hairline replace the outer level, as the ADR already allows. | important | concept | `F2/settings.png`: 112 px between each section; a complex form is not rendered | `space.part` = 7 rem; ADR 0081, "Risks" | measured; the effect on dense views is inferred | a 30-field form held in two screens under the present rule |
| A17 | **"Square everywhere" is taste presented as a consequence.** "A line of text ends square" would justify any corner; so would the curves of the artwork. The ADR keeps the shape by default, with no measure. The system already lets shape follow function: rings and node are round. **Fix:** keep square as the identity for rows, tables, fields, panels and page. State it as an aesthetic choice, and write the function rule: round means "one of a set" or "a mark". Add a radius token only if a trial of 0, 2 and 4 px on button, menu and dialog shows a gain. | important | concept | `F2/parts-2x.png`; `R/side-product.png` | `F1` report, "Shape": "the edge follows the block of text it holds; it is the default". `R` report: 2 px fell for "no reason", judged on route A's own wide sheet | seen; the preference itself is taste | a blind comparison where only the corner changes |
| A18 | **The three routes could not settle any single choice.** Each changed the place of the axis, the distances, the corners, the edges, the reading order and what covers, all at once. Choosing A for the seam also signed square corners, no veil and the blanking. The question put to the user was only "Which route?". **Fix:** hold A still and change one thing per sheet: (1) corner 0, 2, 4; (2) cover: blank, veil, own ground, shadow; (3) row 57, 43, 36; (4) names 528, 320, content width; (5) pressed: ground, double line. | important | concept | `R/side-evidence.png`, `side-product.png`, `side-covers.png` | `R` report, "Side by side": square / 22 or square / 8, 18, 40; distances 4 / 2 / 5; axis middle / left / left; three different dialog treatments | seen | a sheet from before the signature that isolates one variable |
| A19 | **Dashes are the loudest texture on the page, given to what does not matter.** Behind the dialog there are six dashed outlines, four rings and two buttons, around text already dimmed. Chosen radios stay solid there, so the group speaks two languages. Dashed boxes also commonly read as "drop here" or "empty slot". **Fix:** disabled is dimmed text and a dimmed solid edge. Use dashes only in forced colours. Under a dialog, dim the page as one thing and do not redraw each control. | important | execution | `F3/dialog.png` right; `F2/parts-2x.png`, "Behind an open dialog" | Count in the render; `F1` report: "it stays in forced colours, where a grey does not" | seen; the misreading needs users | a toolbar with ten disabled buttons that stays quiet |
| A20 | **Two signed decisions give the dialog two different edges, and nobody has drawn them together.** Shape says one line of 2 px, no veil. Motion says a line of 1 px, two more at 4 and 10, and a veil that fades. Motion's three concentric lines mean "new"; Shape's two mean "pressed"; a line with a gap means "focus". **Fix:** reserve parallel lines for motion's "this is new", which has the stronger tie to the artwork. That is one more reason to take them away from pressed. Render the dialog once with both rules, then choose. | important | concept | no render; `F3/dialog.png` shows Shape alone | `topics/design/space.md`, "Open points"; `topics/design/motion.md`, "The route"; `tokens/motion/constant.tokens.json` | seen in the documents | one render, signed, holding both |
| A21 | **The dialog replaces what it is about.** "Add a run" opens over the runs, so the user cannot check whether the run is already there. The error says "No run has this commit" and the commits are gone. The rule serves the seam before the task. **Fix:** for a short task tied to a list, a panel beside it or an inline form. For a confirmation, the centre. Let the kind of task choose the place. | important | concept | `F3/dialog.png` right | ADR 0089: the side option was rejected on driver 2, the seam, and "not drawn" | seen | a user who adds a run without needing the list |
| A22 | **On a phone the same heading keeps two distances.** "Machine" stands 28 px over its first field and "What is kept" 14 px over its first box. The rule explains it (one group has a name of its own); the eye sees a slip. **Fix:** one distance from heading to content, 14 or 28. | minor | composition | `F3/settings-390.png`, right half | Ink read at 1:1: "Machine" y 389 to "Name" y 444; "What is kept" 757 to "The median" 799 | seen | readers who notice nothing |

#### The seven real cases

| Case | Rendered? | What today's rules would do |
| --- | --- | --- |
| Product landing page | Partly: `F2/brand.png`, words only | No image, action or product screen is placed. The title already leaves the seam (A8) |
| Technical article and documentation | Yes: `F2/list-items.png`, `F2/voice.png` | The best fit. No place for contents, notes or navigation; code passes the measure to the margin, which works |
| Benchmark page | Yes: `F2/evidence.png`, `F3/print.png` | The case the system was built from, and its strongest |
| Dashboard with tables and charts | No | Fails on grid, density and small gaps (A12, A13, A14) |
| Settings panel | Yes: `F2/settings.png`, `F3/settings-390.png` | Clear and calm, but only for a handful of controls (A9, A15, A16) |
| Desktop application | No | No panes, toolbars, windows or stacking (A7, A11) |
| Complex form, context menu, dialog | Partly: a dialog of two fields, a button's menu | No select in a dialog, submenu, context menu at the pointer, or long form (A6, A7, A21) |

The foundations are proven on reading and on one small tool. "One set for every product" is a generalisation from those.

#### Measurable, taste, or only for people who use it

- **Measurable now:** A1 to A5, A10, A14, A15, and the counts in A9, A19 and A22. Most can become tests.
- **Taste:** square against 2 or 4 px, how empty a page may look, a shadow or none. The user may simply decide these, and the documents should say so.
- **Only people who use it:** whether the claim is tied to its proof by 14 px (the brief itself marks its insight as assumed), whether a pressed ring is read as chosen, whether blanked rows are taken for deleted ones, whether dashes read as disabled, and how many rows a real monitoring task needs.

#### My verdict for each decision

| Decision | Verdict |
| --- | --- |
| Seam in reading and evidence pages | Keep |
| Seam as the law of every page | Refine: one of several official compositions |
| Widths of names and measure, the jump at 1200 | Replace |
| Modular grid | Needs validation, on three pages |
| 14, 28, 56, 112 between things | Keep |
| No distance under 14 | Replace: add two small ones |
| One density | Replace: a compact mode for data and tools |
| Twice around a group | Refine: on pages yes, inside panels with a line instead |
| 44 px target | Refine: by kind of pointer |
| Square corners | Keep as identity, and say it is taste; radius tokens need validation |
| 1 px at rest | Keep |
| 2 px for hover, focus, open, error and covers | Refine: focus gets a form of its own |
| Double line for pressed | Remove outside forced colours |
| Dashes for disabled | Remove outside forced colours; needs validation if kept |
| No shadow | Keep as a preference, once the levels can be told another way |
| Cover on the page's ground | Replace |
| Blanking of groups | Remove |
| Dialog in the place of its subject | Refine: by task |

- **Character:** the figure that ends exactly where its proof begins, at 14 px, with names on the same line. The violet node at the end of a proof. Large numbers beside small honest text. Square, thin, unboxed groups. Space counted from the text. These carry Armorer and must survive. Double lines, dashes and blank holes do not carry it.

- **Runner-up:**
  - **Route C** has the strongest case for the tool. In `R/side-product.png` its list is wide, its two results stand on one line to be compared, and its dialog is unmistakably on top because the page recedes. Its dialog treatment can be taken as a principle without taking its corners.
  - **Route B** is the easiest to recognise with the name covered, and its near-or-far rule is the easiest to enforce.
  - For the cover, the strongest unchosen option is the raised ground or a ground of its own. ADR 0084 admits it "lifts" more in light and refuses it to avoid one new role.

- **Right as it is:**
  - Claim and proof at 14 px, results at 28: the pair is never confused in `F2/evidence.png`, `F3/cv.png` or `F3/cover.png`.
  - The four large distances and their names by role: I found no page where two neighbouring levels look the same.
  - The unit taken from the line: the reports admit it shows almost nothing against 4 px in a window. That is honest, and the gain across media is real.
  - The top bar at the margin (ADR 0086): steady between pages.
  - The control edge on the page: I recomputed Lc 58.9, above the 45 asked.
  - Forced colours: rest, hover, pressed and focus of the ordinary button and rings stay visible in `F3/states-forced.png`.
  - Text at 200%: the menu and dialog stay reachable in `F3/menu-text-200.png` and `dialog-phone.png`.
  - Hairlines between table rows: needed, quiet, and at the level of the reference `form-live-govuk-table`.
  - Against the level references, I judge the benchmark page to reach "good" (`form-brief-oxide-rfd`), not yet "excellent" (`form-page-distill`), which uses its width for a figure, its controls and its words together. The tool and the covers stay behind `form-interface-things` and `form-cover-things` on density and on levels.

## Brief B

You are Critic B. Write a letter B before each number of your findings (B1, B2). The project is `armorer/` in the worktree: work there, change nothing in it, and make any trial in `critic-b/` of the scratch folder (make it). Do not open `.ai-docs/reports/crits/2026-12-25-design-systems-space-and-shape-foundations-3*`: another reader writes there.

The request of the user, word for word (2026-12-25), who has reopened decisions already signed, those of the ADRs marked "Decided by: user" included, and asked not to be agreed with by default:

«Voglio riaprire una revisione critica delle foundations di Space & Shape di armorer/.
Ho la sensazione che alcune decisioni precedentemente approvate siano concettualmente coerenti e ben documentate, ma che la loro validità pratica sia ancora da dimostrare.
Autorizzo esplicitamente la rivalutazione delle decisioni già approvate, inclusi gli ADR pertinenti. Considerale ipotesi progettuali che possono essere confermate, modificate o superate.
Voglio una revisione indipendente e critica. Evita di difendere le decisioni esistenti semplicemente perché sono state approvate, e non assecondare automaticamente le mie perplessità.
In particolare voglio rivalutare quanto segue.
1. GRID & LAYOUT: La seam come principio compositivo. Le proporzioni delle colonne e lo spazio riservato ai titoli. L'utilizzo effettivo dello spazio disponibile. La flessibilità della griglia nei diversi contesti. Il comportamento responsive e i salti tra breakpoint. La possibilità di avere più composizioni ufficiali che condividano gli stessi principi e le stesse foundations. L'opportunità di introdurre una griglia modulare sottostante.
2. SHAPE & CORNERS: La decisione di utilizzare angoli squadrati ovunque. La solidità della motivazione che ha portato a questa scelta. La possibilità di introdurre radius token. La possibilità che la geometria dipenda dalla funzione, dalla dimensione e dalla natura del componente. Il rapporto tra geometria, identità visiva e usabilità.
3. BORDERS & INTERACTION STATES: Spessori dei bordi. Doppi bordi negli stati pressed. Bordi tratteggiati negli stati disabled. Rumore visivo prodotto da molti controlli simultaneamente. Distinzione tra hover, focus, pressed, selected e disabled. Coerenza tra le decisioni di Space & Shape e Motion.
4. SPACING & DENSITY: Adeguatezza della scala 14, 28, 56, 112. Necessità di distanze inferiori. Rapporto tra ritmo tipografico e spaziatura dei controlli. Possibilità di densità differenti. Applicabilità delle regole di raggruppamento alle UI dense.
5. ELEVATION & DEPTH: Assenza di ombre. Sovrapposizione delle superfici. Separazione visiva di menu, popover, dialog e finestre. Riconoscibilità della gerarchia dei livelli.
[...] Identifica eventuali assunzioni non validate, vincoli autoimposti, generalizzazioni e decisioni estetiche presentate come necessità funzionali. [...]
Voglio vedere le foundations applicate a casi reali: Landing page di prodotto. Articolo tecnico e documentazione. Pagina di benchmark. Dashboard con tabelle e grafici. Pannello delle impostazioni. Applicazione Desktop. Form complessi, menu contestuali e dialog. [...]
Per ogni decisione formulami una raccomandazione motivata: Keep, Refine, Replace, Remove, Needs validation. [...]
L'obiettivo è preservare l'identità distintiva di Armorer e assicurarsi che le sue regole siano sufficientemente flessibili, solide e giustificate per sostenere tutti i prodotti che dovranno utilizzarle.»

The work to judge: the space and shape foundations of Armorer, and the evidence they were accepted on. Read first `CLAUDE.md`, `.ai-docs/principles.md`, `.ai-docs/crit.md` ("The system rubric"), `.ai-docs/topics/design.md`, and the checklist of `.claude/skills/revisiona/`. Then:
- the reports `.ai-docs/reports/systems/2026-12-24-space-and-shape-foundations.md`, `-2.md`, `-3.md`, each with its folder and its `source/`; `.ai-docs/reports/directions/2026-12-24-space-and-shape.md`; `.ai-docs/reports/briefs/2026-12-23-space-and-shape.md`; `.ai-docs/reports/research/2026-12-23-landscape-space-and-shape.md`; the two crits `.ai-docs/reports/crits/2026-12-24-design-systems-space-and-shape-foundations*.md`;
- the ADRs 0007, 0056, 0061, 0072, 0077, 0079 to 0092, 0101, and any other they lean on;
- what is built: `tokens/` (the space, the shape, the measures of a page), their tests, `.ai-docs/code/tokens.md` and its parts.

Questions, each with evidence anyone can rerun:
1. What did the automatic audit of the pages measure: that a page follows the rule, or that the rule has the effect claimed for it (grouping read, control recognised, target hit, state told apart)? Read its code, not its description. What could it never have failed?
2. Which pages were the rules tried on, who chose them, and which of the seven real cases of the request were never tried? Did a page that did not fit change the rule, or was it changed or left out?
3. For each rejected alternative (corners with a radius, a finer or a coarser scale, a shadow or a raised ground, other widths, other forms of the pressed and disabled states): was it tried alone, with all the rest equal, or together with other choices, or never drawn?
4. Which reasons are a requirement with a source, which a constraint the project gave itself, which a taste written as a need, and which a generalisation from few cases? Open the source of each claim that leans on a standard or on a study, at its origin, as `.ai-docs/sources.md` says, and say whether it says what the ADR says it says.
5. The system rubric of `.ai-docs/crit.md`: each row PASS, FAIL, NOT SEEN or NOT APPLICABLE, with its proof. Do the tokens and the tests hold what the ADRs decided? Which decision has nothing that fails when it is left?

Say also what holds. No WebFetch, no long test: the unit tests of the project are not to be run by you, since the machine is shared; nothing written in the working tree.

## Reply B

- Given: the brief for Critic B, the user's request, the bar, the three rounds with their sources, the route, the brief, the research, the two crits, the ADRs and the built tokens. Not given: the author's verdict. The brief suggested no conclusion. I did not open the report `...foundations-3*` of 2026-12-25.
- Tools: Read, Bash, WebSearch, SubagentHandback. I changed nothing in the working tree and did not run the project's unit tests. My trials are in `critic-b/` of the scratch folder: `run/` is a copy of the third round's source, `src/` the sources I downloaded. I made one change to the harness copy: it serves pages over local http, because the browser could not read a hidden folder. The unmodified pages I reran (`product`, `network`, `settings` at 1440 px) pass as recorded.

Paths: `A/` = `armorer/` in the worktree; `S1`, `S2`, `S3` = `A/.ai-docs/reports/systems/2026-12-24-space-and-shape-foundations`, `-2`, `-3`; `D/` = `A/.ai-docs/decisions/`; `T/` = my scratch folder.

**In short:** the foundations are coherent and the token values are held well. Their practical validity is not shown. The audit proves that a page obeys the rules, never that the rules work. Three of the seven real cases were never drawn, and the other four only in part. The square corner has no decision record.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| B1 | **The audit measures conformity, not effect.** Its distance check reads its "right" values from the page's own custom properties, so it cannot prefer one scale to another. With the whole scale doubled to 28, 56, 112, 224 px, or set to 16, 32, 64, 128, the page still says "ok". The first round had already recorded `ok u-step` for the 4 px scale. So "32 of 33 pass" and "64 views, 1 failed" are no evidence for 14, 28, 56, 112. | important | `S3/source/src/measure.js`: `length()`, `known`, and the returned `set`. My run in `T/run/trials/mine.json`: `ok scale-16`, `ok scale-28`. `S1/source/trials/rejected.txt`: `ok u-step` | reproduced | An audit result that differs between two self-consistent scales for a reason other than ADR 0079 |
| B2 | **A table counts as one block, so table density was never audited.** I removed all cell padding and every row line from the benchmark page. Its rows fell to 28 px, its columns nearly touch, and the audit says "ok". Zero is always an allowed value, and cells are checked only when one wraps to two lines. This is the core of the dashboard case. | important | `measure.js`: `DRAWN` holds `table`; cells go only to `follows(cells)`. `allowed.json`: `"*": 0`. `T/run/v/tab.png`; run `ok table-zero` | reproduced | A judgment of `judge.py` that fails that page |
| B3 | **The checks do not tell selected from unselected, nor pressed from focused.** I drew every chosen ring and row exactly as at rest: "ok". The state check compares only rest, hover and pressed. In the design's own render, a pressed button and a focused one are both a double rectangle, and so are the two boxes. ADR 0092 names only the pressed ring against the chosen ring as a risk. `README.md` asks that "Keyboard focus, selection and errors remain distinct when shown together". | important | `S3/source/src/formed.py`: `STATES = ("rest", "hover", "pressed")`. `S3/states-light.png`, rows 1 and 4, columns 3 and 4. `T/run/v/prod.png`; run `ok chosen-as-rest` | reproduced | A check comparing all states in pairs, or blind readers naming pressed and focused correctly |
| B4 | **One token carries too many meanings.** `edge.active`, 2 px, means hovered, focused, in error, or over the page. Drawn twice it means pressed. It also marks a button whose menu is open. The weight says "something is active", and the reader must learn which from colour, offset or context. | important | `A/tokens/space.tokens.json`, description of `edge.active`; `S3` finding 5 | verified (tokens); inferred (confusion) | A trial with many controls in mixed states where people name each state |
| B5 | **The square corner was never decided against alternatives.** No ADR has an options table for corners. ADR 0080 leaves them to the routes, and ADR 0082 names the square only in "Risks". Its reason, "a line of text ends square", is an analogy, not a function. Corners of 2 px, half a line and a pill were sketched alone once, then dismissed as "no reason; the look of every other product; no line of text ends so". Sketch 3 had a written reason: "so the edge keeps its distance round the corner". The first crit said the square box fails the swap test. | important | `grep -n -i 'corner\|square' D/*.md`; `A/.ai-docs/reports/directions/2026-12-24-space-and-shape.md`, "Exploration" and route A, "Shape"; `A-wide-2.png` items 1 to 4; first crit, "Specificity" | verified | An ADR with corner options, drivers and the criterion each one loses on |
| B6 | **Three of the user's seven cases were never drawn, and the other four only in part.** Question 2 has the list. The page set came from the type route's content, plus pages chosen by the sessions that designed or judged the system. | important | `S3/source/trials/wide.json`; the pages in `S3/source/src/pages/`; the brief, "Deliverables" item 2 | verified | Renders of the missing cases |
| B7 | **What did not fit was removed or exempted.** The Mermaid diagram of the contributing guide was left out. The benchmark page uses 1 of the source's 29 entries, which the reports do not say. The free space beside the Product list is exempt as "any". Slides and covers are exempt from the distance rules, and the cover still fails. | important | `S3/source/src/build.py`: `mermaid` branch ("This trial leaves it out") and `network()`, `lines[: ends[1]]`; 29 `### 20` headings in `copy/network.md`; `allowed.json`: `.runs`, `.slide, .cover` | verified | Those pages rendered whole and judged |
| B8 | **The wide layout gives less room to reading as the window grows.** At 1199 px the reading column is 576 px and starts at x 352. At 1200 px it is 512 px and starts at x 598. One pixel moves the text 246 px and narrows it by 64. At 1440 px the reading column is 36% of the window, and the names column, 528 px, is wider than it. No other column ratio was drawn. | important | `A/tokens/space.tokens.json`, `medium/narrow.tokens.json`: 18+320+14 and 56+528+14. `T/run/v/jump.png` | reproduced | Trials of other widths, or a reason to narrow the reading text at 1200 |
| B9 | **Rejected alternatives were judged by the rule under test.** Rows of 43 px lost because "7 is outside the set and the audit refuses it". Gaps of 28 and 42 px lost while the space between results stayed at 28, though ADR 0083 says each would win if that space grew. A denser table was excluded by definition. | important | `S1.md`, "The rows of a table"; `S1/source/trials/rejected.json` and `rejected.txt`; `D/0083`, "Rejected" | verified | A comparison by task, or with the outer gap scaled too |
| B10 | **"Near over airy" is stated more strongly than its study allows.** Schroeder and Cenkci compare an integrated layout with a separate one, in learning material. They do not rank near distances. The project read a review, not the paper, and says so. The review gives 0.49 for maths and physics, and 0.24 for interactive figures. Beege and others (2019) tested three distances and found the best transfer at the medium one, in both experiments. No ADR mentions it. Their distances are centimetres, so this does not refute 14 px; it removes the claim that nearer is always better. | important | `T/src/tum.txt`, Table 1; `T/src/beege.txt`, abstract and Table 3 (doi 10.3389/feduc.2019.00086); `D/0080`, "Rejected", row "Air everywhere" | verified | A study with a monotone gain at interface distances |
| B11 | **"Twice" is an extrapolation.** Kubovy, Holcombe and Wagemans used dot lattices with ratios up to 1.59, and left out responses at 1.59 and above because of a floor effect. The value 0.001 at a ratio of 2 comes from the fitted curve. ADR 0081 admits that the law is from dots, but not that 2 is outside the data. Its other support, 11 of 21 pages, means 10 do not. The rejected 1.5 lost on arithmetic; no page was drawn with it. | important | `T/src/kub.txt` lines 551 to 606 and 694; `D/0081`, "Options", "Rejected" | verified | Observed data at a ratio of 2 with blocks of text |
| B12 | **ADR 0079 leaves out half of its sources.** Success criterion 1.4.8 is level AAA and says "Content is not required to use these values. The requirement is that a mechanism is available". The ADR makes it a fixed layout value, and ADR 0085 extends it to list items and proofs. Apple's table gives 44 and 28 pt for iOS, but 28 and 20 pt for macOS. The ADR cites only the phone, though the user's list includes a desktop application. The values may stand as a choice, not as what W3C or Apple requires. | important | `T/src/u148.html`, Note 1; `T/src/apple.json`, table "Default control size / Minimum control size"; `D/0079`, "Options", "Rejected" | verified | A line of ADR 0079 or 0085 that states both limits |
| B13 | **The published CSS advice does not follow the signed states.** `README.md` tells a product that a pressed button changes its ground and border colour, and that the first button's hover and press are a ground alone. ADR 0092 rejects exactly that. The same rules never use `--target-least`. The edge names are a known open point; a product that copies today gets the rejected form. | important | `A/README.md`, "Links and native controls": `.button:active`, `.filled:hover`, `.filled:active`; `A/.ai-docs/topics/design/space.md`, "Open points" | verified | The README rules rewritten, with a browser test of the forms |
| B14 | **Several signed rules have no check today.** Question 5 lists them. ADR 0080 promised, "once the tokens exist", a check for shadows and one for corners. The tokens exist and the checks do not. | important | `D/0080`, "Confirmation"; `A/tokens/space_test.go`; `A/.ai-docs/code/tokens/unheld.md`, "The space" | verified | A test that fails on a radius or a shadow |
| B15 | **"At most four lines of alignment" is no longer measured.** The first round printed the count without judging it. The later rounds dropped it, although `space.md` still states the limit. | minor | `S1/source/src/judge.py` prints `linesView`; no such field in `S3/source/src/measure.js` or `judge.py` | verified | A count in the third round |
| B16 | **"No shadow" is a taste, and the forced-colours reason does not support it alone.** CSS sets `box-shadow` to `none` in forced colours, so a shadow beside a border loses nothing there. ADR 0080 honestly lists it as a constraint of the user, and Main asks for flat controls. No version with a border and a shadow was drawn, though the first crit found that covers fell behind a reference that reads as on top "by a shadow this project refuses". | minor | `T/src/cca.html`: "box-shadow and text-shadow compute to none"; first crit, "Against the references" | verified | A render of border plus shadow, compared and rejected |
| B17 | **The four pressed forms cannot be checked again.** The report says four were tried side by side on five controls. I found only the chosen one in the renders and sources kept. | minor | `S3/`: images and `source/trials/` | verified | The files of the other three |

##### 1. What the audit measured

It measured that a page follows the rule. Of the four effects in your question:

| Effect | What was checked |
| --- | --- |
| Grouping read | Only that a listed group has twice its inner gap around it. The author writes the lists; in the third round five page lists also gained `by` fields that name the expected token. The only effect test was the grey bars, read by one AI critic per round. It worked: it caught the CV grouping that the audit had passed. It ran on few pages, and no person took part. |
| Control recognised | Not tested. The audit checks that a control has a border. |
| Target hit | Size and overlap of the boxes. Clicks were scripted; no person and no finger. |
| State told apart | Rest, hover and pressed differ in computed border. Nobody was asked to name a state. |

It could never have failed:
- a scale that is wrong but consistent;
- a table with no spacing;
- a selected control that looks unselected;
- a page pushed to one side of a 1920 px window (my run: `ok page-right`);
- unused space, column proportions, or too many lines of alignment;
- the noise of many bordered controls together.

It does catch what breaks its own rules, a radius and a shadow included. The key walks do catch a missing focus ring.

##### 2. Which pages, who chose them, what is missing

There are ten audited pages: product, network, contributing, settings, voice, brand, cv, two slides and a cover. Two specimen pages stand beside them, distances and parts. The first set came from the type route, by the brief. Settings began as a trial screen of the first crit. The sessions chose the rest.

| Case of the user | Tried? |
| --- | --- |
| Product landing page | No. `brand.html` is an opening: a title, a paragraph and three links |
| Technical article and documentation | In part: `contributing` without its diagram, and `voice`, two paragraphs and a short list |
| Benchmark page | In part: one of 29 entries, no chart. The data foundations drew charts later, in their own work |
| Dashboard with tables and charts | Never |
| Settings panel | In part: two fields and two groups of choices |
| Desktop application | Never |
| Complex forms, context menus, dialogs | In part: one dialog with two fields and one "More" menu with four entries. No complex form, no context menu |

So never drawn: the landing page, the dashboard, the desktop application.

When a page did not fit, both things happened:
- **The rule changed:** text is no longer trimmed (ADR 0090), the blanking rule (ADR 0091), and what stands under a title in Literata.
- **The page changed:** settings merged a group's name into its heading, the CV lost lines, the Product title was put on one line.
- **It was left out or exempted:** the diagram, 28 benchmark entries, the cover, the space beside the list.

##### 3. How each alternative was tried

| Alternative | How |
| --- | --- |
| Corners of 2 px, half a line, pill | Alone, as unaudited sketches in route A |
| Corners by function or by hold (22 px; 8, 18, 40 px) | Only bundled with the other choices of routes B and C |
| Scale 16, 32, 64, 128 | Alone, on two pages; "almost nothing shows" |
| A finer scale with small steps (4, 8, 12) | Never drawn as a system. Only 7 px in table rows, refused by the set |
| A coarser scale (two distances) | Only bundled, in route B |
| Raised ground for covers | Alone, on the menu. It lost on the signed meaning of a colour role, not on recognition |
| A shadow, with or without a border | Never drawn |
| A ground of its own for covers | Never drawn |
| Dialog at the side | "Not drawn", says ADR 0089 |
| Other column widths | Never drawn. Only the page hung left against centred, at 1920 px |
| A modular grid under the seam | Never drawn, never listed as an option |
| Pressed: ground, moved line, inversion | Reported as tried alone; no render kept |
| Disabled: anything but dashed | Never drawn in this work. It came from the colour foundations |
| Around a group: 1.5 times | Never drawn |

##### 4. What kind of reason each one is

- **Requirement with a source:**
  - Visible "sufficient surrounding space". The WCAG 3 Editor's Draft of 9 December 2026 says what ADR 0081 quotes. It is still "Developing" and gives no value.
  - A border rather than a shadow alone in forced colours.
  - Margins, text at 200% and reflow, as signed elsewhere.
- **Constraint the project gave itself:**
  - 44 px everywhere, the paragraph value applied to every text, and "twice".
  - One density, four distances only, one seam per page.
  - "Never told by a ground alone" for hover, and blanking whole groups under a cover.
- **Taste written as a need:**
  - The square corner "since a line of text ends square".
  - The dashed edge as the sign of disabled: the border survives forced colours, but the dash itself has no source.
  - The doubled line for pressed: a second signal is reasonable, this form is a choice.
  - No shadow, which is at least declared as the user's constraint.
- **Generalisation from few cases:**
  - "One rule in five media": the distance check exempts the slide and the cover, and a cover needs an exception (ADR 0077).
  - 11 of 21 pages for "twice"; learning material for "near over airy".
  - The 33 rem of names, sized for a claim of 138 px, then given to every Evidence page.

Sources against the ADRs:

| Source | Says what the ADR says? |
| --- | --- |
| WCAG 3 draft, blocks of content | Yes |
| WCAG 2.2, 2.5.5 | Yes, 44 px and the inline exception. It has three more exceptions |
| Understanding 1.4.8 | The 250% yes. That it is a mechanism, not a required layout: not said |
| Apple | Yes for the phone. The macOS row is left out |
| Kubovy and others | The law yes. The value at 2 is a prediction |
| Schroeder and Cenkci | The number yes, by a review. The use made of it goes further |
| Material 3 | Not verified: its page needs scripts |

##### 5. The system rubric

| Row | Verdict | Proof |
| --- | --- | --- |
| Fidelity | FAIL | Token values match the signed ones by reading `space_test.go`, but the CSS advice in `README.md` contradicts ADR 0092 (B13) |
| Completeness | FAIL | No component is built. In the design, selected, focused and error states are not compared with the others (B3). Links and ticked boxes have no hover or pressed form, as the third round admits |
| Generativity | FAIL | The dashboard, desktop application, complex form and context menu are undrawn. A cover needed an exception, and the data work needed gaps of its own: `data.group.gap`, 42 px, is no step of the scale |
| Accessibility | FAIL | Contrast has unit tests. Targets, groups and paragraph space have no test in the project, only in the report's scratch audit |
| Behaviour | NOT SEEN | Keys, scroll and 200% were tried on specimens only. A built menu and dialog, a finger, a screen reader and a second browser would show it |
| Words | NOT SEEN | I did not judge the copy. A pass with the rules of `/copy-scrive` would show it |

**Do the tokens and tests hold the decisions?** The numbers, yes: the four ratios, the widths, the media lists, and that the seam fits at 56 rem. The rules of use, no.

**Decisions with nothing that fails when they are left:**
- twice around a group (0081), and paragraph space in real pages (0079, 0085, 0090);
- targets of 44 px in use (0079);
- square corners, no shadow, a reason for each line (0080);
- names ending on the seam, and four lines of alignment (0080, 0082);
- the bar at the margin (0086);
- everything on covers: ground, blanking, place, scroll (0084, 0089, 0091);
- the pressed form (0092);
- no `page.*` value on a canvas (0088). The tokens still resolve there, and `A/.ai-docs/code/tokens.md` says "No code reads" the media list.

##### Runner-up

- **Scale:** a step of 4 px, with the line kept as a rule of composition. 28, 56 and 112 already stand on it. It adds 4, 8 and 12 for the inside of controls, dense tables and toolbars, where the work already needs values outside its set: `edge.gap`, the icon gap, the gaps of `data.*`. The project's own render says that in a window the line "shows almost nothing" against it. The line wins on one name across media, which semantic names over a 4 px base would keep.
- **Corners:** a small radius by role, for example 0 for rows, tables and page structure, and 2 to 4 px for what is pressed or typed in. It would tell a control from a ruled row by shape, which the square cannot do. It was never tried on a full page.
- **Layout:** two or three official compositions sharing the same tokens: the seam for proof, a wider one for tools and dashboards, a plain column for articles. Product already departs from Evidence with 20 rem of names, so the single composition is already two.

##### Right as it is

- The claim beside its proof at 14 px, with a wider gap to the next result: both bar tests paired each claim with its proof.
- Names by role (`within`, `next`, `group`, `part`): they survive a change of values, so the scale can still move before 1.0.0.
- Lengths and window widths in rem, which follow the reader's text size.
- A border, not only a ground or a shadow, on what covers: right for forced colours.
- The focus ring is checked with real keys, and a missing one is caught.
- The planted faults are real, and the reports state most limits openly, the failing cover included.
- The signed values are locked by a table and by relations between them, not by the table alone.
- 44 px is a sound choice for touch. The fault is in how the source is presented, and in applying it to the desktop without saying so.
- Space and motion agree that hover, pressed and focus are cuts. Their conflict on the dialog's edge is already written in "Open points", and still needs the user.

**Not verified:** Figma, the full text of Schroeder and Cenkci, Material 3, any real reader, a second browser, paper.

## Rebuttal of A15

### Sent to A

One part of your finding A15 is rejected, with the counter-evidence below. Withdraw it, or keep it with new evidence. The rest of A15 is accepted.

The part: "Choices stand at a 56 px pitch while menu entries stand at 44, so 12 px in each option answer nothing."

Counter-evidence: in `out/product.html` of the third round, built from `systems/2026-12-24-space-and-shape-foundations-3/source`, at 1440 px, `document.elementFromPoint` was asked at each pixel down the height of an option, 60 px from its left edge. Each of the first four options is 56 px tall and answers on 56 of 56 px ("NixOS default" from y 263 to 318, "Entry before" from 319 to 374). A click 2 px under the top edge of "Entry before" chooses it. The reason is in `src/page.css`: `.opt { padding-block: var(--space-within) }` on the `label` itself, so the padding is part of what answers. The script is `mine/src/hit.js` of the scratch folder.

What stands is that an option takes 12 px more than an entry of a menu, all of them live. Answer in a few lines: withdrawn, or kept with evidence that anyone can rerun. Change no file of the repository.

### Reply of A

**A15, the part on the 12 px: withdrawn.**

- **Why:** your evidence holds. I read `src/page.css`, lines 605 to 613. `.opt` carries `padding-block: var(--space-within)`, and in `src/pages/product.html`, lines 25 to 27, `.opt` is the `<label>` that wraps the input. So the 14 px above and below the line belong to what answers: 14 + 28 + 14 = 56. I read `hit.js` too and its test is sound. I did not run it again; the CSS and the markup are enough.
- **My error:** I measured the 56 px pitch from the render and inferred that the difference from 44 was dead. I never tested it, yet the row said "measured". Only the pitch was measured.
- **What A15 now says there:** "An option takes 56 px and a menu entry 44: 12 px more, all of them live. The cost is height, not a dead area." The fix "let options stand at 44" remains, as a choice of density and not the repair of a fault. The rest of A15 does not depend on this part.

**A related point, new and minor (A23, execution):** the specification sheet draws the opposite of what the product does.

- **Where:** in `systems/2026-12-24-space-and-shape-foundations-3/distances.png`, "Target", "As decided", the two dashed areas are about 45 px high (y 3973 to 4019 and 4045 to 4091), with about 26 px between them that belong to neither. The caption says that the dashed line shows what answers.
- **Cause:** `src/page.css`, lines 1270 to 1274. `.areas > .opt` sets `min-height: var(--target-least)` and `padding-block: 0`, which removes the padding that makes the product's options touch.
- **Effect:** someone who builds from that sheet makes options with a dead band between them.
- **Fix:** draw the two areas at 56 px, touching, as in `product.html`.
- **Refuted by:** a rule that says options stand apart. I read the y values from the image by eye, so they are good to a pixel or two.

I changed no file of the repository.
