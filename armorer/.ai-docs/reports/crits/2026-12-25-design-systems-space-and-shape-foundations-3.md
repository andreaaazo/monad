<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Crit of design-systems-space-and-shape-foundations-3, 2026-12-25

- Skill: /direzione-critica, asked by the user to reopen a signed work, and launched by the manager session on their behalf.
- Commit: `debb0a9b`, in the worktree `.claude/worktrees/space-and-shape-origins`.
- Work: `.ai-docs/reports/systems/2026-12-24-space-and-shape-foundations-3.md`, with its two earlier rounds, its brief, its routes and its ADRs.
- The verdicts are on rules. A picture or a page named here only explains a rule: it proposes no page and no component.
- Parts, in `2026-12-25-design-systems-space-and-shape-foundations-3/`: `critique.md`, the briefs, the replies and the rebuttal word for word; four sheets of renders; `source/`, the scripts, the trials and `measures.json`, every measure of this crit.

## Verdict

- **Revise.** No finding is blocking, but the edge of a dialog is still to be decided, and the rules on what covers, on density and on the one composition do harm in cases the user has now named.
- What holds is the idea: a figure ends where its proof starts, and distance makes the groups. What does not hold is making one page into the law of every product.
- Level: full, because the published names of the tokens are a one-way door. It is the third crit of this design, and the first of a new work: the user reopened it, so the limit of two (ADR 0016) does not count here.

## The register: the verdict on each rule

33 rules: 8 to keep, 10 to refine, 9 to replace, 1 to remove, 5 that need a trial with people or a drawing nobody made. The verdicts are provisional: they wait for the prototypes and for the outside evidence. All pixels are of the pages signed on 2026-12-24, in Chromium 159. *Judgment* marks what no measure of ours holds. The rule, who signed it, its first reason and what it beat are in "The register: the facts", under the same number.

**Replace and remove: where today's rule does harm**

| # | The rule | Verdict | The concrete case, and its measure |
| --- | --- | --- | --- |
| G2 | Column of names: 528 px, or 320 | **Replace** | A settings page: the widest name takes 188 of 320 px, and the names start at four different places, x = 188 to 289, under a bar at 56. On the contributing guide names of 62 to 342 px hold a column of 528, wider than the text it serves (512) |
| G5 | The jump at 75 rem (the names of the three widths stay) | **Replace** | A window dragged from 1199 to 1200 px: the text moves 246 px to the right and narrows from 576 to 512, the margin goes from 18 to 56, a claim from 58 to 138 px |
| G6 | One composition for every page | **Replace** | A pane of 600 px in a window of 1440, as in a desktop application, with the published style sheet: the text starts 598 px in, and 0 px are left for it |
| B4 | Dashes for what is disabled | **Replace**, but in forced colours | The product page with its dialog open: "Milliseconds" is truly disabled, "Entry before" is not, and the two are drawn the same: same ink, same dash. The dashed edge has the colour of a live one, Lc 58.9 for both, so what is off is as loud as what works |
| S5 | 57 px as the only row | **Replace** | A dashboard: from y = 236 a window of 900 px shows 11 rows whole; at 43 px it shows 15, a third more |
| S6 | One density | **Replace** | The same dashboard. The compact table of our own references shows 18 rows in a window of the same size, under a toolbar and two banners, with text of 14 px for our 18. That more rows help the task is a *judgment* until somebody tries it |
| D2 | What covers has the ground of the page | **Replace** | A menu or a dialog in dark: its ground and the page are the same `121319`, contrast 0, and the chosen row under it is lighter than what stands on top. Its edge has the colour of any control at rest |
| D4 | Behind a dialog, the ink and the dashes of what is disabled | **Replace** | The same dialog: six broken outlines stay in sight behind it, the loudest texture of the page. The text there has Lc 69.8 in light and 61.0 in dark, where reading asks 75: too faint to read, while every edge keeps its full strength |
| D6 | Nothing says what a cover over a cover is | **Replace** | A list opened inside a dialog, by today's rules: two rectangles with one ground and one edge, in both themes (`covers-blank-and-levels.png`, last row) |
| D3 | What a cover touches goes blank | **Remove** | The "More" menu: it erases the title "Unit of time", which it does not touch, at each of four window widths; with nothing erased it cuts no word at any of them. A dialog erases 14 words that stand outside it, two results among them. What speaks for the rule: with nothing erased, a dialog cuts four names at 1440 px. That is a reason to let the whole page recede, not to erase parts of it |

**Keep: the proof that holds it**

| # | The rule | Verdict | The proof, not the elegance |
| --- | --- | --- | --- |
| G4 | The top bar at the margin | **Keep** | On the seam it would jump by 208 px (598 to 390) between a page of results and one of the product. Drawn alone, both ways, in the first crit |
| B1 | An edge of 1 px on what answers | **Keep** | Lc 58.9 in light and 49.1 in dark, where 45 is asked. In forced colours a button with a shadow and no edge has nothing left around its words (`forced-colours-states.png`, last) |
| B5 | The focus ring, after a gap | **Keep** the ring, change the hover of the first button | Seven walks with real keys, run again: 0 failed. The ring is not at fault: hovered, the first button draws the same dark, light and dark, and only 4 px of size and a fill tell the two apart |
| B7 | No state told by a ground alone | **Keep** | A row under the pointer in forced colours: with the ground alone 0 pixels change, with the signed ring 146. On a native button the browser recolours the edge by itself, so there the rule is a safety |
| B8 | A line between rows only where distance misleads | **Keep** | In the four result tables the cells of one row stand 41 to 315 px apart, and the rows 36: with no line, distance says "column" |
| S1 | The blank line as origin of the distances | **Keep** | The unit test that counts the distances in lines, in five media, passes. In a window it gains nothing we can show: its own report says it "shows almost nothing that a step of 4 px does not". Keeping it there is a *judgment* |
| S4 | 14 px between a claim and its proof | **Keep** | Across to its proof 14 px, down to the next claim 36: its own proof is 2.6 times nearer. Two critics paired every claim rightly. No person was asked |
| S7 | Paragraphs one line apart | **Keep**, for prose | Held by a source, not by a trial of ours: W3C measures 250% of the single line, which is 26.5 px for Inter, and we give 28. W3C asks for a way to get it, so it is no law for a form or a panel |

Two more are kept in part: the measure of G3, since the longest line has 64 characters at 512 px and 72 at 576, under the 80 of WCAG 2.2, 1.4.8; and the names of G5, a *judgment*: they are few and in rem.

