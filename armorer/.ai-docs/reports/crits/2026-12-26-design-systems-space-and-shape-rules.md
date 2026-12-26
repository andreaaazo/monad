<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Crit of design-systems-space-and-shape-rules, 2026-12-26

- Skill: /direzione-critica, launched by the manager session on the user's explicit delegation, for the visual quality and the use.
- Commit: `b17a926b`, in the worktree `.claude/worktrees/space-and-shape-rules`.
- Work: `.ai-docs/reports/systems/2026-12-26-space-and-shape-rules.md`, with its folder, ADRs 0142 to 0147 and `.ai-docs/topics/design/space.md`.
- Parts, in `2026-12-26-design-systems-space-and-shape-rules/`: `critique.md`, the briefs, the replies and the rebuttal word for word; the renders; `source/`, the trial pages of this crit and its measures. They read the source of the design.

## Verdict

- **Revise.** Three blocking findings, all reproduced: with large text the answers of a dialog leave the window (1), an open menu makes the page scroll sideways (2), and on a phone "Add a face" seems to do nothing (3).
- The order is better than today's, and the character is weaker: without the name, only one page of four would be known as Armorer (4). A cure is drawn here and keeps the measures of the design.
- Level: full, because published names of tokens are a one-way door. First crit of this work.
- Two decisions of this run have their ADR: one density (0144, written again) and the blue line (0148).

## First look

Written on 2026-12-26 from the renders alone, before the report, the ADRs and the names of
the tokens were opened. The sizes the design did not keep (320, 768 and 1920, and the text
at 200% on each page) were made again from its source.

1. **What it says.** "Everything here is in order, and nothing here is mine." It is a
   careful, dry tool, easy to read, with large text and square boxes, where each number
   stands in its column.
2. **To whom.** To a technician who has already chosen it. It does not say what it is for,
   whose it is, or what to look at first.
3. **What makes it different.** Two things only. On Measures, from 1200 px up, a claim ends
   at the edge of its proof, with a large figure and one violet dot: it is the only image I
   would remember tomorrow. Around a dialog, three outlines one inside the other look like a
   plate, and like the name. Files, Settings and the windows have neither.

**Without the name.** Measures at 1440 I would recognise. Files, Settings, the windows, and
every page under 1200 px I would not: they could be Carbon, GOV.UK or a good wireframe. Change
"Face" to "Invoice" and Files holds the same. The tools of today, in the "before" renders, are
clumsier and slower to read, and yet they are more of this house: the titles that hang on the
axis, the violet dot beside the chosen row. The new ones gained order and lost the signature.

**What struck the eye, page by page.**

- Files, 1440 light and dark: twenty rules of the same grey, "More" fourteen times in the
  weight of the names, and a title of 30 px. The eye finds no first thing except the two
  black buttons, which say the same strength.
- The menu, 1440 and 390: a clean box that floats eight pixels away from its row. At 390 it
  opens upward, over three other faces, and nothing ties it to Inter.
- Forced colours: "Save", "Remove the family", "Add a face" and "Compare" are the same
  button.
- Settings, 1440: "Save" and "Remove the family" are neighbours, one step apart.
- Settings, 390 and 320: the control of three options breaks in two rows, as a step.
- 1920: Settings is a column of 512 px, and half the window is empty with no reason shown.
- 200% at 390: orderly, and very long; the tabs break in two rows and the chosen one loses
  the line it sits on.
- The states sheet: clear, one by one. The pressed state is the strongest thing on the page.

## Against the references

Looked at beside the renders at 1440 px. The images are outside the repository, with the origin and the date of each.

| Reference | Reached | Behind |
| --- | --- | --- |
| `form-interface-things-2026-12-23` | the calm, and one sign for the current thing | there the title of the page is the largest thing, and the groups have a colour of their own. In Files a title of 30 px, the tools and the rows weigh the same |
| `form-live-govuk-table-2026-12-23` | the table to compare: figures in a column, a head in a quieter ink | there the rows are the only lines of the page. In Files the lines of the rows, the edges of the marks and the edges of the buttons are one grey |
| `form-app-cloudscape-table-1440` | the row to act on: the mark first, the action last, 14 whole rows for its 12, with a larger text and no banner over them | there the action of a row is three dots, a sign. Here it is a word like the name of a face, 14 times |
| `form-app-github-issues-1440` | the bar under the current tab | the same bar, so it is a convention and says nothing of whose tool it is |
| `type-linear-app-2026-12-23` | nothing to compare in a tool | its layer stands out in the dark at once. So does ours, by its line: this holds |

