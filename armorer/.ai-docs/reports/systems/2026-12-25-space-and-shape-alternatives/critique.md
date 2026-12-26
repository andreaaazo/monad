<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# System of the space and shape alternatives, 2026-12-25: the critic's brief, reply and rebuttal

**Fictitious examples, made only to compare rules. Not the design of any product or component: every real design starts from its own problem.**

A part of `.ai-docs/reports/systems/2026-12-25-space-and-shape-alternatives.md`. It holds, word for word, what the critic was given and what it returned. Only the paths of the computer are changed, to `<worktree>` and `<scratch>`, and each heading of the reply is one level deeper. The verdicts are in the report. The critic read the draft and saw the pages of `f264cc99`: the lines, the numbers and the images it names have changed since.

## Brief

You judge a comparison of rules of space and shape. Work in <worktree> ; write nothing there. Put any crop in <scratch>/critic/ (create it). Never read armorer/../assets/. Run no long test. Do not write to other sessions.

THE REQUEST, as the user gave it (translated from Italian, shortened): "Critically and independently re-evaluate the Space & Shape foundations: grid and layout, shape and corners, borders and interaction states, spacing and density, elevation and depth. Show the foundations on real cases: product landing, technical article, benchmark page, dashboard with tables and charts, settings panel, desktop application, complex forms with menus and dialogs. Produce comparable HTML prototypes in light and dark, at several sizes. Compare the current solution with at least two truly different alternatives. Keep colours, type, icons and content still, so that single variables can be judged. Judge readability, density, use of space, hierarchy, accessibility, recognisability of actions, identity, coherence, adaptability. Separate what is measurable, what is aesthetic judgment and what needs real users. For each decision give a reasoned recommendation: Keep, Refine, Replace, Remove, Needs validation. Do not defend existing decisions because they were approved, nor please me automatically. Do not change foundations, tokens or decisions yet."
The pages are fictitious examples made only to compare rules, not a design of any product or component. Icons are missing in these images on purpose (their licence), so words stand in their place: do not report that.

1. FIRST LOOK, before any other file. Renders in armorer/.ai-docs/reports/systems/2026-12-25-space-and-shape-alternatives/ . Each sheet joins panes at their actual size, 1 image pixel for 1 CSS pixel, separated by 12 px, and labelled below: crop each pane to its size of use before you judge it (ImageMagick `convert`). Panes: landing, article, benchmark, dashboard, settings, desktop, form: A, B, C, each 1440 x 900. states, states-dark, states-forced: A, B, C, each 1440 x 1700. dialog-four-ways and -dark: A, B, C, D, 2 x 2, each 1440 x 900. windows-dark, dialog-forced: A, B, C, 1440 x 900. dialog-larger-text: A, B, C, 1280 x 800, text at 200%. lines-and-grounds: four panes of 1440 x 700. dashboard-narrow, article-narrow: A, B, C, 390 x 844. dashboard-widest: A, B, C, 2560 x 1440. jump-before, jump-after: C at 1199 and at 1200 px. mixed-settings, mixed-desktop: one pane each.
Write your three lines of the first look, and for each of the five themes which of A, B, C you would keep and why, before you open the report.

2. THEN the bar: armorer/CLAUDE.md, armorer/.ai-docs/crit.md, armorer/.ai-docs/craft.md, principles 19 to 21 of armorer/.ai-docs/principles.md, armorer/.claude/skills/revisiona/checklist.md ("What is seen"), and armorer/.ai-docs/topics/design.md with topics/design/space.md for the rules of today.

3. LAST the author's rationale: armorer/.ai-docs/reports/systems/2026-12-25-space-and-shape-alternatives.md . Its section "Independent critique" is not written yet. The sources of the solutions are in source/solutions/ beside the renders.