**Refine: right in kind, wrong in reach**

| # | The rule | What is wrong today, and its measure |
| --- | --- | --- |
| G1 | The seam | It serves a claim and its proof. As a law it already breaks: on paper "Cable" stands on the seam and "Wi-Fi", its sister, at the margin (`print.png`). It is the signature of a page that proves, and not more |
| G3 | The widest page | At 1440 px 330 px stay free at the right of the text, at 1920 px 570. Whether that is calm or waste is a *judgment* |
| B2 | 2 px for what acts now | With the menu open two boxes of 2 px in ink are in sight, and one alone has the focus. One weight says hovered, focused, in error, open and over the page |
| B3 | Pressed draws two lines | Five lines within 8 px on the first button. Its need is proved in forced colours alone. That it reads as "chosen" or as noise is a *judgment* |
| B6 | Chosen: node and raised ground | A row hovered, pressed or chosen has one ground, `FDFBFE`, and against the page its contrast is 0 in both themes |
| B9 | Space and Motion on a dialog | One line of 2 px and no veil, against three lines and a veil. The manager session leaves it open (finding 12) |
| S2 | Four distances and no other | 1, 2, 4, 6, 8 and 42 px are already in use beside the four, each as an exception |
| S3 | Twice around a group | 2 is outside the data of the study it cites, which stops before 1.59. A settings page of nine controls takes 1531 px |
| S8 | 44 px for what answers | An option takes 56 px and an entry of a menu 44, all of it live. Apple's own table gives 28 and 20 pt on macOS, which the ADR leaves out |
| D5 | A dialog stands on what it is about | "Add a run" hides four of the five runs, and its error says "No run has this commit" |

**Needs validation: nobody has seen the alternative**

| # | The rule | What is missing |
| --- | --- | --- |
| G7 | No grid of columns, no module | Never listed as an option. In Product the second column starts at 958 px only because the list ends at 902 |
| C1 | Square corners | All *judgment*, in both directions. Four sketches, on two buttons and a field, are all that was tried alone |
| C2 | No radius token | It follows from C1 |
| S9 | Canvases take smaller distances | One cover, and it failed the audit in each of the three rounds |
| D1 | No shadow | The user's taste, said as such. No version with an edge and a shadow was ever drawn, so nothing speaks against it or for it |

## First look

Written on 2026-12-25 before any report, brief, route or ADR of the space was opened. What
was seen: every render of `systems/2026-12-24-space-and-shape-foundations-3/` but
`dialog-forced.png`, `menu-forced.png` and `distances-390.png`; from the round before, where
the third has no render of the page, `evidence.png`, `evidence-1024.png`, `product.png`,
`settings.png`, `phone.png`, `product-390.png`, `menu-places.png`, `voice.png`, `brand.png`,
`list-items.png`, `states-light.png` and `parts-2x.png`; from the first, `evidence-1920.png`.
`distances.png` is a page of the system about itself, so its rules were read with it: this
look is not blind to the rules, only to their reasons.

**What it says.** A name or a number ends on a line that nobody draws, and its proof starts
there. Calm, exact, printed rather than built.

**To whom.** To somebody who reads one result at a time, sitting down. Not to somebody who
works in it for hours.

**What makes it different.** The large figure hung on the left of its sentence, and the
absence of any box, card or shadow around it. That image can be described to another person,
and `evidence.png` and `cv.png` are its best form.

What the eye met, before any reason was known:

1. The sheet is where it is at home. `cv.png` and `cover.png` are full and sure. On a
   window of 1440 px the same idea leaves the left third empty under the figures and about
   330 px empty on the right (`evidence.png`, `voice.png`); at 1920 px the page is a column
   in a field (`evidence-1920.png`).
2. The line moves from page to page: about x = 598 on `evidence.png`, `voice.png` and
   `distances.png`, x = 390 on `product.png` and `settings.png`, all at 1440 px. A line that
   is the principle of the composition is at a different place after one click.
3. The top bar, the title and the names hang on three different left edges. On
   `settings.png` nothing stands at x = 56 under the word Monad for the whole page.
4. The names of `settings.png` end on the line and so start at five different places
   (x = 192 to 289). They are read one at a time well; scanned top to bottom, as settings
   are, they have a ragged start.
5. The screens hold little. `product.png` shows five runs, three choices and two buttons in
   900 px. `settings.png` needs 1500 px for two fields, two pairs of choices and three
   buttons. Two radios of one question stand 56 px from line to line.
6. No render has a dense table with a chart, a sidebar, a toolbar, tabs, a tree, a window
   beside a window, a form of more than two fields, a menu on a point, or a submenu. The
   parts shown are the parts of a site that publishes results.
7. The edges of one row of `states-light.png` ask for a legend. At rest, hover, pressed and
   focus of the plain button are one line, a thicker line, two lines with nothing between
   the box and them, and two lines with a gap. Pressed and focus are told apart by the
   weight of an inner line. On the first button three of the four states have a double
   outline.
8. The dashes are louder than what they say. In `dialog-dark.png` the six controls behind
   the dialog are the only broken lines of the page, and the eye goes to them.
9. The dialog and the menu are a rectangle of the colour of the page with a 2 px grey line.
   In `dialog.png` the dialog reads as a framed part of the page beside the choices, not as
   something above it. In `menu-dark.png` the menu has the look of a fieldset. What covers
   is known from the rest being dimmed, and a menu dims nothing.
10. The square corners never stood out as a fault or as a merit: with rules this thin and
    a face this round, they read as neutral. The radios are round, so "square" already has
    an exception that nobody notices.
11. Distances are calm and the grouping is legible without a line on every page seen. Of
    all, this is the part that works at once.

## Against the references

The images are those of the brief, dated 2026-12-23, looked at beside the renders at 1440 px.

| Medium | Judgment, by a visible element |
| --- | --- |
| A page that proves | Reaches the level of `form-brief-oxide-rfd`, which hangs its names on the same kind of line. Behind `form-page-distill`, which uses the whole width for a figure, its controls and its words; ours leaves 330 px free |
| An interface | Behind `form-interface-things`: there the list, its groups and the open project share one window, and a chosen row is told from the others at a glance |
| A dense table | Behind `form-live-cloudscape-compact`: 18 rows in 900 px, where ours would show 11. Part of it is its text, 14 px for our 18, and the type does not change here |
| A small table | Level with `form-live-govuk-table`: one thin line between rows, and nothing else |
| What covers | Behind `form-home-linear` and `form-cover-things`: in both the sheet on top is known at once. In `dialog.png` ours reads as a part of the page with a frame |
| A sheet, a cover | The strongest: `cv.png` and `cover.png` are full, and could be of nobody else |

