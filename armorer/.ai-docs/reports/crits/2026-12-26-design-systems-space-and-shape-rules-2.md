<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Crit of design-systems-space-and-shape-rules, second round, 2026-12-26

- Skill: /direzione-critica, launched by the manager session on the user's explicit delegation.
- Commit: `96085dba`, in the worktree `.claude/worktrees/space-and-shape-rules`.
- Work: `.ai-docs/reports/systems/2026-12-26-space-and-shape-rules-2.md`, with its folder, ADRs 0142 to 0148 and `.ai-docs/topics/design/space.md`. It answers the 30 findings of `.ai-docs/reports/crits/2026-12-26-design-systems-space-and-shape-rules.md`.
- Parts, in `2026-12-26-design-systems-space-and-shape-rules-2/`: the renders, today and cured; `critique.md`, the briefs and the replies word for word; `source/`: `cure.patch`, on the source of the design, a check and two measures.

## Verdict

- **Ready with fixes.** Two blocking findings were found: the text of a dialog that is cut cannot be read by the keyboard (1), and what is cut looks whole (2). Both are drawn cured here. The manager session chose the fix of both, so they count as important, as `.ai-docs/crit.md` and the skill say.
- The three blocking findings of the first crit are closed, and the order of the lines holds in light, dark and forced colours. What fails is at the edges: the largest text in the smallest window, names that say more than their role, and checks that say more than they look at.
- Level: full, because published names of tokens are a one-way door. Second and last crit of the work. The manager session asked it whole and blind, and not only on the first findings. No third crit: this session reads again what changes, and only that.

## First look

Written on 2026-12-26 from the renders alone, and frozen before any rationale. The first crit and the `critique.md` of the design were opened only after the judgment was frozen. The ADRs and the report of the design quote some headlines of the first crit: they were read after the first look and after the first list of findings.

What it says: an instrument that states a fact and puts its proof beside it. There is no surface, no shadow and no round corner: everything is a line, and the weight of the line says what is happening (thin: at rest; 2 px of ink: in front, open, in focus; 3 px: pressed; three outlines: stop and answer).

To whom: to people who read, compare and check many values, and do not want to be led.

What makes it different: names end half a line before their text, so a page hangs on an axis inside it ("344 KB" against its proof), and a dialog is ringed three times instead of floating on a shadow. With the name covered, these two would be recognised; the table alone, with its white chosen rows and square buttons, would not.

What the first look did not see:

- what the violet dot after a sentence says;
- which of the three 2 px rectangles of an open menu is the focus;
- where the focus is when the dialog opens;
- that the menu at 320 × 256 goes on: it ends under a whole word, "Compare";
- why "Choice, chosen, disabled" keeps a dot of full ink while the tick beside it dims;
- why the pressed first button is a light box in `choice-order-light` and a dark one in `states-after-light`: two drawings of one rule.

## The questions of the manager session

| Question | Answer |
| --- | --- |
| The dot of "Choice, chosen, disabled" is in full ink | **It is an error, one rule drawn two ways** (5). The dot is a ground, and the rule of what is disabled changes edges alone. Drawn |
| "Destructive, confirmed": pointer and pressed differ by a line from 1 to 3 px. Is it enough? | **Yes.** The line has a contrast of 8.6 to 1 on its ground, by the formula of WCAG 2, and it is the same step as on every other control. What is wrong is beside it: the first button answers the pointer with its ground alone, 1.32 to 1 (16). Drawn |
| The token `color.border.layer` | **The role holds, the name did not:** it names every layer, and the ink is of one (7). Now `color.border.layer.front` |
| The first button that gives up its fill while what it opened is open | **It holds,** in light, dark and forced colours: it is told from the focus and from the pointer, and leaves one filled button in the form. "One for each task" had no meaning written (9) |
| The jump of 542 px at 1165 | **It can be reduced:** 337 px at 938, one width for the whole system, and nothing jumps at 1165 (6). Drawn |

## Against the references

Seen on 2026-12-26 beside the images of "Level references" of `.ai-docs/topics/design.md`, captured on 2026-12-23. No form is copied.