Ordinary to good in the tools, good in Measures. What would raise it is finding 4.

## Creative rubric

| Criterion | Judgment, at its place |
| --- | --- |
| Idea | One line of ink that grows. It is a grammar of states, and it is seen in `states-after-light.png`. In a page at rest it is one bar of 4 px, `files-after-light-1440-menu.png`, the row Inter |
| Distinctiveness | Strong in `measures-after-light-1440.png` from the figure to the node, and in the three outlines of `files-after-light-1440-dialog.png`. Weak in Files, Settings and the windows |
| Specificity | Measures passes the swap test. Files, Settings, the windows and the dense panel of this crit fail it: `trial-panel-1440.png`, left |
| Fit | Precise and restrained, as the brand asks, and at the limit of what it refuses: "Sterile or generically corporate". Read in the Figma file on 2026-12-26 |
| Simplicity | Good: nothing decorative. "More" 24 times is the one thing to quiet |
| Coherence | One hand in Files, Settings and the windows. Measures is a second hand: names that end on a line, a large figure, violet |
| Craft | Good at 1440 px and text at 100%: figures in columns, no word gone blank. It breaks with large text (1, 2) and at 320 px (23) |

## System rubric

| Criterion | Result | Proof |
| --- | --- | --- |
| Fidelity | FAIL | `type.title` is 58/64 in Product from 75 rem and is drawn at 30 (6); the confirmation of a removal is not filled (14); six widths have no token (22) |
| Completeness | FAIL | no form for a pane on a phone (3), three ticked rows with one open (13), a list to choose from (24) |
| Generativity | FAIL | a landing and a dense panel were drawn from the rules alone: `trial-landing-1440-and-390.png`, `trial-panel-1440.png`. The panel stands; the landing had to invent its first view (25) |
| Accessibility | FAIL | reflow at 200% (2) and controls out of reach (1). Contrast PASS: `states.py` and `layers.py`, run again by critic B |
| Behaviour | FAIL | no rule for the focus when a layer opens (20). Not one word is broken, and the text never gets narrower as the window grows: PASS |
| Words | PASS | the errors say what is wrong and what holds: "Barlow stops at 900." Two words are repeated until they say nothing: "More", "Remove" |

## Findings

The type is one of four: measure, convention, judgement, to try with people. L is this session, A the visual critic, B the critic of the system. Every fix is seen on a render of the place named, unless it says otherwise.

### Blocking

**1. With large text or a low window, the answers of a dialog leave the window, and nothing scrolls to them.** Composition, measure. Found by B; L had seen it at 320 px alone.

- Place: `2026-12-26-design-systems-space-and-shape-rules/large-text-390-menu-and-dialog.png`, right. `files-after-light-320-dialog-t32.png` of the design shows it too.
- Evidence: `source/reach.mjs` of this crit. In the design, `source/layout.css`, `.dialog`, is `position: fixed` with `overflow: visible`. Text at 200%, 390 × 844: "Keep it" from y 845 to 933. At 100%, 320 × 256, which is a window of 1280 × 1024 at 400%: both answers at y 294. The focus moves to them and nothing scrolls. The most height the dialog may take forgets its distance from the top: the box ends at 888 px in a window of 844.
- Fix: all that the dialog holds scrolls inside its line, and the outlines go on a wrapper. At 320 × 256 there is no room for a title and answers that stay still. The height is the window less twice the distance from the top.
- Cost for the character: none, if the three outlines stay whole.
- Seen: both answers inside the window at 320 × 256, 844 × 390 and 390 × 844, at both sizes of text, reached with Tab.

**2. Text at 200% and a menu open: the page scrolls sideways.** Execution, measure. Found by L and B.

- Place: Files at 320 and 390 px. The left of `large-text-390-menu-and-dialog.png` is the first view; the menu is further down.
- Evidence: `source/verify.mjs`: 86 px too wide at 320, 19 px at 390. `min-inline-size: 12rem` is 384 px at that size. ADR 0143 says that a menu never leaves its window.
- Fix: the least width is the smaller of 12 rem and the window less its margins, and an entry wraps.
- Cost: none.

**3. On a phone the first action of Files seems to do nothing.** Composition, measure; that people miss it is inferred. Found by A and B; L had missed it.