## Creative rubric

| Criterion | Judgment, at a place |
| --- | --- |
| Idea | Strong: a figure ends where its proof starts. Seen at once in `evidence.png`, "405 ms" |
| Distinctiveness | Strong where there is a large figure; ordinary in `settings.png`, in the menu and in the dialog |
| Specificity | The seam passes the swap test. The square box does not, and the first crit had said so. Dashes and double lines are specific, but to no idea |
| Fit | Right for who reads one result. `README.md` asks Product to show "The current task and the next available action": five runs in 900 px serve it, and a dashboard was never tried |
| Simplicity | Calm at rest. Not in `states-light.png`: rest, hover, pressed and focus of one button are told by the number and the weight of its lines |
| Coherence | Between media, high. Between Space and Motion, broken on the dialog: parallel lines mean "pressed" in one and "new" in the other |
| Craft | High on alignment and on type. Low on levels: in `menu-dark.png` what is on top is darker than a row under it, against `craft.md`, "in a dark theme a higher surface is lighter" |

## System rubric

| Row | Verdict | Proof |
| --- | --- | --- |
| Fidelity | FAIL | The tokens hold their signed values: the unit tests pass. The rules that `README.md` gives a button do not follow ADR 0092 (finding 15) |
| Completeness | FAIL | Hover, pressed and focus of a chosen row, two covers at once and a menu on a point have no render (findings 1 and 5) |
| Generativity | FAIL | The published values leave 0 px for the text in a pane of 600 (finding 2); a dashboard needs a second row and smaller distances (finding 4) |
| Accessibility | FAIL | Contrast of the edges, targets, keys and forced colours hold. A disabled option and a live one behind a dialog are drawn the same (finding 7), and hover hides the focus of the first button (finding 5) |
| Behaviour | NOT SEEN | Keys, scroll and text at 200% were tried on samples by the third round. A finger, a screen reader and a second browser would show the rest |
| Words | NOT APPLICABLE | The words are samples, and this crit judges rules |

## Findings

All are important but the last, which is minor. None is blocking: nothing unusable is published, since no component exists yet. Where a fix needs a drawing, the finding says what the drawing must show; the choice among drawings is the user's.