- **Reached:** Measures stands with `form-page-distill`: one claim, its proof beside it, one sign. The dialog has a form that none of the references has. The table of Files is as clear as `form-live-govuk-table`, and says more.
- **Behind:** Files at rest, against `form-interface-things`: there a list has one thing to read first, and is known at a glance. Here the first line was the word "Files" (10). With the cure it is level.
- **Behind:** the axis of a page that proves, against `type-owner-composition`. Both start the title on a line inside the page and leave its left empty; there the words of the bar stand on the same line, and a picture closes the left. Here, at 1440, the title starts at 598 px and the bar at the margin, so nothing answers the axis until the first claim. It is the signed form (ADR 0086), and it is not counted.

## Creative rubric

| Criterion | Judgment, at a place |
| --- | --- |
| Idea | Yes, and one can repeat it: the thickness of one line says what happens, and a claim ends where its proof starts. `states-after-light.png`; `measures-after-light-1440.png`, "344 KB" |
| Distinctiveness | Measures and the dialog, yes. Files at rest, no, until the cure: `files-now-and-cured-1440.png` |
| Specificity | The swap test fails on Settings: another name holds the same. Accepted there, since a form has no measure to show (ADR 0149) |
| Fit | Precise and quiet, as the brand asks: "keeps surfaces and controls quiet". It no longer touches "Sterile or generically corporate" where a page has its claim |
| Simplicity | One line, one shape of corner, no shadow. Nothing left to remove but the two boards that draw states by hand (4) |
| Coherence | Lines, type and node come from one idea. The two filled buttons did not answer the pointer in one way (16) |
| Craft | High in the tables, the cut of the columns and the outlines. It gives way at the edges: a ring over its neighbours (3), a menu that ends clean (2) |

## System rubric

| Criterion | Result | Proof |
| --- | --- | --- |
| Fidelity | FAIL | A board draws a dropped rule (4); values that the text does not give (12) |
| Completeness | FAIL | 25 controls in six states in three modes are drawn. Not drawn: a switch, a menu over a dialog in a page, the disabled first, destructive and quiet buttons (15) |
| Generativity | PASS, with a limit | The opening of Files was drawn with the signed forms and no new one. A menu under a field had to be placed by hand on four boards (14) |
| Accessibility | FAIL today, PASS on the cure | `source/layers-whole.mjs`: 16 faults in 80 views today, 0 on the cure (1, 2). Contrast: `states.py`, 0 faults on the cure in light, dark and forced colours, and on the design in light and dark, run by B |
| Behaviour | FAIL today, PASS on the cure | The same check, and `reach.mjs`. The focus once a removal is confirmed has no rule (15) |
| Words | NOT SEEN | The words of the example are of the example. "Copy to drawer 1" to "24" are filler for the longest menu |

## Findings

The type is one of three: measure, convention, judgement. L is this session, A the visual critic, B the critic of the system, M the manager session. In every image today is on the left, or over the cure.

### Blocking, with a fix the manager session chose

**1. The text of a dialog that is cut cannot be read by the keyboard after the first Tab.** Composition, measure. B; L had seen two scrolls one inside the other, and not the cause.

- Place: `dialog-text-now-and-cured.png`. Text at 200%: at 320 × 844 the last line of the question; at 320 × 256 all of it but the title.
- Evidence: the text scrolls only while the focus is on the title. Tab goes to the answers and never comes back, and the arrows on an answer do not move the text. `source/layers-whole.mjs`, `unread-by-keys`: 6 views, one of them at 100%. The first crit asked that the answers be reached, and they are; the text was not asked.
- Fix, **decided**: text that is cut is the first stop of Tab, with its ring 6 px from the letters. The arrows, Page Down and End scroll it; the next Tab goes to the answers.
- Cost for the character: none.
- Seen: `source/layers-whole.mjs`, 0 faults on the cure, and 6 again when `.says { overflow: clip }` is planted on it.

**2. What is cut ends on a clean edge, and looks whole.** Composition, measure. L and A for the menu; the new check for the dialog, which nobody had seen.