- Place: `phone-form-menu-and-cut-table.png`, the first two views.
- Evidence: at 390 px "Add a face" turns to dashes and nothing else changes in sight. The form opens 2,361 px below. What is chosen in the list lands in the same place, with "Use for titles", "Compare" and "Remove". Today's rules do the same, so it is a gap kept.
- Fix: a rule in ADR 0145. When the list and its pane do not fit side by side, the pane takes the place of the list, with "Back to the 24 files" first, and the focus goes to its title. Drawn: `cured-dialog-1440-and-pane-390.png`, right.
- Cost: none.

### Important

**4. The tools have no signature.** Concept, judgement by the swap test. Found by L and A.

- Place: `files-as-designed-and-cured-1440.png`, left; `settings-as-designed-and-cured-1440.png`, left; the windows; every page under about 1,200 px.
- Evidence: the scale of thicknesses is a grammar for the states, and at rest almost none of it is seen. The line where names meet their values and the violet node, the two signs of the route, were both taken out of the tools. The brand refuses "Sterile or generically corporate".
- Fix, **decided**: findings 5, 6, 7 and 8 together, and the node where a sentence has its proof, once in a view, with the meaning of ADR 0142: "Its SHA-256 is that of the file of its origin." Drawn: the right side of the same sheets, and `files-cured-dark-and-forced-1440.png`.
- What it costs: nothing that is measured. `audit.mjs` of the design on the cured pages: 77 views, 0 faults, 14 whole rows in Files as before. The first row starts 6 px lower.
- To try with people: whether the node reads as a light that says "on".

**5. The line that parts and the edge of what is pressed are one grey.** Concept, judgement. Found by L.

- Place: Files at 1440. The lines of the table and of the bar take `color.border.control`; one line of 398 px is Flux Blue. The idea of the route is "ruled in blue" (ADR 0007).
- Not a fault of the design: the words of that token say "a list row or a table rule" since 2026-12-23, and it follows them. The contradiction is older, between the idea and those words. This session first told the manager session that blue was the signed rule, and corrected itself before the answer below was written.
- Fix, **decided** as a new rule, ADR 0148: a blue line parts, and an edge in grey or ink can be pressed. Colour never says it alone: what can be pressed is known by its form.
- Do twenty blue lines weigh more than the figures? No: Lc 56.5, for 58.9 of today's grey and 96.8 of the figures. `blue-rows-and-light-rows-1440.png` holds the runner-up, blue on the bar, the head and the sections, with a lighter grey between rows. It is calmer, but its lines have Lc 32.6 where the project asks 45, and it needs one role more. To try with people on a long table.
- Is a line taken for a series? No: `blue-lines-beside-a-chart-1440.png`, with a series in azure, in light, grey, dark and forced colours. A series is thicker, with its marker and its name.
- Cost: about 20 lines with a colour, at rest, in a page with a table. **One-way door from 1.0.0:** the meaning of two tokens changes. `tokens/contrast.json` already asks Lc 45 of the structure role on the three grounds.

**6. The title of a tool is drawn at 30 px, and its signed size is 58.** Execution, measure. Found by L.

- Place: `h1` of Files and Settings, 1440 and 1920. `tokens/context/product.tokens.json`, `type.title`, 3.625 rem from 75 rem (ADR 0096, decided by the user). The report does not name the change.
- Fix, **decided**: 58 px. It is also what gives the page something to read first.

**7. A page that proves has lost its one line, on a misread ADR.** Composition, measure. A saw it; L found the cause.

- Place: `measures-after-light-1440.png`, y 80 to 340: left edges at 56, 127, 220 and 295 px.
- Evidence: ADR 0145 puts the title at the margin "(ADR 0086)". That ADR, decided by the user, says the opposite: only the bar goes to the margin, "since title, figures and texts stay on it".
- Fix, **decided**: the title and the introduction go back on the line; the bar and the wide table stay at the margin.

**8. In Settings a name stands 196 to 314 px from what it names.** Composition, measure. Found by L.

- Place: `settings-after-light-1440.png`, "Origin" and its values. The signed principle is "Near over airy".
- Evidence: the reason given for leaving the line in tools, a jump of 246 px and no room in a pane of 600, comes from a column of 33 rem and from a question asked of the window. Names that end on the line in the column of 20 rem have neither fault.
- Fix, **decided**: names end 14 px from their values, in Settings and in a pane, from the same width of the part. Drawn. The most the text moves while the window grows goes from 376 to 334 px.