THE QUESTION: Find what is wrong. Each finding with evidence anyone can rerun: the image, the place in it, and what it shows; or the file and the line. In particular: is the solution of today shown fairly and at its best; is any alternative put there to lose; does the report claim what its images and measures do not show; is an aesthetic opinion presented as a measure, or the reverse; does a recommendation not follow from its evidence; does a sentence of the report not match what is seen; does it do what was asked, no less and no more? Give each finding a number, a gravity (blocking, important, minor), the evidence, the strongest defence of the author, and what would settle it. At most 14 findings, the gravest first. Return your first look, your choice by theme, and the findings, as your whole reply.

## Reply

**What I was given and what I was not.** I had the 23 image sheets, the bar, the report and its sources.
- I looked at every sheet before opening any other file. I cut 1:1 panes for the main sheets. The narrow, larger-text, forced and dark-states sheets I read as whole sheets.
- The bar and the report were then opened in the same batch, so the report was not strictly last. My first look and choices come from the images alone.
- I did not open the level references, run the pages in a browser, read `.ai-docs/agency.md`, or see the full-icon version.
- Nobody told me what to conclude. I wrote nothing in the worktree.

**Tools:** Read, Bash, WebSearch (not used), SubagentHandback.

### First look, from the images alone
1. It says: here is one set of plain technical pages drawn under three layout rules. A is rounded, with brackets and nested outlines. B is a familiar dense product interface with tiles and a grey veil. C is square, hangs on a line far to the right, and leaves large empty areas.
2. It speaks to someone choosing rules, not to a user of the pages. The banner and the plain content make that clear.
3. What differs most is where the content starts and how much fits. Corners are almost invisible at size of use. In C, menus erase whole rows, which looks like a rendering fault.

### What I would keep, by theme (chosen blind)
| Theme | Keep | Why |
| --- | --- | --- |
| Grid | **B** | On the landing, claim and proof sit side by side in the first window, with the next section in sight. The dashboard and the four-pane desktop hold together. C is the most recognisable on the article and the weakest on the dashboard. |
| Shape | **B**, narrowly over A | Small corners show what acts, without A's 12 px covers. Taste only. |
| Borders and states | **B for "chosen", C for "disabled"** | B's bar is unmistakable. A's bracket reads as punctuation. C's dashes are loud, but they are the only disabled state that still looks like a control. |
| Spacing | **B** | It has the clearest groups per screen. A is close behind. |
| Elevation | **B in light, A in dark** | B's veil and shadow are read at once in light. In dark, B's windows run together and A's outlines part them. C is last because of the erased rows. |

### Findings

**1. The recommended direction is not the one the rule tables recommend, and no kept image shows it with anything covering the page.** Important, concept.
- *Evidence:* Line 224 recommends "the lines, the states and the covers of A". The tables say other things:
  - Line 206 says "let a menu take the raised ground". That is B's rule. A's menu is on `surface.page` (line 132, `solutions/a/elevation.css`).
  - The dialog rows (lines 208, 216, 269) choose Motion's dialog. A's dialog differs: its inner line is `text.primary` where D uses `border.structure`, and it is centred where D stands at its subject.
  - Line 181 allows "only the line below" for disabled. That is B's form. The mixed pages show A's.
  - `mixed-settings.png` and `mixed-desktop.png` show no menu, dialog or window, no dark, and no narrow width. Yet covers and adaptability are where the report changes most.
  - The raised ground for covers was refused in the first round because its signed role is "never under body text" (`2026-12-24-space-and-shape-foundations.md:97`). The report proposes it again without saying so.
- *Author's defence:* It says "provisionally", "a check that the parts hold together, and not a fourth solution", and admits the parts were seen only at 1440 px in light.
- *Settles it:* One table listing which rule wins for each part. Then the mixed form with its dialog and menu, in light and dark, and the mixed dashboard at 390 px.