- Place: `menu-now-and-cured.png`, left: at 390 × 844, with text at 100%, a menu of 24 entries shows 11 and closes under the eleventh. At 320 × 256 with text at 200% it shows "Compare" for "Compare with…", and "Remove" is one of the three entries that are not there. `dialog-text-now-and-cured.png`, right, first: the title, a line, and five lines of text missing.
- Evidence: 21 of the 60 menus that are cut, in 100 views, end between two lines (`source/menu-cut.mjs`). The design rounds the cut to half of the tallest entry, and then moves the edge by up to 10 px to spare the words of the page behind. In the dialog a least height wins over the cut. `source/layers-whole.mjs`, `looks-whole`: 10 faults in 9 views.
- It breaks the text of the design itself: "so that it does not look whole" (ADR 0143), and "nothing cut looks whole" (ADR 0147).
- Fix, **decided**: the height is chosen among those that cut a line through its letters, never so low that the entry in focus is not seen whole. Where one entry alone fits, the head says "5 entries".
- The first cure of this crit was wrong, and the checks of the design said so: it hid part of the entry in focus, and its menu cut words of the page. The one here passes them.
- The check must be red on the drawings of today, and hold for every layer that can be cut: the manager session asked it, and `source/layers-whole.mjs` does it for the dialog, the menu and the long menu. The pane and the form are scrolled by the page, and it says so in its output.
- Cost: at 320 × 256 with text at 200% the cut goes through the last line of the title of a dialog, which is read by scrolling. On the phone the menu is 76 px shorter, and the tabs under it can be read again.

### Important

**3. The focus ring of a button in a row lies on the rows beside it.** Execution, measure. A.

- Place: `ring-in-a-row-now-and-cured.png`. The ring of "More" crosses the two blue lines and leaves the table by 3 px.
- Evidence: the ring is at 392 and 393 px, the line of the row at 395. The brief says that it "never touches a neighbour". `states.py` draws the button alone, so it cannot see it.
- Fix: a control that fills the height of its row has its ring inside, as a tab or an entry (ADR 0142 says it now). It also tells "in focus" from "open" on that button (17).
- Seen: the case of a button in a row, in `states.py` and in a kept render.

**4. The board that argues for the rule of the states draws the rule that was dropped.** Execution, measure. L, A and B.

- Place: `order-board-now-and-cured.png`, "Pressed" and "Focus, pressed": the first button is pale with a line of ink; a wrong field has lost its inner line. The ground is `E9E7EB` on the board and `41414C` on the sheet of the states.
- It is finding 12 of the first crit again, in the picture that a person signs from.
- Fix: the boards take the states of `after.css`, and `drawn.css`, which writes them a second time, goes away. The cure here only corrects it.

**5. A disabled choice of one keeps its dot in full ink.** Execution, measure. M, L, A and B.

- Place: `disabled-dot-now-and-cured.png`. `15161C` for the dot, `696772` for the tick beside it; in dark too. ADR 0146 wants what does not answer dim.
- Fix: the dot takes `color.text.disabled`. `states.py` gets an upper limit on the mark of what is disabled: today it asks only that the mark is there.

**6. A name jumps by 542 px at 1165, and it can be 337 at 938.** Composition, measure. M and L; the second part B.

- Place: `seam-938-now-and-cured.png`.
- Evidence: `source/facts.mjs`, and the sweep of `audit.mjs` on the cure: 336.7 px in Measures, 334 in Settings, both at 938. No text gets narrower, 101 views, 0 faults.
- Fix, **decided**: the column of the claims starts at `page.names`, 20 rem, from a part 53 rem wide, and grows up to `page.claims`, 33. It is one width for two pages, and the form that gives the page its character comes 227 px sooner.
- Cost: between 938 and 1165 px a long claim takes two lines.
- "Never narrower" is false for Files: at 1122 px the list goes from 1016 to 641 px, since its pane comes beside it. No word wraps. ADR 0145 says it now, and the sweep has to read the list too.

**7. `color.border.layer` names every layer, and its ink is of one.** Convention. **One-way door from 1.0.0.** M, L and B.

- Evidence: a window behind is a layer too, and it takes `color.border.control`. Who draws it will look for the edge of a layer, and will find the ink. By ADR 0013, decided by the user, a role that exists in one state is written with that state. Its words also leave out the window under its menu, which keeps the ink.
- Fix, **decided**: `color.border.layer.front`, "the edge of the layer that answers, and of the one it was opened from, and the line under its title". `front` joins the states of the grammar, as `disabled` has to.

**8. `edge.chosen` is worn by what is current, and not by what is chosen.** Convention. **One-way door from 1.0.0.** L.

- Evidence: three rows are ticked and one has the bar (`files-now-and-cured-1440.png`). The words of the token already say "The one that is current".
- Fix, **decided**: `edge.current`. The first crit kept that word away from `edge.attention`; it is free.

**9. "One filled button for each task", and nobody says what a task is.** Concept, judgement. B.