**9. The gain given to the second density does not come from it.** Concept, measure. Found by B.

- Evidence: with `data-density` taken off, Files still shows 14 whole rows of 45 px. All the gain is the shorter row and the lower head. Compact also puts 16 px around a group that holds 14, against ADR 0081. On a table that is only read, `source/density.mjs` gives 17 rows for 15.
- Fix, **decided**: one density, as the user had signed. The height follows what a row does: 44 px when it is pressed or holds a control, 36 when it is only read, always. The views stay 30. ADR 0144 is written again.
- Tried here, as asked: `rows-43-and-36-1440.png` and `rows-43-and-36-1440-t32.png`. 36 holds on a page that proves and with text at 200%: the table is a tighter group and the page stays calm. One condition: the 4 px are written in rem, or at 200% they stay 4 beside a line of 56. They need a token or a stated exception.

**10. Three names say the wrong thing, and this is the last free moment.** Convention for the second, judgement for the others. Found by L and B.

- `space.inner` (7 px) and `space.within` (14) are synonyms. **Decided:** `space.within-small`, as `data.run-small` already does.
- `edge.active` means focus, in front or in error. In CSS `:active` is pressed, and `edge.pressed` now stands beside it. **Decided:** `edge.attention`. No clearer name was found: `edge.current` is taken by what is chosen, and `edge.front` says one meaning of three.
- `edge.off` reads as "no edge". **Decided:** `edge.disabled`, as in `color.border.control.disabled`.
- Kept, with clearer words: `page.names` and `page.claims` are widths of columns; `mark.choice` is the size of the box; `color.surface.raised` is under controls and what is chosen, never under a menu or a dialog.
- **One-way door from 1.0.0.** Nothing reads the tokens today.

**11. What increment 1 has to write is not written.** Execution, measure. Found by B.

- The new words of the ten tokens are nowhere: the table says "same values, new words". So this crit could not judge them.
- The new tokens have no value, and no "not for this medium", outside a window. `page.names` "20 rem everywhere" contradicts the 290 px of a sheet of A4; `page.claims`, 528 px, does not fit it.
- Fix: a table with the old and the new words, and one with each token in each medium and in Brand.

**12. Pressed, the first button is the same as any other.** Execution, measure. Found by A and B.

- Place: `states-after-light.png` and `states-after-dark.png`, "Pressed", rows 1 and 2: no pixel differs.
- Fix, **decided**: it keeps the dark ground of `color.action.primary.pressed`, with the line of 3 px inside, in the inverse ink. The token has a use again.

**13. "Ticked" and "open in the pane" are one sign.** Concept, convention. Found by A.

- Place: `files-as-designed-and-cured-1440.png`, left: three rows have the bar, and nothing says which one "Remove" removes.
- Fix, **decided** as a rule: the bar is only on the current row; each other chosen row has the tick and the raised ground. Drawn on the right.

**14. The confirmation of a removal is not drawn as signed.** Execution, measure. Found by A.

- Place: `files-after-light-1440-dialog.png`: "Remove" is the twin of "Keep it". `.ai-docs/topics/design.md`, "Direction": filled when pressed or in its confirmation. No ADR drops it.
- Fix: `color.action.destructive.pressed` as its ground, there alone. Drawn: `cured-dialog-1440-and-pane-390.png`, left.

**15. In forced colours the first, the plain and the destructive button are one drawing.** Execution, measure. Found by L, B and A.

- Place: `settings-after-forced-1440.png`, made here: "Save" and "Remove the family". The report allows the destructive one and does not name the first.
- Fix, drawn: the first keeps a fill, in the colours of the system for a button; the destructive one has two thin lines all round. A first trial put a thick line under it, and the manager session saw that it was the bar of what is chosen: that form is refused. The new one is to be put through `states.py` with each state.

**16. In forced colours a healthy field under the pointer is a field in error.** Execution, measure. Found by A and B.

- Place: `states-after-forced.png`, "Field, Pointer" and "Field, wrong, Rest": no pixel differs. ADR 0142 says that each state is told apart.
- Why it does not block: on every page drawn a sentence says the error in words. No rule asks for that sentence.
- Fix: a rule that an error always has its sentence and its sign, and a pointer on a field that does not add up to 2 px.