**2. Today's solution is not shown "in its best form": signed answers are missing, then counted as gaps.** Important, concept.
- *Evidence:*
  - Fault 4 says settings panes have "no composition of their own", marked "Silent". Line 164 calls today's rule "One composition for a page in a window". The second round has two Product compositions. `2026-12-24-space-and-shape-foundations-2/product.png` shows a list beside its settings panel, and `settings.png` shows a settings page. ADR 0086 keeps 20 rem "to leave room for a list and its settings side by side".
  - In that signed sample the chosen row also takes the raised ground (`foundations-3/source/src/page.css:855-857`, `.run:has(> input:checked)`). C drops it. In `desktop.png`, pane C, the chosen "border" row at (150,290) is `#F3F1F4`, the same as the row above it.
  - Line 131 says of a row under the pointer "no rule says it". The same signed lines draw it.
- *Author's defence:* `space.md` does not write these two things as rules, and line 296 admits C holds the author's reading.
- *Settles it:* Redraw C's settings, desktop and dashboard from `product.png`, restore the chosen ground, measure again, then restate faults 4 and 13 and the "Replace" on line 164.

**3. The gain of the grid is a wide-window gain, and the report hides that it disappears on a phone.** Important, execution.
- *Evidence:* The one-variable table (lines 61 to 72) is at 1440 px only. For 390 px, line 74 gives only whole solutions. `source/apart-390.txt` holds the missing rows:

| Change to C at 390 px | Words seen | Length | Words cut (C: 371) |
| --- | --- | --- | --- |
| grid of B | +1% | **+2%** | **397** |
| grid of A | 0% | **+16%** | 3 |
| spacing of A / B | +10% / +13% | −11% / −13% | 348 / 349 |

  - So all the extra words on a phone come from spacing. Line 165 still replaces the grid with "+27% of words" and no width named.
  - At 768 px, `measures.js` gives the article 134 words in A, 128 in B and 130 in C. B cuts 163 words over all pages, C 158 and A 8. "Against B" names sideways scrolling only "on a phone".
- *Author's defence:* It says "at 390 the gain shrinks", and the file is linked under Goals.
- *Settles it:* Put the 390 rows beside the 1440 rows, add 768 px, and limit the grid's claim to wide windows. Say which table form goes with the 12 columns on a phone.

**4. The bracket for "chosen" reads as a parenthesis, and the recommended mix makes it worse.** Important, composition.
- *Evidence:* In `mixed-settings.png`, crop `330x260+60+440` and enlarge three times. The bracket ends about 2 px before the K, so it reads "(Keyboards". `article.png`, pane A, shows "( What stands on each disk". In `desktop.png`, pane A, the bracket touches the window edge, about 20 px from "border". In segments it draws a second rounded line on the control's own edge. Lines 183 and 234 say none of this. The report calls the bracket "the most its own" and only asks whether it is read as "chosen".
- *Author's defence:* The meaning is left to a test with people. Line 183 recommends "a mark of the line", not the bracket by name.
- *Settles it:* Show the bracket and B's bar on the same mixed settings and desktop panes. Keep the bracket only with a fixed gap from the text, at least the 8 px of its own width.

**5. "D is calmer than C, and nothing vanishes" is false in the image offered as proof.** Important, execution.
- *Evidence:* In `dialog-four-ways.png` and `-dark`, pane D, the first three of six rows are blank under the menu, exactly as in C. `solutions/d/elevation.css` sets `--cover-blanks: 1` for menus. Line 207 removes this blanking, so D carries a rule the report rejects.
- *Author's defence:* The sentence is about the page behind a dialog, and D was built to change the dialog alone.
- *Settles it:* Say "nothing on the page vanishes behind the dialog; the menu still blanks rows", and add a pane with D's dialog and no blanking.

**6. Many "Measured" cells cannot be run again from what is delivered.** Important, execution.
- *Evidence:* Line 153 says "'Measured' can be run again". I found no command or output in the report's folder for:
  - 672 dashed strokes (fault 15);
  - 12 to 62 blanked words;
  - Lc 82, 55 and 28 behind the dialog;
  - 61 and 41.6 for cover borders.
  - The state tool and the outside study (0 of 12, 15 of 15, 91%) are only in two other branches, at `7eac2c74` and `2b5e8635`. Neither folder is in this worktree. The report says only the cases "must be delivered together". Line 286 adds that the tool is still re-measuring what the last commit changed.