- Place: Files at 1440: "Add a face" and "Use for titles" are both filled at rest. The design refuses its runner-up for the open button because then two are filled.
- Fix, **decided**: a task is a part that stands alone, a page, a pane or a layer, and never two in the same one. No drawing changes, and it does not hang on the width of the window. A check counts the filled buttons of each part.

**10. With its name covered, Files at rest is close to anybody's.** Concept, judgement. L and A.

- Place: `files-now-and-cured-1440.png`, over. Of the four signs that ADR 0142 counts, the blue of the lines is hardly seen as blue at 1 px, and the names on their line and the node are only in the pane.
- Fix, **decided** as ADR 0149, with three conditions of the manager session: the title is what was measured, "24 files", half a line from its proof, which the node closes. On a phone the proof stays in the pane. The number is always true. There is one only when there is a real measure. Drawn: `files-now-and-cured-1440.png`, `files-cured-dark-and-forced-1440.png`, `files-cured-390-list-and-pane.png`.
- Cost: none at the first row, which stays where it was at 1440 and at 390. `audit.mjs`: 101 views, 0 faults.
- **To try with people.** That it is known sooner is what the drawings and this judgement say.
- Not drawn here: the page with a filter, empty, loading, and with a file that does not match.

**11. The checks say more than they look at.** Measure. B, and L for the third.

- `reach.mjs` never asks if the text can be read: with `.says { overflow: clip }` planted, 12 of 12 views, 0 faults.
- `audit.mjs` says "No word goes blank" and never reads a colour: with the text in the colour of the page, 19 views, 0 faults.
- The check of the menu that looks whole runs only on the long menu, and reads half of an entry and not the letters.
- `states.py` and `layers.py` take a program for the contrast that is not in the folder, and no command is written: nobody can run them again.
- Fix: `source/layers-whole.mjs` for the first and the third; the contrast of each text with its ground in the pages; the program and the commands in the folder. The first crit had the same class in its finding 19.

**12. Values and a decision that are drawn and not written.** Measure. B.

- The strength of the veil, 0.75 in light and 0.55 in dark, is only in `proposed.css`; the step of the ink of the layer in front has no line for light, dark and Brand.
- The dialog, which every product meets: 36 rem wide, 12 px from the window, its top, its least text. The weight 600 of what is chosen has no role of the type.
- `space.within-small` halves the distance between a label and its field, which ADR 0083, decided by the user, gives to `space.within`. The first crit decided the name; no ADR says the change.
- Fix: a line for each in the table of the values, or "left to the component"; the ADR.

**13. The plan leaves out a published interface.** Measure for the files, inferred for what the generator does. B.

- `internal/views/views.go` writes three components and a HEX of six figures, and `tokens/armorer.views.schema.json` asks for just that: the veil would reach a program with no alpha. Piece 4 names neither.
- Piece 5 gives the margin as a slope, and a dimension of the tokens holds one number. What it gives at 200% is not said.
- Fix: the two files in piece 4, and the form of the slope in piece 5, both tried on a copy.

**14. The same menu hangs in four ways on the boards, and the field that opens it does not say so.** Composition, measure. A.

- Place: `choice-dialog-light.png` of the design, third scene: 21 px from its field, and it cuts "The file is checked first."; `choice-corners-light.png`, 2 px; `choice-layers-light.png`, over its own field. The field keeps 1 px of grey and has no arrow. ADRs 0143 and 0147 ask 7 px, 2 px of ink and an arrow.
- Fix: the boards use the script of the page that places a menu, and the field has its open state in the sheet of the states. Not drawn here.

**15. Three cases a product meets first have no drawing or no rule.** Measure. B.

- The focus once a removal is confirmed: today it goes back to "Remove", the button of the thing that is no longer there. Fix: it goes to the title of what is left, or to the next row.
- A menu over a dialog, in a page: `z-index` 5, under the veil, 6, and the dialog, 7. It would open unseen.
- A switch, ruled round by ADR 0142; the disabled first, destructive and quiet buttons; a page in dark, and one in forced colours, under 1440 px.
- Fix: a rule for the first, a drawing for each of the others, or a line that says it is left to the component.

### Minor

**16. The first button answers the pointer with its ground alone.** Execution, measure. L, from the question of M. 1.32 to 1 between the two grounds, while the confirmation beside it draws a line, and in forced colours both do. ADR 0142 says that a control with no line gets one. Fix, drawn: 1 px inside it in the inverse ink. `filled-buttons-now-and-cured.png`. `states.py` loses an allowance.