**17. A menu does not say whose it is.** Composition, measure. Found by L and A.

- Place: `phone-form-menu-and-cut-table.png`, third view. The menu belongs to Inter, opens upward and covers three other faces.
- Evidence: critic A, looking for faults, took it for the menu of Literata Italic. "Remove" is its last entry, 44 px under "Copy its SHA-256", with nothing between.
- Fix: the button that opened it keeps 2 px of ink; the menu says the name of its row at its head; a line stands before "Remove".

**18. "Save" and "Remove the family" stand in one row, inside "Origin".** Composition, measure and convention. Found by L and A.

- Place: `settings-after-light-1440.png`, y 972 to 1016: "Remove the family" is 14 px from "Undo" and 86 from "Save", under a heading they do not act on.
- Fix, drawn: a part of its own for each, "Remove Barlow" the last, with what it costs in words.

**19. The audit says more than it looks at.** Measure. Found by L and B.

- Evidence: the report says "text at 100 and 200%, with and without a layer". At 200% `audit.mjs` opens the dialog and never a menu or the pane, and it reads the left and the right edge, never the bottom. So 1 and 2 pass with 0 faults.
- Fix: each layer at each size of text and in a low window; each of its controls reached; each state against the resting form of each lasting one. A planted fault for each.

**20. No rule says where the focus goes.** Behaviour, measure for the absence, convention for the rule. Found by B.

- Evidence: `source/reach.mjs`: with a menu open, eight presses of Tab never reach it. "Add a face" disables the button that has just been pressed. No text of the ADRs or of `space.md` names the first focus, the return or Escape.
- Fix: one line for each of menu, dialog and pane: first focus, order, Escape, return.

**21. The marks do not follow the scale.** Execution, measure. Found by L and B.

- `source/after.css`: a mark is pressed with 4 px, the thickness of "chosen", and under the pointer in forced colours it has 3, that of "pressed".
- Fix: 3 px when pressed, or an exception written in ADR 0142.

**22. "The panes fill the window" is not what is drawn, and its widths have no name.** Composition, measure. Found by L, A and B.

- Place: `files-after-light-1920` made again: the panes end at 1,584 px of 1,920.
- Evidence: 60 and 32 rem for the panes, 66, 40, 30 and 17.75 rem for the changes of form. The ADRs name 66 and 17.75.
- Fix: say that a pane has a greatest width, or let the list grow; put each width in a table with its reason.

**23. At 320 px the table to compare cuts figures.** Execution, measure. Found by A.

- Place: `phone-form-menu-and-cut-table.png`, last view: of "726.9" two figures and a half are left. The rule is "nothing cut looks whole".
- Fix: the cut falls between two columns, or on a head.

**24. Two things do not say what they do.** Composition; convention, and to try with people. Found by A, the second by B too.

- "More" and "Close" are bare words, with the weight of the names beside them. "Size", which opens a list, has the edge and the ground of "Export" beside it.
- Fix: a sign beside the word, three dots and a cross; an arrow at the end of a field that opens a list. No frame round each "More": the quiet table is a gain.

**25. The rules do not reach the first view of a landing, nor all of a panel.** Generativity, judgement by a trial. Found by L and B.

- Place: `trial-landing-1440-and-390.png`: the first view starts at 56 px, the proof at 598, and no rule ties them. Beside the title half of the field is empty, and no rule says what stands there.
- Fix: a line in `space.md` for a page that opens a brand, which sends to `.ai-docs/topics/design/composition.md`, or an open point. The same for how many panes a panel holds, what parts two charts, and an error on a chosen row.

### Minor

**26. Two joined controls break as a step.** Execution, seen. L. The options of Settings at 390 and 320 px; the tabs at 390 with text at 200%, where the chosen one leaves its line. Fix: under that width the options stand one over the other; the tabs scroll or stack.

**27. The outlines of a dialog cut words, and it is not in the centre.** Execution, seen. L and A. "ter", "mily" run between the lines. The box starts 8% from the top, and ADR 0143 says "in the centre". Fix: the ground of the page between the outlines, drawn; the ADR says "near the top".

**28. Going back with Tab, the focus is partly under the head of the table** on a phone, 29 of its 44 px. Execution, measure. B. Fix: `scroll-padding-block-start`.

**29. `mark.ring` becomes the edge of a choice too.** Judgement. B. Fix: the edge of a choice takes the 2 px of `edge.*`.