- *Author's defence:* The commits are named and exist. I opened the study, and the facts I checked match it.
- *Settles it:* Deliver all the works together, or copy the raw outputs beside the report. Mark each number with its command, and refresh the state numbers on `f264cc99`.

**7. The veil comparison measures numbers the author chose.** Important, execution.
- *Evidence:* The "Measured" cell of line 208 gives C 82, B 55, A 28. Line 235 then lists "Behind its dialog the page still reads at Lc 55" against B. Those values follow from a 32% veil in B and a 76% veil in A (`solutions/{a,b}/elevation.css`). Swap the strengths and the ranking can reverse. The report owns up only to the 76%, and only for D. "As Motion says" also overreaches: `motion.md` signs a veil that fades, and mentions the colour of the page only "as in the trial". The study's 15 of 15 supports having a veil, not a pale one: in light it names one white veil, Salt's.
- *Author's defence:* 32% is a real published value (Material's scrim), and each solution was drawn as its own idea.
- *Settles it:* Compare both colours at matched strengths, or move the numbers to "Judgment" and drop that line against B.

**8. "Measured: no measure moves with the corners" is not a result.** Important, concept.
- *Evidence:* The measures count words, length, drawn sides and cut words, so a radius cannot move any of them. The 0% on line 70 is true by construction. The same row gives 0% to elevation, but `apart.mjs` opens the pages with no menu or dialog, so elevation was never exercised. The summary (line 19) then uses this to conclude the corners are "a choice of taste".
- *Author's defence:* The conclusion is modest, and the live tests on 7.1 million visitors support it on their own.
- *Settles it:* Write "these measures cannot see corners or covers", remove elevation from that row, and rest the corners on the outside tests and on judgment.

**9. Firm verdicts are given where the report says only people can answer.** Important, concept.
- *Evidence:* By line 153, a filled "People" cell means only a test can settle it. Yet dashed edges are **Replace** with "Whether a control with no line is understood as disabled" open (line 181). Quiet buttons are **Refine** with "still seen as one" open (line 178), and two densities are **Replace** with errors and speed open (line 197). The first two also collide. In `states.png`, pane A, a disabled "Copy the result" and a resting quiet "Show the log" are both bare words that differ in ink alone. The report admits this under "Against A" but does not let it touch the verdict.
- *Author's defence:* All verdicts are provisional, and B's line below is offered as another way.
- *Settles it:* Split each verdict: "Replace the dashes" can stand; "with no line" becomes Needs validation. If quiet buttons lose their edge, recommend only the line below for disabled buttons that have an edge.

**10. "Spacing" is not a single variable.** Minor, concept.
- *Evidence:* `solutions/b/space.css` also sets controls to 36 px on dashboard and desktop, against 44 px in A and C. So "spacing of B, +26%" mixes distances with a density that misses the signed 44 px target. The report warns of mixing only for the desktop case.
- *Author's defence:* Density is a spacing decision, and "Against B" names the 36 px.
- *Settles it:* One more row in `apart.mjs`: spacing of B with controls at 44 px.

**11. A's segmented control is misaligned, and the mix inherits its edges.** Minor, execution.
- *Evidence:* In `dashboard.png`, pane A, "Period" stands 2 px above "Workflow" and "Outcome". Its box starts at y=469 and theirs at y=471. The cause is a second edge round the group, which makes it 46 px high and not 44. "C, with the lines of A" in `lines-and-grounds.png` shows it too. The recommended alternative carries a visible fault that the report does not list.
- *Author's defence:* It is a slip in a throwaway page, not a rule.
- *Settles it:* Draw the group's edge inside the 44 px, then render again.

**12. "A never narrows it; B does once" leaves out the desktop case.** Minor, execution.
- *Evidence:* `ARMORER_JUMPS` in `measures.js` has no desktop entry. In the same file the desktop's text width falls in A from 608 to 596 px, and in B from 480 to 395 px, between windows of 1024 and 1280 px.
- *Author's defence:* A pane that gains a neighbour is not a page of text.
- *Settles it:* Add "on the six pages; the application was not swept".