**17. "In focus" and "open" are one drawing on a quiet button.** Composition, seen. A and L. With a menu open, three boxes of 2 px of ink stand together, and only the place says which has the keyboard. In a row, the fix of 3 tells them apart. Elsewhere it stays: one is 4 px outside the other, and forced colours give it another hue.

**18. Two drawings give way in forced colours.** Execution, seen. A. The entry that removes loses its double line when pressed, and the ring of a mark lies on the box of the pointer. Fix, drawn: `forced-small-fixes-now-and-cured.png`; `states.py`, 0 faults.

**19. Opening a menu moves its window by 1 px.** Execution, measure. A. `source/facts.mjs`: 190 to 189. Fix, drawn: the title takes the pixel its line gives back; 190 and 190.

**20. Values stand beside their names in two ways.** Composition, seen. A. On two boards the names start at the left, 500 px from their value in one. ADR 0145 says "everywhere". Fix: the list of the pages on the boards.

**21. The rules and the drawings differ in four more places.** Measure. B. The name of a chosen mark has the weight 400, and the rule says 600 for every control. The dialog stands 12 px from the window at 390, and `space.md`, "Open points", says the margin, 21. A board draws a form in a dialog, and ADR 0143 wants it in a pane. The words of `color.surface.pressed` hold a row, and a pressed row does not take it. Fix: the text or the drawing, one by one. A fifth, the line of a square mark, is corrected in `space.md`. The words of `page.names` also say one width of two uses.

**22. Two small faults of the sheets.** Execution, seen. L. The runner-up with corners of 2 px has its middle outline square; the heads of the sheet of the states stand 6 px to the right of what they name.

### Seen, and not counted

- The violet node has no meaning said in the page; "Remove" in a menu looks as the others until it is pressed; a pressed row has no ground. Each is a decision written in ADR 0142.
- `edge.attention` also draws the round mark at rest. The first crit decided the name, and its words say the exception.
- On a phone an open menu leaves three boxes with no name at its left. It covers its own rectangle (ADR 0143).
- The rows are all of one blue, `7883B2`: the change of tone in a reduced image comes from the reduction.

## Decisions

Asked all together to the manager session, which answered on 2026-12-26 on the user's explicit delegation.

| Question | Recommended | Answer |
| --- | --- | --- |
| 1. The name `edge.chosen`. **One-way door from 1.0.0** | `edge.current` | **yes** (8) |
| 2. The name `color.border.layer`. **One-way door from 1.0.0** | `color.border.layer.front` | **yes** (7) |
| 3. The jump of 542 px | the column that grows, 337 px at 938 | **yes** (6) |
| 4. What a task is | a page, a pane or a layer | **yes** (9) |
| 5. How Files opens | with what was measured on it | **yes, with three conditions** (10), ADR 0149 |
| The two blocking findings | the cures drawn here | **yes** (1, 2). The new check has to be red on the drawings of today, and hold for every layer that can be cut |
| A line for the bar of `/sistema-progetta` | in place of the one the first crit left open | **open:** only the user can say yes. No file was touched |

The line, word for word, in "Role and bar" of `.claude/skills/sistema-progetta/SKILL.md`. It would have caught 1, and it would have said that the check of 2 did not open the views where it fails. No case of `.ai-docs/evals/` can hold it yet: the renders of the project read "none".

> - Every layer is opened at each text size, in the narrowest and in the lowest window: each control inside it is reached, and all of its text is read, with the keyboard alone; a claim of an audit names the views it did not open.

## Character

What must survive the fixes:

- the claim that ends half a line from its proof, and the one node that closes it;
- the three outlines of a dialog;
- one line of ink in four thicknesses, square corners, no shadow;
- the bar of 4 px on the one current thing;
- the quiet table.

No cure answers with a frame, a tint or a second violet. The cure of 10 spends the node where the claim is, and takes it from the pane.

## Before and after

The first crit left 30 findings. Each was looked at again on the renders of this round, after the judgment was frozen.