**30. The thicknesses do not grow with the text.** To try with people. A. At 200% the bar is 4 px beside letters twice as large. The zoom of the browser does scale it.

## Character

What must survive the fixes:

- the claim that ends where its proof starts, and the one node that closes it: `measures-after-light-1440.png`;
- the three outlines of a dialog;
- one line of ink, square corners, no shadow. In the dark the layer in front is told at once, and this session could not make the shadow win;
- the quiet table: 14 whole rows for 10, and nothing goes blank;
- "dashed and dim" for what does not answer, told apart in the three themes.

No fix answers with a frame, a tint or a second violet. The violet stays one in a view.

## Before and after

Not a second round: "before" is today's rules as the design drew them.

- Better: rows, reading of a name with its value, height of a phone page, the marks, the layers, what is disabled.
- Worse: the signature of the tools, the one line of a page that proves, the frame on "More".
- With the cure the order stays and the signature comes back; it was looked at on Files, Settings, Measures and the panel, in light, and on Files in dark and forced colours.

**What the cure does not show:** each state of the new forms; the windows; 768 and 1920 px; findings 1, 2, 16, 17, 20 to 25, which it does not touch. It is a place to start from, not a design. The trial panel was drawn for 1440 px alone: at 390 its table is 17 px too wide.

## Decisions

Asked all together to the manager session, which answered on 2026-12-26 on the user's explicit delegation.

| Question | Recommended | Answer |
| --- | --- | --- |
| 1. The signature of the tools | lines in blue, names on the line, the node on a proof | **yes** (4, 5, 8). The blue lines were asked again, once this session had seen that they were no signed rule: **yes, as a new decision**, with the choice between two drawings left to this session (ADR 0148). The bar only on the current row, as a rule (13) |
| 2. The title of a tool | 58 px, as signed | **yes** (6) |
| 3. The title of a page that proves | on the line, as signed | **yes** (7) |
| 4. The density | keep it, on one distance and on what is only read | **no: one density.** The second falls, because the measure says that the rows do not come from it. 44 or 36 px by what a row does (9) |
| 5. The names. **One-way door from 1.0.0** | the three changes | **yes** (10) |
| 6. The first button, pressed | keeps its ground | **yes** (12) |
| 7. A line for the bar of `/sistema-progetta` | add it | **open:** only the user can say yes |
| 8. A line for `.ai-docs/craft.md` | add it | **open:** only the user can say yes |

The two lines, word for word. No case of `.ai-docs/evals/` can hold them yet: the renders of the project read "none".

- In "Role and bar" of `.claude/skills/sistema-progetta/SKILL.md`. It would have caught 1 and 2:

> - Every layer is opened at each text size, in the narrowest and in the lowest window, and each control inside it is reached with the keyboard; a claim of an audit names the views it did not open.

- In "Renders" of `.ai-docs/craft.md`, first proposed by `.ai-docs/reports/crits/2026-12-25-design-systems-space-and-shape-alternatives.md`. The same class came back:

> The smallest window and the largest text are looked at together, once with a layer open.

## Independent critique

- Level: full, because published names of tokens are a one-way door.
- Critic A: `.claude/agents/critic-visivo.md`. Critic B: `.claude/agents/critic.md`.
- Count A: 16 findings: 16 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 298,179 tokens, 4.3 minutes.
- Count B: 19 findings: 19 accepted, one with a lower gravity, 0 rejected, 0 to decide; 0 withdrawn. Cost: 193,970 tokens, 6.2 minutes; the rebuttal 0.1 minutes more.
- Only the critics found 3, 9, 11 to 14, 16, 20, 23, 24 and 28 to 30. Only this session found 5, 6, 8 and 26.

### Brief

Both, word for word, in `2026-12-26-design-systems-space-and-shape-rules/critique.md`.

### Reply

Both, word for word, in the same file.

### Verdicts