1. **What covers has no level of its own, and four rules repair it** (D2, D3, D4, D6). Concept. `menu-dark.png`, `dialog.png`; `covers-blank-and-levels.png`. The ground is that of the page, so the page is erased, dimmed and dashed to make the cover visible, and a second cover cannot be told from the first. *Fix:* an order of levels (page, raised, menu, dialog, window) and what tells each pair apart; under a dialog the whole page recedes as one thing; nothing is erased. *Cost to the character:* one more role of colour, and the end of "whole or blank", which the second crit counted as character. This crit does not: it protects a word, and it tells the reader that things were deleted. *Seen fixed:* a list open in a dialog, and two windows, in dark, named rightly by somebody new. Found by A (A5, A6, A7) and by the first look (9).
2. **One composition is the law of every page, and the pages already leave it** (G1, G2, G6, G7). Concept. `settings.png`, `print.png`, `evidence.png`. *Fix:* a few official compositions on the same tokens, the seam the one that proves; the column of names sized by its names; the choice made by the space a part receives, and not by the window. A grid of columns under them is tried, not assumed. *Cost:* a page of tools loses the seam; the figure and its proof keep it. *Seen fixed:* a dashboard, a pane of 600 px and a settings page drawn with no value of their own. Found by A (A8, A9, A11, A12), B (B6) and the first look (1, 2, 3, 4).
3. **At 1200 px the page jumps, and the text narrows as the window grows** (G5). Composition. `widths-and-critics.png`. Measured: 246 px. *Fix:* margin and names that grow between two bounds, one measure of the text, and 768, 1024, 1200 and 1920 px among the supported windows. *Cost:* none seen. *Seen fixed:* renders at 1199 and 1200 px that differ by a few px. Found by A (A10) and B (B8).
4. **The set refused what would have tested it, and one density follows** (S2, S3, S5, S6, S8). Concept. `choice-rows.png`: the row of 43 px fell because "7 is outside the set". `craft.md` already says "Density is a mode of the system, with its own values". *Fix:* keep the four between things; add small ones for the inside of controls and cells; a second density for tables and tools with a mouse, 44 px kept for a finger; inside a panel one line may stand for the widest distance. *Cost:* calm, on pages of tools alone. *Seen fixed:* the same dashboard at both densities, with one task timed. Found by A (A13 to A16), B (B9) and the first look (5).
5. **States share their signs** (B2, B5, B6). Execution. `states-light.png`, first button, hover and focus; last row, hover, pressed and chosen. The checks of the third round compare rest, hover and pressed, and never focus or chosen. *Fix:* the ring after a gap for focus alone; a hover of the first button that adds no light line; the raised ground for chosen alone. *Cost:* none. *Seen fixed:* every pair of states compared at 1:1, in three modes. Found by A (A1, A2, A3), B (B3, B4) and the first look (7).
6. **A remedy for forced colours became the look of a press for everyone** (B3). Execution. `states-light.png`, third column. *Fix:* the pressed ground with the edge of 2 px; the double line in forced colours alone. *Cost:* the third round's one rule for five controls. *Seen fixed:* a press on a phone that nobody takes for "chosen". Found by A (A4) and the first look (7).
7. **Dashes make what is off the loudest thing** (B4, D4). Execution. `dialog.png`, right. *Fix:* disabled is dimmed ink and a solid edge dimmed too; dashes in forced colours alone. *Cost:* none: the dash carries no idea. *Seen fixed:* ten disabled buttons in a bar that stays quiet, and "Milliseconds" told from "Entry before" behind a dialog. Found by A (A19) and the first look (8).
8. **The audit proves that the pages obey, never that the rules work.** Concept. "Did the audit measure the rule or its effect?" below. *Fix:* the line proposed in "Skill lines proposed", and beside each check one page that passes and fails its reader. *Cost:* none. *Seen fixed:* the audit fails when chosen is drawn as at rest. Found by B (B1, B2, B3), and by this session with the 11 variants.
9. **Three of the seven real cases were never drawn, and what did not fit was cut.** Concept. No landing page with real sections, no dashboard, no desktop application; one entry of the benchmark of 29, no diagram of the guide. *Fix:* the seven cases, with whole content, before any rule is signed again. *Cost:* none. *Seen fixed:* the prototypes. Found by B (B6, B7) and the first look (6).
10. **The choices were never made one at a time.** Concept. `side-evidence.png`: the three routes changed the line, the distances, the corners, the edges and the covers together, and the question was "Which route?". Gaps of 28 and 42 px fell with the outer gap standing still. *Fix:* one sheet for each choice, where nothing else changes. *Cost:* none. *Seen fixed:* those sheets. Found by A (A18), B (B9) and the facts of this session.
11. **Taste is written as a consequence** (C1, C2, D1). Concept. "A line of text ends square" would justify any corner, and forced colours take a shadow away without harm where an edge stays. *Fix:* say which is taste. Then try, alone, corners of 0, 2 and 4 px, and an edge with and without a shadow. Square stays unless a trial shows a gain. *Cost:* the square is part of how the covers look today; a corner of 4 px may cost some of it. *Seen fixed:* the user chooses between sheets that differ in one thing. Found by A (A17) and B (B5, B16).
12. **Two signed decisions give the dialog two edges** (B9). Concept. No render holds both. **To decide.** *Asked on 2026-12-25:* keep it open and decide it with the levels, after the prototypes (recommended); Motion wins; Space wins. *Answer:* it stays open and is decided with the levels, after the prototypes, which show both signed versions on one dialog (decided by the manager session on the user's delegation). Found by A (A20) and by the facts of this session.
13. **A dialog hides what it is about** (D5). Concept. `dialog.png`. *Fix:* the place by the kind of task: beside its list when the task needs it, in the centre for a confirmation. *Cost:* the first field leaves the seam. *Seen fixed:* a run added while the list is in sight. Found by A (A21).
14. **Sources are quoted for more than they say** (S3, S4, S7, S8). Concept. ADR 0081: 2 is outside the data of its study. ADR 0079: 1.4.8 asks for a mechanism, and Apple gives 28 and 20 pt on macOS. "Near over airy": a study of 2019 found the best transfer at the middle of three distances. *Fix:* the limits written in the ADR that keeps each rule. *Cost:* none. *Seen fixed:* the lines, read beside their source. Found by B (B10, B11, B12).
15. **The published advice contradicts the signed states.** Execution. `README.md`, "Links and native controls": pressed is a ground and a colour, and the first button changes by its ground alone; `--target-least` is never used. *Fix:* rewrite those rules once the states are decided again, not before. *Cost:* none. *Seen fixed:* a browser test of each form. Found by B (B13).
16. **Signed rules have nothing that fails when they are left.** Execution. No Go test names a radius, a shadow, a target in use, a group or a cover, though ADR 0080 promised two of them; `.ai-docs/code/tokens/unheld.md` says so. *Fix:* a test for each rule that survives this work. *Cost:* none. *Seen fixed:* each test failing on a planted fault. Found by B (B14).
17. **Minor, four small ones.** On a phone "Machine" stands 31 px over what it heads and "What is kept" 17 (A22). The sheet of targets draws two options 44 px tall and 28 apart, where the product's touch (A23). "At most four lines of alignment" is stated and no longer counted (B15). The other three forms of a press were not kept, so nobody can look again (B17).

## Skill lines proposed

Both change the work of a skill, and the manager session has no delegation for that: they **wait for the user's own yes**, and no skill was touched. Neither goes to `/revisiona` or to this skill, so neither needs a seeded case.

| Where | The line, word for word | The fault it would have caught |
| --- | --- | --- |
| `.claude/skills/sistema-progetta/SKILL.md`, "Role and bar" | "- A rule is proved by its effect, not by a page that obeys it: beside each check, the report shows a page that passes and fails its reader, and one that fails and serves them, or says that neither was looked for." | Finding 8: "ok" with what is chosen drawn as what is not, and 124 faults for rows of 43 px |
| `.claude/skills/direzione-esplora/SKILL.md`, "Role and bar" | "- A choice that a route only carries along, as a corner, an edge or a ground, is not signed with the route: the report names it, and it is asked alone, on a sheet where nothing else changes." | Findings 10 and 11: the square corner, a rule with no question and no ADR |

## Character

What must survive: the figure that ends where its proof starts, 14 px apart; the violet node at the end of the proof; large figures beside small honest text; groups told by distance, with no box; thin lines.

Double lines, dashes and erased parts do not carry it. The empty left column does, where a large figure stands on it, and nowhere else. The square corner may: nobody has shown it either way.

"Before and after" does not apply: this crit judges rules and changes none.

## Did the audit measure the rule or its effect?

It measured the rule. This was tried on the source of the third round, in the pinned Chromium 159, with one CSS line changed at a time (`source/effect.json`, `source/critics.json`).

| Change | What a reader loses | The audit |
| --- | --- | --- |
| The column of names at 46 rem: text starts past the middle of the window | the space | ok |
| The page pushed to the right side of a 2560 px window | the space | ok |
| The first button drawn as any other button | which action comes first | ok |
| Each chosen ring and row drawn as at rest (critic B, run again) | what is chosen | ok |
| A table with no padding and no lines (critic B, run again) | the rows | ok |
| The whole scale at 28, 56, 112, 224, or at 16, 32, 64, 128 (critic B, run again) | nothing, or half the page | ok |
| Paragraphs 24 px apart for 28 | hardly seen | 8 faults |
| Rows of 43 px for 57 | nothing, and a third more rows | 124 faults |
| A corner of 4 px on the buttons | nothing | 4 faults |
| Names set from the left | a taste | 5 faults |
| Each row 420 px high | the overview | 16 faults: here it does see the effect, through the distances |

`audit-rule-or-effect.png` shows eight of them, `widths-and-critics.png` the rest and the widths where the page changes. So "64 views, 1 failed" proves that the pages obey. It is no evidence for 14, 28, 56 and 112, nor for the square corner. The one test of effect was the grey bars, read by a model and by no person; it did find a fault the audit had passed.

**Were the pages chosen because they fit?** Not on purpose: the list comes from the brief, and it holds what the type route had used. The effect is the same. Ten pages, all to be read but two. Never drawn: a dashboard, a desktop application, a long form, a context menu, a landing page with real sections. What did not fit was cut: two diagrams of the contributing guide, 28 of the 29 entries of the benchmark, some lines of the CV; one cover never passed.

## The register: the facts

How to read "Signed": every ADR of the space but 0072, 0077 and 0090 says "Decided by: user". *Asked* means that the user got this choice as a question of its own; *in the sign-off* means that it came inside "sign the whole". Every question of form in the tables "To decide" of the brief, the route, the three rounds and the two crits was answered with the option recommended.

"Tried alone" means that one thing changed and the rest stood still. "On paper" means that no drawing of the loser is recorded.

#### 1. Grid and layout

| # | The rule today | Signed | Reason given then | What fell, and on what | Tried alone? | The evidence, opened again |
| --- | --- | --- | --- | --- | --- | --- |
| G1 | **The seam.** Names and claims end on an undrawn line, and what is read starts there, half a line on. One seam in a page | ADR 0082, asked as "Which route?" | The best page that proves: the claim beside its proof, first by the ranking of the visual critic | Route B: small text met before its claim, 368 px longer. Route C: "a tidy page with rounded corners". Not listed: a column grid, a module | **No.** The three routes changed unit, distances, alignment, corners, edges and covers together | `side-evidence.png`, `side-product.png` of the route. The critic ranked the routes before their corrections, and did not see the corrected ones |
| G2 | **The column of names**: `page.names` 33 rem, 528 px, in Evidence and Brand; 20 rem, 320 px, in Product and under 75 rem | ADR 0083, in the sign-off; 0086 for Product | 33 holds a claim of 138 px; 20 leaves room for a second column in the page of Product | "One seam for every context", on the room of Product. No other width is recorded | On paper | The widths follow from two pages: the network benchmark and the choice of a run. At 1440 px the seam is at x = 598 or 390 |
| G3 | **The measure and the widest page**: `page.measure` 32 rem, 512 px (36 rem, 576 px, under 75 rem); `page.widest` 90 rem, centred | ADR 0083, in the sign-off | 80 characters at most (ADR 0031); centred, a 1920 px window is not empty on one side | Hung left, by eye: "it passes the same audit" | Yes, `choice-widest.png`, one page at one width. The measure: on paper | Measured again: at 1440 px 330 px stay free at the right of the text, at 1920 px 570 |
| G4 | **The top bar at the margin** of every page | ADR 0086, asked | On the seam it moved 208 px from page to page | On the seam of each page; one seam for all | Yes, `top-bar.png` of the first crit | The render shows it. It adds a line of alignment that is "counted apart" |
| G5 | **Three widths**: `window.stack` 23 rem, a value stands over the next; `window.seam` 56 rem, the seam appears and tables unfold; `window.wide` 75 rem, wide margins and full claims | ADR 0087, asked, on the names alone | 56 is the first width where names, gap, measure and margins fit | Widths kept in the style sheet; two names. Other widths: none recorded | On paper | Rendered again: from 1199 to 1200 px the seam moves from x = 352 to 598, the text narrows from 576 to 512, the margin goes from 18 to 56, a claim of four lines from 58 to 138 px |
| G6 | **One composition for a page in a window.** Slides and covers are placed by their own composition | ADRs 0082, 0088; 0063 for the canvases | One hand in five media | None recorded | Not weighed | The pages already differ: the title of Brand and the wide tables stand at the margin, the rest at the seam |
| G7 | **No column grid and no module** | None | None: the brief asks "what does each medium align to", the routes answer with a line | Not listed as an option in any report. The brief dropped "Everything stands on the line", a vertical step of 28 px, which is another thing | Not weighed | The landscape names a grid of columns in 6 of 18 systems, 12 the usual number |

#### 2. Shape and corners

| # | The rule today | Signed | Reason given then | What fell, and on what | Tried alone? | The evidence, opened again |
| --- | --- | --- | --- | --- | --- | --- |
| C1 | **Square** for each control, row and cover; round for the ring of a choice and the node | No ADR of its own. ADR 0080 leaves corners "free, with a reason"; square came in with route A (0082) and the table "Shape" of the first round, in the sign-off | "A line of text ends square"; "the edge follows the block of text it holds; it is the default" | 2 px, half a line, a pill: "no reason; the look of every other product; no line of text ends so" | **In part.** Four small sketches inside route A (`A-wide-2.png`, 1 to 4), not audited, on two buttons and a field. By function (22 px) and by hold (8, 18, 40) only inside routes B and C | The same exploration drops 0 and 2 px in route C as "cut, habit". ADR 0082 gives the swap test as the proof of the square; the first crit says the square box "does not" pass it. Main has no line on corners; its dial Organic to Geometric reads 5 of 7 |
| C2 | **No radius token** | First round, in the sign-off | Square is the default | None recorded | Not weighed | 16 of 18 systems in the landscape round; Carbon ships square and keeps 4 and 8 behind a flag |

#### 3. Borders and states

| # | The rule today | Signed | Reason given then | What fell, and on what | Tried alone? | The evidence, opened again |
| --- | --- | --- | --- | --- | --- | --- |
| B1 | **1 px at rest** (`edge.rest`), on what answers and between rows | ADR 0083, in the sign-off | Distance alone does not say that a thing can be pressed | None recorded | On paper | Landscape: 1 px at rest in Atlassian, Primer, Elastic, Carbon |
| B2 | **2 px** (`edge.active`) for hovered, focused, in error, open, and over the page | The same | "What acts now" | None recorded | On paper | The same four systems take 2 px for selected and focus. None is cited for hover |
| B3 | **Pressed draws the line twice**, 2 + 2 + 2 px, with the pressed ground | ADR 0092, asked | A press told by a ground alone does not show in forced colours | The ground alone: forced colours. The line moved inside: a menu entry has one bar. The control turned over: it looks like the first button | **Yes**, four forms on five controls in three modes. Only the chosen one is kept as a render | `states-light.png`: pressed and focus are both a double box; pressed ring and chosen ring are near, a cost accepted in the ADR |
| B4 | **Dashed** (`edge.off`) for disabled, and for each control behind a dialog | Colour route and foundations (ADRs 0007, 0018), then 0083, in the sign-off | "It stays in forced colours, where a grey does not" | None recorded | Not weighed | It entered on 2026-12-20, when disabled text had the ink of secondary text. That ink got a step of its own the same day. CSS has `GrayText` for disabled text in forced colours, and the trial uses it |
| B5 | **Focus**: a ring of 2 px after a gap of 2 px, inset in a menu entry and in a row | ADR 0007 for the ink; first round, in the sign-off | It is told from a hovered edge | None recorded | On paper | Pixels of the first button, hover against focus: line 2, light 2, dark fill in both; the fill (`2C2D36`, `15161C`) and 4 px of size differ |
| B6 | **Chosen**: the violet node on a row, with the raised ground; a filled ring in ink on an option | ADR 0007 | One signal, at the joint | None recorded here | Not weighed | Rows hovered, pressed and chosen share one ground, `FDFBFE` |
| B7 | **A state is never told by a ground alone** | First crit, finding 9; `space.md` | Forced colours take grounds away | None recorded | The rule is the base of B3 | CSS Color Adjust 1: in forced colours the browser sets the grounds, and `box-shadow` computes to `none` |
| B8 | **A line between rows** only where distance says something false | ADR 0080, asked as the idea | In a table the cells of a row stand farther apart than the rows | Cards, tints, frames, on the count of 13 organizations | On paper | Seen on `choice-rows.png` |
| B9 | **Space and Motion**: hover, pressed and focus are cuts. On a dialog the two disagree: 2 px and no veil (0084); a line of 1 px, two more at 4 and 10 px, and a veil (0058) | ADRs 0058 and 0084, both of 2026-12-24 | Each inside its own work | Neither report weighs the other | No drawing holds both | `space.md` and `motion.md`, "Open points": the user has not chosen |

#### 4. Spacing and density

| # | The rule today | Signed | Reason given then | What fell, and on what | Tried alone? | The evidence, opened again |
| --- | --- | --- | --- | --- | --- | --- |
| S1 | **The unit is a blank line of the text** of the medium | ADR 0082, asked as the route | One rule in five media | A step of 4 px: "every tool and every developer knows it" | **Yes**, `choice-unit.png`, two pages | The report: in a window it "shows almost nothing that a step of 4 px does not" |
| S2 | **Four distances and no other**: ½, 1, 2, 4 lines; 14, 28, 56, 112 px | ADR 0083; the names asked, the closed set in the sign-off | Each is twice the one before, so "twice" is one step up | A fifth distance: "the audit refuses it" | Not weighed | Smaller values are in use beside it: `icon.gap` (8 px beside a text of 18), `edge.gap` (2), `data.*` (1, 2, 4, 6, and 42 between groups), 8 px over and under the words of a menu entry |
| S3 | **Around a group at least twice its widest inner gap**, or a line | ADR 0081, asked | WCAG 3 asks "sufficient surrounding space" and gives no value | 1.5 times: about 1.3 between letters. No value: nothing to check | On paper | Kubovy, Holcombe and Wagemans 1998: dots, 300 ms; answers at a ratio of 1.59 and over left out for a floor effect. So 2 is outside the data. WCAG 3, draft of 2026-12-09: "Developing", no value |
| S4 | **14 px between a claim and its proof**, 28 between two results | ADR 0083, asked | The claim must stand nearer to its proof than to the next claim | 28 and 42 px: the audit fails them, by S3, with the results left at 28 | **Yes**, `choice-gap.png`, but the outer gap stood still | Schroeder and Cenkci 2018, g = 0.63, read through a review: a figure and its text together or apart, in teaching material. Beege and others 2019 find the best transfer at the middle of three distances |
| S5 | **A row of a table is 57 px**: 14 over and under | First round, in the sign-off | `space.within` | 43 px, with 7: "7 is outside the set and the audit refuses it" | **Yes**, `choice-rows.png`, one table of five rows | Landscape: 1.55 to 2.67 lines; this is 2.04. In px 31 to 48 where text is 14 |
| S6 | **One density** | The user, at the start of the brief; ADR 0080 | "Dense means more information, chosen and ordered, not less air" | A second, "when a product asks for it with a real case" | Excluded before any drawing | Main: density is "the amount of information"; Evidence 5 of 7, Product 4, Brand 3 |
| S7 | **Paragraphs one line apart**, two in Literata; so every text of more than one line; no text trimmed, so a title stands two lines over its results | ADRs 0079, 0085 asked; 0090 approved | W3C's explanation of WCAG 2.2, 1.4.8 | 14 px and 42 px, as readings of the same rule; paragraphs alone | On paper | 1.4.8 is level AAA, and its note 1 says "Content is not required to use these values. The requirement is that a mechanism is available" |
| S8 | **44 px for what answers**; options stand 56 px apart | ADR 0079, asked | WCAG 2.2, 2.5.5; Apple's default | 24 px: under Apple's minimum of 28 | On paper | 2.5.5 is AAA; 24 is the AA floor (2.5.8). Apple's table gives 44 and 28 pt on a phone, and **28 and 20 pt on macOS**, which the ADR leaves out |
| S9 | **Canvases** take `space.next` between groups, a cover `space.within` | ADRs 0072 and 0077, approved | A cover has no room for 70 px | The rule of S3, for a cover | One cover | One cover failed the audit in each of the three rounds, and was left to its composition |

#### 5. Elevation and depth

| # | The rule today | Signed | Reason given then | What fell, and on what | Tried alone? | The evidence, opened again |
| --- | --- | --- | --- | --- | --- | --- |
| D1 | **No shadow** outside the artwork | The user, at the start of the brief; ADR 0080 | Depth "comes from space, line and tone" | A shadow, alone or with a border | Excluded before any drawing: none was ever drawn | Main keeps "glow and gradients" for artwork and "controls … flat". It has no word on shadows, and its dial Flat to Spatial gives Product 3 of 7, Evidence 2, Brand 6 |
| D2 | **What covers has the ground of the page** and an edge of 2 px in `color.border.control` | ADR 0084, asked | No new colour role | Raised ground: its token says "never under body text"; "it lifts a little more in light". A ground of its own: two roles more | Raised: **yes**, `choice-cover.png`, a menu in light. A ground of its own: on paper | Pixels in dark: page and menu `121319`, both |
| D3 | **What it touches goes blank**, a whole group or row | ADRs 0084, 0091, asked | A cut word touches the edge ("7.34 s" became "7.") | A band round the cover; nothing blank | **Yes**, `choice-cover.png`, third panel | In that panel the menu without blanks cuts no word: the heading and the first option of the group stay whole above it |
| D4 | **Behind a dialog** the page takes the ink and the dashes of what is disabled; no veil | ADR 0084, asked | The page is out of reach | A page that fades, only inside route B (28%) and route C (40%) | No | Behind it text is at Lc 61 to 70, where reading needs 75, by the ADR |
| D5 | **Places**: a dialog takes the place of what it is about; a menu hangs from the row of the first action and scrolls inside | ADRs 0089, 0091, asked | Reading starts again on the seam | Centred: the seam. At the side: "not drawn" | Centred: yes. Side: on paper | `dialog.png`: four of five runs are out of sight |
| D6 | **One level only**: nothing says what a cover over a cover is | ADR 0084, "Revisit when" | No page had one | A ground of its own "would win if a cover had to stand over another cover" | Not weighed | Desktop windows are a non-goal of the brief, so no case of two levels was drawn |

#### Which rules came from samples

The first round says that "the buttons, fields, menu and dialog shown here are specimens that prove the foundations. None is specified or signed", and the next two repeat it. These rules were decided on them all the same:

| Rule now in force | The sample it came from | Where it stands today |
| --- | --- | --- |
| Pressed draws two lines (B3) | five controls: two buttons, an entry of a menu, a ring, a box | ADR 0092; the description of `edge.active` and `edge.gap` |
| 2 px for what is hovered or open (B2) | the same controls | `edge.active` |
| Dashed for what is disabled (B4) | the disabled field of the colour foundations | `edge.off`; the CSS of `README.md` |
| 20 rem of names in Product (G2) | one page: a list of five runs with its options beside it | `tokens/context/product.tokens.json` |
| 33 rem of names in Evidence (G2) | one claim, "405 ms", at 138 px | `page.names` |
| A dialog keeps half a line inside its edge under 23 rem (G5) | a dialog of two fields, on a phone, at 200% | the description of `window.stack` |
| What covers: ground, edge, blanks, places, scroll (D2, D3, D5) | one menu of four entries, and that dialog | ADRs 0084, 0089, 0091 |
| 14 px on a cover between groups (S9) | one cover with two results | ADR 0077 |

Two more came from content and not from controls: 57 px for a row (S5), from a table of five rows, and two lines under a title (S7), from the benchmark page.

## The register: what each rule really is

*Nature*: functional with proof, taste, a limit we set ourselves, or a general rule from few cases. The verdict on each is in the first table of this report.

| # | What it really is | The case that strains it most | The trial that would confirm it or prove it wrong |
| --- | --- | --- | --- |
| G1 | A general rule from pages that prove a result. There it works at the first look | Desktop application | People find a sample size no faster than on a plain column |
| G2 | Two pages made into two numbers | Settings | A column sized by its names reads worse |
| G3 | The measure is functional; the empty sides are taste | Dashboard | A wide page that uses its sides reads worse |
| G4 | Functional, seen | Desktop application | None expected |
| G5 | What fitted, by arithmetic. At 1200 px the window grows and the text narrows | Documentation | A window dragged across 1200 with no jump |
| G6 | A limit we set ourselves, already broken by our own pages | Dashboard | One rule that predicts where each heading stands |
| G7 | An option never weighed | Dashboard | Four charts and a table laid out from today's tokens alone |
| C1 | Taste, written as a consequence | Form, menu, dialog | A blind comparison where only the corner changes |
| C2 | It follows from C1 | Form, menu, dialog | The same |
| B1 | Functional | Dashboard: many controls at once | A view of thirty controls that stays quiet |
| B2 | A general rule from few cases: one weight says four things | Form | People name each state with no legend |
| B3 | Functional in forced colours, taste elsewhere | Desktop application | On a phone nobody takes it for "chosen" |
| B4 | Taste with a weak reason: the edge has to stay, the dash does not | Form, dialog | A bar of ten disabled buttons that stays quiet |
| B5 | Functional; hidden by the hover of the first button | Form | Hover and focus told apart at 1:1 |
| B6 | Functional; the ground is shared with hover | Dashboard | A chosen row and a hovered one told apart |
| B7 | Functional, with its proof in the standard | None | None expected |
| B8 | Functional | Dashboard | None expected |
| B9 | Two signatures that disagree | Dialog | One drawing with both |
| S1 | A limit we set ourselves; it pays across media, not in a window | Dashboard | A medium where the line gives a wrong value |
| S2 | A limit we set ourselves, already leaking | Dashboard | A toolbar and a filter bar drawn with 14 as the least |
| S3 | Functional in kind; the number is our own, outside the data of its study | Form | A dense form whose groups are read at 1.5 |
| S4 | Functional in kind; seen to work | Benchmark | A reader ties a figure to the wrong text |
| S5 | A circular reason: the set refused what would have tested the set | Dashboard | A real scan done as fast with 11 rows as with 15 |
| S6 | A limit the user set, open to a real case, which is now named | Dashboard | The dashboard works at one density |
| S7 | Functional; the source asks for a way to get it, not for a layout | Form | None expected |
| S8 | Functional for a finger; stricter than its sources for a mouse | Desktop application | More errors with a mouse at 32 px than at 44 |
| S9 | An exception made for one cover | None of the seven | A second cover that fits |
| D1 | A taste, declared as such by the user | Desktop application | Levels read as well with no shadow |
| D2 | A limit we set ourselves: no new role | Dialog, windows | Somebody new says at once what is on top |
| D3 | A remedy for D2 | Context menu | Nobody takes a blank row for a deleted one |
| D4 | A remedy for D2 | Dialog | A truly disabled control told from one behind the dialog |
| D5 | It serves the seam before the task | Dialog | A run added with no need of the list |
| D6 | A hole | Desktop application | None: it has to be decided |

**Measurable, taste, people.** Measured here: G2 to G6, B1, B4 to B8, S5, S8, D2 to D4 and the audit. Taste, for the user to decide: C1, C2, D1, the empty sides. Only people can say: whether pressed is taken for chosen, blank for deleted, dashed for disabled, and how many rows a real task needs.

## Independent critique

- Level: full, because the names of the tokens are a one-way door.
- Critics: `.claude/agents/critic-visivo.md` (A) and `.claude/agents/critic.md` (B). Both replies reached this session after its first look and its facts, and before its numbered findings: the findings are not blind to them.
- Count A: 23 findings: 22 accepted, 0 rejected, 1 to decide; a part of A15 withdrawn after the rebuttal. Cost: 294,218 tokens and 4 minutes at the reply, 296,283 tokens at the end of the rebuttal.
- Count B: 17 findings: 17 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 336,129 tokens, 5 minutes.

### Brief

In `critique.md` of the folder of this report, "Brief A" and "Brief B".

### Reply

In the same file, "Reply A" and "Reply B".

### Verdicts

`bar 1` and `bar 2` are the two lines of "Skill lines proposed". SP is `.claude/skills/sistema-progetta/SKILL.md`.

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| A1 | Accepted, 5 | pixels read again: 2 dark, 2 light, dark, in both | `held:` SP, "every state of every component rendered": rendered, and compared with nothing |
| A2 | Accepted, 5 | seen in `covers-blank-and-levels.png`, first image | `held:` as A1 |
| A3 | Accepted, 5 | pixels read again: one ground for three states; contrast 0 | `held:` as A1 |
| A4 | Accepted, 6 | seen; five bands counted | `work:` a form tried in one mode and given to three |
| A5 | Accepted, 1 | pixels read again; contrast 0 | `held:` `.ai-docs/craft.md`, "in a dark theme a higher surface is lighter" |
| A6 | Accepted, 1 | rerun at four widths: 3 words erased by the menu, 0 saved; a dialog erases 14 and saves 4 names | `held:` `.ai-docs/craft.md`, "it covers a thing whole, or the page under it recedes" |
| A7 | Accepted, 1 | rerun: a list in the dialog, in both themes | `held:` SP, "A system, not a style guide" |
| A8 | Accepted, 2 | seen in `print.png`, sheets 2 and 3 | `held:` as A7 |
| A9 | Accepted, 2 | widths of the names measured; the share of ink run again on two of its three pages: 4.4% and 2.1%, for its 4.3 and 2.0 | `work:` one claim sized a column |
| A10 | Accepted, 3 | rerun: 1199 and 1200 px | `held:` SP, "A goal is met only on the renders, states and sizes where it was checked" |
| A11 | Accepted, 2 | rerun: `pane.html` with the published sheet, 0 px left | `held:` as A7 |
| A12 | Accepted, 2 | measured: 902 and 958. What a grid would give is not shown | `held:` as A7 |
| A13 | Accepted, 4 | read in the tokens | `held:` SP, "a one-off on one screen is a gap of the system" |
| A14 | Accepted, 4 | computed again; 18 rows counted at full size | `held:` `.ai-docs/craft.md`, "Density is a mode of the system" |
| A15 | Accepted, 4, but for a part | rerun: 56 of 56 px answer. The page has six fields and options and three buttons, not seven and three | `work:` a source for a phone given to a desktop |
| A16 | Accepted, 4 | measured: 1531 px. The effect on a long form is not shown | `work:` a law of dots given to panels |
| A17 | Accepted, 11 | read in the first round and in the route | `bar:` 2 |
| A18 | Accepted, 10 | seen on the three `side-*` sheets | `bar:` 2 |
| A19 | Accepted, 7 | counted again: six; computed styles equal | `work:` a sign of the colour round kept when its reason had gone |
| A20 | To decide, 12: it stays open | read in both topics | `work:` two designs of one day |
| A21 | Accepted, 13 | seen; 4 runs of 5 | `held:` SP, "The question of a sign-off names each cost": the ADR named it, and the seam won |
| A22 | Accepted, 17 | measured: 31 and 17 px from box to box | |
| A23 | Accepted, 17 | measured: 3974 to 4018 and 4046 to 4090 | |
| B1 | Accepted, 8 | rerun: two other scales, "ok" | `bar:` 1 |
| B2 | Accepted, 8 | rerun: "ok" | `bar:` 1 |
| B3 | Accepted, 5 and 8 | rerun: "ok" | `held:` SP, "a state no check reaches is named, never counted as passed" |
| B4 | Accepted, 5 | read in the token | `held:` as A1 |
| B5 | Accepted, 11 | searched in the ADRs: no options for a corner | `bar:` 2 |
| B6 | Accepted, 9 | the pages listed again | `held:` SP, "those left unchecked" |
| B7 | Accepted, 9 | read in `build.py`, lines 242 and 323; 29 headings counted | `held:` SP, "in whole pieces with every word on them" |
| B8 | Accepted, 3 | as A10 | `held:` as A10 |
| B9 | Accepted, 4 and 10 | read in the first round and in ADR 0083 | `bar:` 1 |
| B10 | Accepted, 14 | read in the review and in the study of 2019 | `held:` `.ai-docs/sources.md`, "never stands for it": a review stood for a paper |
| B11 | Accepted, 14 | read in the paper | `work:` a value outside its data |
| B12 | Accepted, 14 | read at W3C and at Apple | `work:` a table quoted by one of its rows |
| B13 | Accepted, 15 | read in `README.md` | `work:` the README waited for a component |
| B14 | Accepted, 16 | searched in the Go tests: none | `work:` a promise of ADR 0080 not kept |
| B15 | Accepted, 17 | read in the two versions of the judge | |
| B16 | Accepted, 11 | read in CSS Color Adjust 1; a shadow alone rendered in forced colours: nothing left | |
| B17 | Accepted, 17 | searched: no file | |

### Rebuttal

One part of A15 was sent back, "12 px in each option answer nothing", with a trial that shows 56 of 56 px answering. A withdrew it, and added A23. Word for word in `critique.md`, "Rebuttal of A15".

## Sources

Opened on 2026-12-25: WCAG 2.2, Understanding 1.4.8, 2.5.5 and 2.5.8; WCAG 3, Editor's Draft of 9 December 2026; CSS Color Adjust 1; Apple, Human Interface Guidelines, "Accessibility"; Beege and others 2019, doi 10.3389/feduc.2019.00086; Kubovy, Holcombe and Wagemans 1998 and the review 23 of the Technical University of Munich, from the copies critic B downloaded. Personal Brand, Main: Strategic Foundations, Visual Alignment, the selected direction, Color Specification. No line of Main speaks of corners, shadows or a grid.

Checks run: the page audit of the third round on 19 variants; the measures of `source/measures.json`; the contrast by Armorer's own formula; seven walks by keys, 0 failed; the unit tests of Armorer, passed; the fast checks of the repository, on this report.

Not verified: the full text of Schroeder and Cenkci; Material 3; paper; a finger, a screen reader, a second browser; any real reader. Whether somebody takes pressed for chosen, blank for deleted or dashed for disabled, and how many rows a task needs, only people can say.