| First crit | Now | Proof |
| --- | --- | --- |
| 1, blocking: the answers of a dialog leave the window | closed; the text did not follow (1 here) | `reach.mjs`, 0 faults; `files-after-light-320x844-dialog-t32.png` |
| 2, blocking: the page scrolls sideways | closed | 18 renders made again: no page is wider than its window |
| 3, blocking: "Add a face" seems to do nothing | closed | `files-cured-390-list-and-pane.png` |
| 4, the tools have no signature | in part, until ADR 0149 | 10 here |
| 5, 6, 7, 8: blue lines, the large title, the title on the line, names near values | closed | Files, Measures and Settings at 1440 |
| 9, one density | closed | rows of 44 and 36 px |
| 10, three names | closed; one has no ADR for what it changes | 12 here |
| 11, words and values not written | in part | 12 and 13 here |
| 12, the first button pressed | closed on the sheet, open on the board | 4 here |
| 13, "ticked" and "current" | closed; the name did not follow | 8 here |
| 14, 15, 16: the confirmation, the buttons and the field in forced colours | closed | `filled-buttons-now-and-cured.png`; `states-after-forced.png` |
| 17, 18: whose the menu is; "Remove the family" apart | closed | `files-after-light-390x844-menu.png`, `settings-after-light-1440.png` |
| 19, the audit says more than it looks at | in part: the same class again | 11 here |
| 20, where the focus goes | in part: not after a removal | 15 here |
| 21, 22, 23: marks, widths, the cut table | closed | the sheets; 1920 px; the table at 320 |
| 24, two things do not say what they do | closed in the pages, open on the boards | 14 here |
| 25, a landing and a panel | open, declared by the design | not drawn |
| 26, 27, 28: joined controls, the outlines, the focus under the head | closed | 320 px with text at 200%; `reach.mjs` |
| 29, the word for the edge of a mark | closed, in the words | "Seen, and not counted" |
| 30, lines that do not grow with the text | open, declared: to try with people | |

- **Better:** 22 of the 30 are closed, the three blocking among them; six are closed in part, and two are open and declared. The tools say what they are for.
- **Worse:** nothing that this round changed on purpose. The two boards that draw states by hand fell behind the rule.
- **The character held,** and the cure adds to it on the page that had the least.

## Independent critique

- Level: full, because published names of tokens are a one-way door.
- Critic A: `.claude/agents/critic-visivo.md`, for what is seen.
- Count A: 11 findings: 11 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 303,738 tokens, 4 minutes.
- Critic B: `.claude/agents/critic.md`, for the system.
- Count B: 16 findings, 17 rows: 16 accepted, 1 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 250,464 tokens, 6 minutes.
- Of the 22 findings here, one critic or both had 19. L alone had 8, 16 and 22; A alone 3, 14, 18, 19 and 20; B alone 9, 12, 13, 15 and 21. B alone had the cause of 1, and nobody the dialog of 2.

### Brief

Both briefs are in `critique.md` of the folder, word for word but for three paths.

### Reply

Both replies are there too, word for word.

### Verdicts