Each measure that holds a blocking finding was run again. Where two readers gave a gravity, the higher counts, but for B3.

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| A1 | Accepted, as 3 | the page rendered again: 3,095 px, the form last | `work:` a rule that says "beside" says what happens where nothing fits beside |
| A2 | Accepted, as 4 | the swap test, page by page | `held:` `.ai-docs/crit.md`, "Specificity" |
| A3 | Accepted, as 13. ADR 0142 had overturned the line of ADR 0014 it cites; the fault stands without it | drawn with three ticked rows | `work:` a mark of what is chosen is drawn with several chosen and one open |
| A4 | Accepted, as 14 and 15 | `after.css`, `.danger`; no ADR in force drops the fill | `held:` "Fidelity" of `.ai-docs/crit.md` |
| A5, A10, B18 | Accepted, as 24 | seen; `.quiet` and `.field` in `after.css` | `held:` the brief, "what can be pressed looks so" |
| A6 | Accepted, as 17, with one correction: the menu is of Inter and covers no part of its own row. The mistake is the best proof of the finding | `source/menu.mjs` | `work:` a layer is looked at with its page covered, and says whose it is |
| A7, B3 | Accepted, as 16, important | the pixels compared again: none differs | `work:` each state is compared with the resting form of each lasting one |
| A8 | Accepted, as 18 | seen | `held:` ADR 0081 |
| A9 | Accepted, as 23 | rendered again at 320 px | `held:` "nothing cut looks whole", ADR 0147 |
| A11, A12 | Accepted, as 27 | `layout.css`, `.dialog` | — |
| A13 | Accepted, as 7, and raised to important | ADR 0086 read again: it says the opposite of what ADR 0145 cites | `work:` an ADR cited as a reason is quoted, not named |
| A14, B14 | Accepted, as 22 | the four `@container` rules | `held:` "every visual value is a token", `/sistema-progetta` |
| A15 | Accepted, as 30, to try with people | seen | — |
| A16, B11 | Accepted, as 12 | no pixel differs | `held:` ADR 0142, driver 1 |
| B1 | Accepted, as 1 | run again, and written as `source/reach.mjs` | `bar:` line 7 of "Decisions", waiting |
| B2 | Accepted, as 2 | `source/verify.mjs` | `bar:` lines 7 and 8, waiting |
| B4, B5 | Accepted, as 9 | run again: 14 rows with and without | `held:` "names each cost", and principle 18 |
| B6 | Accepted, as 19 | `audit.mjs` read; the jobs with text at 200% | `bar:` line 7, waiting |
| B7 | Accepted, as 20 and 3 | run again, and written as `source/reach.mjs` | `held:` "Behaviour" of `.ai-docs/crit.md` |
| B8, B9 | Accepted, as 10 | read cold | `work:` a new name is read beside each of its neighbours, by somebody who did not write it |
| B10, B13 | Accepted, as 11 | the table of the report; `medium/sheet.tokens.json` | `held:` "A rename, a removal or a change of meaning is a one-way door" |
| B12 | Accepted, as 21 | `after.css` | `held:` the test of the four edges the report plans |
| B15 | Accepted, as 25 | both pages drawn here | `held:` "Generativity" |
| B16, B17 | Accepted, as 29 and 28 | `after.css`; `source/reach.mjs` | — |
| B19 | Accepted, as 15, and raised to important | seen | `held:` principle 21 |

### Rebuttal

B3 went back once, for its gravity alone: B had it as blocking. The answer: "No, I do not hold "blocking". Finding 3 is important." Word for word in `critique.md`.

## Sources

- The work and its source at `b17a926b`; ADRs 0007, 0014, 0079 to 0081, 0061, 0086, 0096, 0131 and 0142 to 0147; the brief of 2026-12-23; `.ai-docs/crit.md`, `craft.md`, `critique.md`, principles 19 to 21, `topics/design.md`, `topics/design/space.md`, `type.md`, `composition.md`, `topics/colour.md`.
- The Figma file *Personal Brand → Main*, known by the numbers of its pages, read only, on 2026-12-26: the frames of Brand Foundations and Color Specification that this work needs.
- The references named above, captured between 2026-12-23 and 2026-12-26.
- The trial panel holds the 50 pairs of `.ai-docs/reports/systems/2026-12-24-data-foundations-3/source/contrast/contrast.txt`; the figures of the landing are of the style sheet and of the fonts at this commit.
- Renders: Chrome Headless Shell 159.0.8154.112, which `mise.toml` pins, driven by `shoot.mjs` of the design; the sheets joined with Pillow. `source/trial.mjs`, `verify.mjs`, `reach.mjs`, `menu.mjs` and `density.mjs` make again the renders and the measures of this crit. To run the audit of the design on the cure, `source/trial.css` was added to a copy of its `after.css`.

**Not verified:** no person was asked; no real phone, screen reader or contrast theme of a system; no print. The prototypes of the alternatives were not opened, as the request asked.