**13. The kept images do not cover what was asked for dark and for sizes.** Minor, execution.
- *Evidence:* In dark there are only the states, one dialog and one desktop view. No landing, article, benchmark, dashboard or settings is kept in dark. At 390 px there are two cases, and no tablet width at all, although that is where C changes most (896 px). In `dashboard-narrow.png` the open menu hides the comparison of the tables, the main narrow difference.
- *Author's defence:* The index page shows every combination live, and the images are a selection.
- *Settles it:* Two more sheets: the dashboard at 390 px with no menu, and one page in dark at 768 px.

### Character that must survive
The line where names meet reading, on the article and the benchmark. The restraint: no tiles, no shadows needed. The violet node as the sign of a result, not of navigation.

### Strongest case for the option not chosen (B whole)
B shows the most words at 1440 px. Its "chosen" is the clearest and its dialog is understood at once in light. It has one coherent logic, where the recommended mix joins parts of two solutions and shows it. Its weaknesses here, the 32% veil and the phone tables, are parameters, not its idea. B was not put there to lose, but only its shell is used.

### Right as it is
- The 33 verdicts add up: 7 Keep, 11 Refine, 11 Replace, 1 Remove, 3 Needs validation.
- Fault 1 is true and well shown: 364 to 610 px is a move of 246, and the text goes from 576 to 512 px.
- The word counts of fault 2 (116, 204, 219) match `measures.js`. C shows fewer words in every case at 1440 px.
- Blanking under menus deserves "Remove". It is a signed rule, faithfully drawn, and it fails on dense tables.
- Same words, colours and type across A, B and C; no difference found beyond the declared colour roles.
- No token or decision was changed, the costs of A and B are stated, and "no person was asked" is said plainly.

Crops are in `<scratch>/critic/`: `m.png` for findings 4 and 11, `x3.png` for finding 5, `sprod.png` for finding 2.

## Rebuttal

To the critic:

One part of your finding 2 is rejected, and goes back to you once with its counter-evidence. All your other findings are accepted, two of them in part, so do not argue those again.

Accepted from finding 2: the chosen row lacked the raised ground, "no rule says it" about a row under the pointer was wrong (the description of `surface.raised` in armorer/tokens/theme/light.tokens.json names hovered and selected rows), and fault 4 must say that signed samples of a list beside its options and of a settings page exist.

Rejected: "Redraw C's settings, desktop and dashboard from `product.png`".
- Settings: the signed sample of a settings page is `settings.png`, not `product.png`. In armorer/.ai-docs/reports/systems/2026-12-24-space-and-shape-foundations-2/settings.png the title and what is read start on one line, and the names hang to its left, one column of settings and no panel beside it. Pane C of `settings.png` in 2026-12-25-space-and-shape-alternatives/ has the same composition: title and settings on the line, names (here the list of sections) to its left.
- Dashboard and desktop: `product.png` shows one list of runs with its options in a second column. It has no tile, no chart, no table with columns, no tree and no window of three panes. No rule of armorer/.ai-docs/topics/design/space.md says how those stand, so drawing them from `product.png` would be a new rule of mine, given to today's solution.

Read those three images and space.md again. Reply with one of two things: you withdraw that part, or you keep it with new evidence (the image and the place in it, or the file and the line). Nothing else, at most 150 words. Write nothing in the worktree.

Its answer:

I withdraw that part of finding 2: "Redraw C's settings, desktop and dashboard from `product.png`".

I looked at the three images and read `space.md` again, and the counter-evidence holds:
- **Settings:** in the signed `settings.png`, the title and the fields start at x=390 and the names end just left of it, in one column. Pane C has the same line at x=390, with the list of sections to its left. It already follows the signed sample.
- **Dashboard and desktop:** `product.png` shows one list with its options beside it. It has no tile, chart, tree or three-pane window. `space.md` gives no composition for any of these; its only mention is a chart's grid, as a line. Drawing them from `product.png` would add a rule to today's solution.