Each piece of evidence was run again on a copy of the source, or read in the file it names.

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| A1 | Accepted | The ring of "More" photographed again, in light and dark: finding 3 | `held:` `.ai-docs/reports/briefs/2026-12-23-space-and-shape.md`, "never touches a neighbour" |
| A2 | Accepted | 21 clean cuts of 60, by a script on 100 views; then `layers-whole.mjs`: finding 2 | `held:` `.claude/skills/sistema-progetta/SKILL.md`, "Each check it ran is reported whole": the check was there, and opened the long menu alone |
| A3 | Accepted | The two grounds read again, `E9E7EB` and `41414C`: finding 4 | `work:` a board that wrote the states a second time |
| A4 | Accepted | The positions are typed in `choices.css`; the third scene looked at again: finding 14 | `work:` the same boards |
| A5 | Accepted | The first look had said the same of the table; drawn and passed through `audit.mjs`: finding 10 | `held:` `.ai-docs/crit.md`, the swap test |
| A6 | Accepted | `15161C` and `696772`: finding 5 | |
| A7 | Accepted, for a button in a row | Outside a row the two stand 4 px apart: finding 17 | |
| A8 | Accepted | Drawn: finding 18 | |
| A9 | Accepted | Seen on the two boards: finding 20 | |
| A10 | Accepted | `facts.mjs`: 190, 189: finding 19 | |
| A11 | Accepted | Drawn: finding 18 | |
| B1 | Accepted | Run again at three sizes: after Tab, `scrollTop` stays 0 with Down, Page Down and End: finding 1 | `bar:` the line of "Decisions", "all of its text is read"; no case can be seeded, the renders read "none" |
| B2 | Accepted | Planted again: 12 of 12 views, 0 faults: finding 11 | `bar:` the same line |
| B3 | Accepted | `facts.mjs`: 1015.8 and 640.6 px: finding 6 | `held:` `.claude/skills/sistema-progetta/SKILL.md`, "Each check it ran is reported whole" |
| B4 | Accepted | No line of the report, of the ADRs or of `space.md` has the two strengths: finding 12 | `work:` a value drawn and not listed |
| B5 | Accepted | The same as A3 | `work:` the same |
| B6 | Accepted | `facts.mjs`: two filled at rest: finding 9 | `work:` a word of the rule with no meaning |
| B7 | Accepted | The same as A6 | `work:` a rule for edges on a mark made of a ground |
| B8 | Accepted | Planted again on four pages: 19 views, 0 faults: finding 11 | `held:` `.claude/skills/sistema-progetta/SKILL.md`, "Each check it ran is reported whole" |
| B9 | Accepted | `within-small` is named by ADR 0143 alone: finding 12 | `held:` `.ai-docs/README.md`, a decision gets its ADR |
| B10 | Accepted; the slope of the margin is written in the table, its form for the tokens is not | `views.go`, the schema and the plan read again: finding 13 | `work:` an output of the generator not named |
| B11 | Accepted | No program for the contrast in the folder; this run used the one B wrote: finding 11 | `held:` `.ai-docs/README.md`, "a render can be made again" |
| B12 | Accepted, and wider: the name goes too | ADR 0013: finding 7 | `held:` `.ai-docs/decisions/0013-the-grammar-of-names-gains-a-variant-slot-and-one-token-per-state.md` |
| B13a | Rejected, minor: `edge.attention` and `space.within-small` | Decided in "Decisions", 5, of the first crit; the words of the first say the round mark | |
| B13b | Accepted: `page.names` | Finding 21 | |
| B14 | Accepted | The mark, the weight, the 12 px and the board seen again; the first is corrected in `space.md`: finding 21 | |
| B15 | Accepted, for the dialog and the weight | No line of the report has them: finding 12 | `work:` values left in the source |
| B16 | Accepted | `facts.mjs`: 5, 6, 7, and the focus on "Remove": finding 15 | `work:` cases not opened |

### Rebuttal

None: the one rejected row is minor.

## Sources

- The work and its source at `96085dba`; ADRs 0009, 0011, 0013, 0083, 0086 and 0142 to 0148; the brief of 2026-12-23; `.ai-docs/crit.md`, `craft.md`, `critique.md`, principles 19 to 21, `topics/design.md`, `topics/design/space.md`; the tokens, `internal/views/views.go` and its schema. After the judgment was frozen: the first crit and the `critique.md` of the design.
- The Figma file *Personal Brand → Main*, known by the numbers of its pages, read only, on 2026-12-26: Visual Alignment, Strategic Foundations, the cards of Color Specification, Visual Exploration.
- The level references `form-page-distill`, `form-interface-things`, `form-live-govuk-table`, `type-linear-app` and `type-owner-composition`, captured on 2026-12-23.
- Renders: Chrome Headless Shell 159.0.8154.112, which `mise.toml` pins, driven by `shoot.mjs` of the design; the sheets joined with Pillow. The cure is `source/cure.patch`: `patch -p1` in a copy of the `source/` of the design.
- The check and the measures, each run with the path of a source: `ARMORER=<armorer> node source/layers-whole.mjs <source>`, the same with `facts.mjs`, and with `menu-cut.mjs`, which takes the size of the text too, 16 or 32. The first gives 16 faults on the source of the design and 0 on the cure, in half a minute.
- On the cure, the checks of the design: `audit.mjs`, 101 views, 0 faults; `reach.mjs`, 0 faults, with its one allowance; `states.py` in light, dark and forced colours, 0 faults.

**Not verified:** no person was asked, and ADR 0149 needs one. No real phone, screen reader or contrast theme of a system; no print; no view in Brand. `layers.py` and `kept.py` were not run again. The fixes of 11 to 15 and 20 to 22 are not drawn. Three renders of the design were not opened: `choice-disabled-dark`, `choice-layers-dark`, `measures-after-dark-1440`. The prototypes of the alternatives were not opened, as the request asked; a search showed a few lines of their report, and none is used.
