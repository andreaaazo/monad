<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Accessibility of the borders, states, targets and layers of space and shape, 2026-12-25

- Skill: /a11y-analizza
- Read at `0b3f9063`, from the default branch `debb0a9b`. The prototypes measured are those of commit `e03b7f79`, on the cases of `929ee4d3`. They were measured with their icons; `blanked.png`, `layers-light.png`, `layers-dark.png` and `sending.png` show them without, because the licence of the icons is not in the repository yet.
- This report measures and judges rules, not components. Fictitious examples, made only to compare rules. Not the design of any product or component: every real design starts from its own problem.
- C is the solution of today, drawn again on the cases from the signed rules; A and B are two alternatives; D is C with only its layers changed; "the trial" is the page the user signed on 2026-12-24.

## Summary

- **The target:** WCAG 3, Editor's Draft of 9 December 2026, and Lc 45 for what is not text (ADR 0006). The edges of today meet it as colours, in both themes. As drawn, a round line of 1 px does not, in any solution. The states of today do not all meet it either.
- **What holds:** the focus ring, the straight edge of 1 px at rest, no state told by a ground alone, no shadow alone, 44 px as the size of a target.
- **What does not:** the double line of what is pressed, the 2 px of the pointer, whole rows left blank round a cover, one drawing for every layer, dashes with two meanings.
- **The gravest:** a state that passes erases one that lasts (1); the ring of a choice is under the floor in dark (2); a link or a chosen box shows nothing when a finger presses it (3).
- Level: normal, an area. No component is built: names, roles and values were not read, and no person took part.

What kind of claim each one is: **rule** is a requirement of WCAG or a signed one, **measure** has no official limit, **people** needs a trial with them. A minimum met does not prove that a control is recognised.

## Target

- WCAG 3, W3C Editor's Draft, 9 December 2026. What touches this area is all Developing. **Core:** "Interactive element contrast sufficient" (what identifies an element **and its states**), "Focus indicator contrast sufficient", "Changes to elements notified", "Pointer activation indicated (minimum)", which applies where no pointer is seen. **Supplemental:** "Focus indicator size sufficient", "Disabled controls explained". None sets the size of a target, the thickness of an edge or how far apart two states must look.
- Contrast by APCA 0.1.9 as Armorer computes it (`internal/contrast`); Lc 45 for edges, marks and rings, chosen by the user until ARC has its test of what is not text (ADR 0006). The licence of APCA stays with the user, as `.ai-docs/craft.md` says.
- WCAG 2.2 gives numbers only: 2.5.8 (AA) 24 by 24 px or the space for it, 2.5.5 (AAA) 44 by 44, 2.4.13 (AAA) a ring as large as a perimeter of 2 px. Its 3:1 of 1.4.11 was not computed: the project measures by APCA alone.
- Lc 15, under which a difference counts here as lost in grey, is a choice of the tool: no source gives it.

## Contrast

Edges on the three grounds, from the tokens, never rounded up:

| Role | Light: page, raised, pressed | Dark: page, raised, pressed |
| --- | --- | --- |
| `color.focus.ring`, `color.border.control.hover` | 96.8, 102.7, 91.0 | 96.0, 94.6, 96.4 |
| `color.border.control` | 58.8, 64.8, 53.0 | 49.1, 47.7, 49.5 |
| `color.border.structure` | 56.5, 62.4, 50.7 | 52.3, 50.9, 52.7 |
| `color.state.error` | 76.5, 82.5, 70.7 | 73.1, 71.7, 73.5 |
| `color.text.disabled` | 69.8, 75.7, 63.9 | 61.0, 59.6, 61.4 |

- Every pair of colours is over 45. The raised ground on the page is Lc 0.0 in both themes: a ground alone tells nothing, as the rule says.
- Two edges beside each other in time: rest and pointer 35.9 in light, 46.0 in dark; pointer and error 18.2 and 21.5; rest and error 16.3 and 20.7. For readers who see colours in another way the last two pairs stay apart: 0.110 or more in OKLab in the worst sight (`source/sight.txt`).
- As drawn, a straight edge keeps the value of its colour: 58.9 and 49.1. A round one of 1 px is smoothed and does not: the ring of a choice, at rest, is finding 2.

| Ring of a choice, at rest, Lc on the page | 100% | 150% | 200% |
| --- | --- | --- | --- |
| Light, the same in A, B, C and the trial | 58.9 | **44.6** | 58.9 |
| Dark, the same in A, B, C and the trial | **42.4** | **31.7** | 49.1 |

What the browser draws, at the real scale of a screen:

| Line | 100% | 150% | 200% |
| --- | --- | --- | --- |
| `edge.rest`, 1 px | 1 pixel | 1 pixel, 0.67 px | 2 pixels |
| `edge.active`, 2 px | 2 pixels | 3 pixels | 4 pixels |
| `edge.off`, dashed | 2 drawn, 3 empty | 2 drawn, 3 empty | 5 drawn, 5 empty |

## Findings

Numbers are A / B / C on 54 controls, each at rest, under the pointer, with the focus, pressed and in their combinations; pairs of lines and silent controls count 3 entries of a menu too. Light and dark agree unless said. Every number is in `measures/tables.md` and `measures/flags.md`, those of the trial in `measures/today/`.

One variable at a time: C with only its edges and states changed for those of A has 0 lasting states lost instead of 10, 3 pairs of equal lines instead of 21, and 2 controls silent under the pointer instead of 14. C with only the roles of A or of B changes none of the three. So findings 1, 3, 6 and 7 belong to the rules of the edges, and need no other rule to change.

### 1. What passes erases what lasts: blocking, for the first control built by these rules

- **Rule, core:** "Visual information required to identify interactive elements and states meet a minimum contrast ratio test"; the explanation of WCAG 2.2, 1.4.11: a hover must not make the indicators of other states "lose sufficient contrast".
- **Place:** ADR 0092 gives a form to a button, an entry, a ring, a box and a row pressed; no rule says what happens to one that is already chosen, wrong or read-only.
- **Proof, rendered:** in the trial a chosen ring under the pointer has the pixels of one not chosen, and the first button loses its focus ring once the pointer is on it. In C a chosen segment is lost under the pointer, a read-only field looks as one that can be written, and a wrong field loses its colour while pressed: that last one comes from the drawing of C, since the rule is silent, and the trial keeps it.
- **Measure:** lasting states lost 1 / 0 / 10 in light, 0 / 0 / 11 in dark, 3 / 3 / 17 in forced colours; the form with errors adds 0 / 0 / 8, 8 and 6. In forced colours A and B also lose the ring of a filled button while it is pressed.
- **Stops:** who has low vision or a tremor and rests the pointer on what they read; who uses a keyboard with the pointer left in place.
- **Fix:** an order, written in the rule: focus, error, chosen or read-only, pressed, pointer. A state that passes adds to the one that lasts, and never takes its line.
- **Test:** in a browser, each lasting state times each passing one, in light, dark and forced colours: `state-lost`, `focus-lost`.

### 2. A round line of 1 px is under Lc 45 as it is drawn: blocking

- **Rule, signed:** Lc 45 for what is not text (ADR 0006), and "Each pair is measured as it is shown" (`.ai-docs/craft.md`).
- **Place:** `edge.rest` in `color.border.control` on the ring of a choice; in A and B on the round switch too, and at 100% in dark the round box of A reads 37.8.
- **Proof, rendered:** the table above. The defect is measured, and holds for the trial the user signed as for A, B and C.
- **Stops:** who has low vision, before a choice not made yet: the empty ring is all there is to see.
- **Fix, proposed, not drawn on a ring at rest:** for a round mark alone, a stronger line or one of 2 px, its value computed on what is drawn. The rings of 2 px measured here, in ink and in the colour of the error, are never under 71.4.
- **Test:** `edge-under-45` at 100, 150 and 200%, in both themes.

### 3. The rules are silent where controls are used most: blocking under a finger, otherwise important

- **Rule, core, where no pointer is seen:** "There is a visible indication of the activation of an interactive element". The press changes nothing in 0 / 0 / 4 cases: a link, a link alone, a chosen ring, a chosen box. Read from the drawing: no phone was tried.
- **Measure:** the pointer changes nothing in 2 / 4 / 14 cases, among them every error. A read-only field and a plain one have one edge, and grounds Lc 0.0 apart in every theme.
- **Fix:** write the missing forms: a link, what is chosen, read-only, a wait.
- **Test:** `pressed-silent`, `hover-silent`, `states-alike`.

### 4. A cover blanks whole rows to keep a few words from being cut: important

- **Measure:** words in sight that go blank with nothing over them, for one cover: 0 / 0 / 7 to 32, and 0 for a tip. A dialog of the dashboard takes 32 of 89; a list in a form, 24 of 73; the menu of a row, 9 of 108.
- **What it buys:** the bar says that a cover "leaves no figure or word cut into another meaning". A menu, a list or a popover cuts 0 to 6 / 0 to 7 / 0 words. The windows of the desktop cut words in all three, up to 9 / 16 / 13: they blank nothing.
- **Place:** ADR 0091: each row or group it touches, whole.
- **Proof, rendered:** `blanked.png`. A menu over a window blanks the three tokens the window compares. The menu "Copy" blanks the two answers of the question above it. The menu of a disk blanks the two disks that follow.
- **Stops:** who cannot hold in mind what was there: the menu asks what to do with things it has hidden.
- **Fix:** an open layer takes away no word that it does not cover. Two ways, still hypotheses: **a)** hide only the words the edge would cut; nobody drew it, and its cost is the same few words, gone and not cut. **b)** hide nothing, as A and B do: a menu, a list or a popover cuts up to 6 and 7 words, a dialog up to 18 and 8, a cost not seen before this measure.
- **Test:** `blanked` and `cut`, both near 0.

### 5. Every layer is the same drawing: important

- **Measure:** two open layers of different kinds with the same edge, ground, corner and shadow: 0 / 0 / 4 of 4 stacks. ADR 0084 says to look again when "A product opens a cover over another cover": the form, the settings and the desktop do.
- **Place:** `edge.active` in `color.border.control` on `color.surface.page` for a menu, a window and a dialog. The edge itself is never lost: Lc 45 or more on 98% of its points.
- **Proof, rendered:** `layers-light.png`, `layers-dark.png`. The lines that Motion signed round a dialog tell it from a menu in A and in D. In D a window has none, and stays one drawing with its menu.
- **Forced colours:** the three fail alike: shadow, ground and lines go.
- **Shadow:** it adds Lc 8 to 26 in light and 0.0 in dark (B), so it cannot be the rule.
- **Stops:** who has low vision, or sees a part of the window at a time: position alone says which layer answers.
- **Fix:** one sign for each kind of layer, the window too, from the lines Motion signed. For forced colours the sign is still to be found.
- **Test:** no two **kinds** of layer share edge, ground and lines. `cover-twins` also counts two windows, or a menu and its submenu: those may be alike.

### 6. Pressed and "focus with the pointer" have the same lines: important

- **Measure:** two states with lines of one number, size and distance: 3 / 5 / 21 pairs. On the ordinary buttons of C both are two lines of 2 px with 2 px between: 4 px of place and a ground under Lc 15 tell them apart. Whether people confuse them was not tried.
- **Place:** ADR 0092, `edge.gap`. The gap was the sign of the focus before it became that of the press.
- **Proof, rendered:** `states-c-light.png`, first row, third and fifth columns. With the focus, a pressed button has three lines, 10 px in all; in a box of 18 px the press fills the box.
- **The option not tried:** ADR 0092 weighed four, and none was one line of 3 px. A and B draw it: a press always differs from rest and from the pointer, and stays in forced colours. It holds two of the three drivers; the third asks for "the tokens that exist", and none is 3 px.
- **Fix:** replace the double line with one of 3 px, by a new token: nearly a one-way door, since a name that products use is hard to take back. A gap between two lines then means the focus, and nothing else.
- **Test:** `same-lines`.

### 7. A line of 2 px says five things: important

- **Measure:** 2 px is the pointer, the error, the focus, a cover and half of a press. A wrong field at rest and a plain one under the pointer have one form, Lc 18.3 apart in light and 21.6 in dark; in the forced colours emulated here 8.0 and 51.7.
- **Rule:** none asks that a pointer be shown: WCAG 2.2 calls it "supplemental".
- **Fix:** thickness goes to what lasts or matters. The pointer changes the colour of the line, from rest to ink: 35.9 in light and 46.0 in dark, seen in grey too. In forced colours that change is lost, and A and B add a second line of 1 px: the rule must say so.
- **Test:** `states-same-form` between a passing and a lasting state.

### 8. Behind a dialog the page stays strong: important

- **Measure:** the strongest words behind it, light: Lc 27.9 / 54.8 / 69.8 to 85.0; dark, 10.5 / 52.0 / 61.0 to 77.6; the dialog has 96.8 and 96.0. In forced colours, light, 32.9 / 87.2 / 106.0: in C the same as before it opened.
- **Place:** ADR 0084: the words behind take `color.text.disabled`, an ink made to be read, and the edges are dashed, so the page says that each control is off for a reason of its own.
- **Stops:** who has low vision or little attention to spare: two pages ask to be read.
- **Fix:** one fade of the whole page. How far is for people. A veil lowers the edge of the dialog too: over that of B a 1 px edge falls to 42.8, and 12% of its points miss Lc 45.
- **Test:** the edge of a dialog on the ground the fade leaves (`cover-under-45`).

### 9. Dashes are loud where many things are off, and useful in one place: important

- **Measure:** a form that is being sent draws 0 / 6 / 12 lines; the 12 are made of 672 strokes. 40% of a dashed line is there.
- **What they do well:** in the light forced colours emulated here a disabled word is Lc 0.0 from a live one, so without dashes a disabled button is told by hue alone: that is A and B (`disabled-forced.png`).
- **Rule:** contrast exempts what is disabled. That the reason be said is supplemental.
- **Fix:** the requirement is a sign that is not colour alone, with the mark of what is chosen kept under it, and none of it behind a dialog. The form of the edge stays open: three drawings to try with people, dashed as a live one, dashed and dimmed, whole and dimmed, in light, dark and forced colours. Dashes in forced colours only is one more hypothesis, not a conclusion.
- **Test:** a disabled control differs by a line, not by its ink, from a live one and from a read-only one.

### 10. Space and Motion say different things: important

| State | Space and shape | Motion | Together |
| --- | --- | --- | --- |
| Pointer | 2 px; none for links | a cut | agree; but `motion.fade` is for "an edge" too, so an edge of the pointer could be read as one that fades |
| Focus | ring 2 px, gap 2 px | a cut; a line keeps 4 px from a ring, since at 2 px "line and ring looked like one double line" | two distances for two things, a line passing by and a ring round its own control; neither rule says so, and Motion calls 2 px "one double line" |
| Pressed | two lines of 2 px | a cut; three lines mean "changed" | **near:** lines beside an edge are the signature of a change, and of a press |
| Chosen | the node, or a filled ring; none under the pointer | not named | both silent on the moment of choosing |
| Disabled | dashed; also behind a dialog | not named | silent on a control that comes back to life |
| Error | 2 px in its colour | lines close on the message, not on the field | agree |
| Read-only | not named | not named | both silent |
| Waiting | not named | in words, no spinner | space silent: the case drew every control as disabled |
| Menu | 2 px, blank rows | a cut | agree; blanking is a second change in the same frame, which Motion does not name |
| Dialog | one line of 2 px, no veil, page in disabled ink | its own edge in structure and lines at 1, 4 and 10 px; "its lines raise it"; a veil may fade | **contradict:** two signed drawings, a known open point |
| Closing | the page comes back | a dialog's end is a cut | agree |
| Less motion | nothing moves | cuts stay, a fade of 200 ms at most | agree: no state takes time in any solution |

- **Fix:** one drawing of the dialog, Motion's, since it tells it from a menu; `motion.fade` says "never a state of a control"; `edge.gap` says it parts a ring from its own control, and `motion.line.clearance` a line from another's.
- **Test:** none can hold two documents together: one of them holds the fact, the other its path.

### 11. At 150% a control grows while the pointer is on it: minor

- **Rule, signed:** ADR 0092, "Nothing moves and no size changes while one presses".
- **Proof, rendered at the real scale:** 0 cases at 100% and 200%; at 150%, 9 / 9 / 36: the size changes by 0.67 px, and beside a text area or a field of the trial the neighbours move with it.
- **Fix:** a line that grows takes no room: it is drawn inside a box whose edge keeps one width. **Test:** `shift`, at 150% too.

### 12. 44 px holds in a dense table, and density is a choice: minor

- **Measure:** targets under 44 px at 1440 px: dashboard 3 / 70 / 1 of 90, desktop 2 / 56 / 2 of 59, article 22 / 26 / 5 of 38. B draws its dense cases at 36 px by its own rule; A gives the links of an article 31.5 px under a mouse and 44 under a finger.
- **What is left in C:** a field answers on 42 px, since its edge belongs to the box around it; in the article, two links of 43 px and the two notes, 7 and 10 px wide by 21.
- **Rule, WCAG 2.2, 2.5.8 (AA):** met by the three: no target under 24 px is crowded in any page.
- **What density buys:** the first window of the desktop holds 49 / 54 / 39 controls.
- **Fix:** 44 px was signed by the user and stays until the user changes it. The road is the one of the prototypes: under 44 with a precise pointer only after a trial at 36 px, and 44 until then. Say that the edge of a control answers too, and whether a note is a link in a sentence. **Test:** `target-under44`.

## First numbers to throw away

Measures of earlier commits of the prototypes (`c06882f6`, `dad947c5`) went round before these. What they said and is no longer true:

- "No solution holds 44 px in the dense table of the dashboard": C does, and A but for three links and a field.
- "A menu of C blanks the row it is about, and up to 62 words": it spares that row, and one cover blanks 32 at most.
- "The links of a commit are 21.5 px tall in all three": none is under 24 px in the dashboard or on the landing page.
- "A choice of one in error looks as one that is right, in C": it keeps the colour of the error now.
- "A chosen tab or row looks as one not chosen, in B and C", "B has targets too close", "a quiet button that is off looks as a live one, in A and B": never true in colour, three false alarms of the tool, corrected.
- "35 of 128 words", and each share given with it: the two numbers were read at two moments, and 35 is of two covers. Finding 4 has the right ones.

## Recommendations

| Decision of today | Recommendation | Rests on |
| --- | --- | --- |
| Straight edge, 1 px at rest, `color.border.control` | **Keep** | rule: Lc 47.7 or more on every ground, as drawn too |
| The same line on a round mark | **Replace** | rule, 2 |
| Focus ring, 2 px and a gap of 2 px | **Keep**, and give its drawing to nothing else | rule and measure, 1 and 6 |
| Pointer, 2 px | **Replace** with a change of colour, and a second line in forced colours | measure, 7 and 11 |
| Pressed, two lines | **Replace** with one line of 3 px, a new token | measure, 6; that people tell it needs them |
| Chosen, error, read-only with the pointer | **Refine**: the order is not written | rule, 1 and 3 |
| Disabled, dashed | **Needs validation** of its form; a sign that is not colour alone is required | measure, 9; people |
| No state by a ground alone | **Keep** | measure: Lc 0.0 between the grounds |
| 44 px for each target | **Keep**; a size for a mouse **needs validation** | rule, signed; people, 12 |
| No shadow | **Keep** as "never a shadow alone" | measure: 0.0 in dark, gone in forced colours |
| One drawing for each cover | **Replace** with a sign for each kind | measure, 5; how fast a layer is told needs people |
| Blank rows round a cover | **Remove** the blanking of rows; a) or b) of finding 4 **needs validation** | measure, 4 |
| Page behind a dialog in disabled ink and dashes | **Replace** with a fade; how far **needs validation** | measure, 8; people |

Which of these looks better is a judgement of taste, and this report gives none.

## Checks for the user

None was run: each is **not verified** until its result is written here.

1. **States, five people, 10 minutes each.** Show `states-a-light.png`, `states-b-light.png` and `states-c-light.png` in an order that changes, without the names of the columns. Ask: "which of these is pressed? which has the keyboard? which is wrong?" Expect four of five right on each. Write the answers and the time.
2. **Layers.** Open the desktop case with its three layers, in light and in dark, for five seconds. Ask: "which one answers now, and what is under it?" Expect the front layer named by all.
3. **The row behind its menu.** On the dashboard, open the menu of the third disk and ask, with the menu open: "which disk is this about?" Expect the name without closing the menu.
4. **Low vision, a magnifier at 400%.** The same three, with the loupe of the system on the pointer.
5. **A screen reader** (Orca on Linux, VoiceOver on macOS, NVDA on Windows), once a component is built: tab to a wrong field, a read-only one and a chosen row. Expect the name, the role and the state, each said.
6. **Windows, contrast themes "Aquatic" and "Desert":** is a disabled button told from a live one, and a dialog from its menu? Forced colours were emulated here.
7. **A phone:** press a link, a chosen box and a row with a finger. Expect something to change under each.

## Since the last audit

None: this is the first report of accessibility of the project.

## To decide

Nothing here is decided. Each line is recommended, the user decides.

1. **Order of the states:** focus, error, chosen or read-only, pressed, pointer; a state adds, and never takes (1, 3).
2. **Pressed:** one line of 3 px. The new token is nearly a one-way door (6).
3. **Pointer:** a change of colour, with a second line of 1 px in forced colours (7, 11).
4. **Round lines of 1 px:** the defect is measured; a stronger or thicker line is the proposed remedy (2).
5. **Disabled:** the requirement now, the form after the trial of three drawings (9).
6. **Words round an open layer:** none taken away unless covered; a) or b) after a drawing of a) (4).
7. **Layers:** one sign for each kind, from the lines of Motion; for forced colours still to be found (5).
8. **Behind a dialog:** one fade of the page, its strength tried with people (8).
9. **44 px:** stays, until a trial at 36 px with a precise pointer (12).

Two lines for `.claude/skills/a11y-analizza/SKILL.md`, proposed, waiting for the user, both recommended:

- S1, at the end of "Measured, never judged by eye": "A flag of a tool is no proof: each kind of flag is looked at in its picture before it is reported, and a count and its total are read at the same moment."
- S2, at the end of "Contrast" in "Phase 2: measure": "Edges and marks at 100, 150 and 200%, the worst value as the result."

## Independent critique

- Level: normal, an audit with a focus.
- Critic: `.claude/agents/critic.md`, on a draft of this report.
- Count: 15 findings: 14 accepted whole and one in half, half rejected, 0 to decide; that half withdrawn after the rebuttal. Cost: 224,550 tokens, 4 minutes.
- The brief, the reply and the rebuttal, word for word: `critique.md` in the folder of this report. The findings of the draft had other numbers: it says which.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted: finding 2 | rerun, and A, B, C measured in dark at 150% and 200%: 31.7 in each | `held:` `.ai-docs/craft.md`, "Each pair is measured as it is shown"; the rung above is S2 |
| 2 | Accepted: finding 1, the Summary | flags of C read again; error kept under the pointer in light and dark, and when pressed in the trial | `work:` the rule and its drawing told apart |
| 3 | Accepted: finding 4 | the tool now counts cut words: 0 to 6 / 0 to 7 / 0 for a menu, a list or a popover | `held:` `.ai-docs/craft.md`, "leaves no figure or word cut into another meaning" |
| 4 | Accepted: finding 4 | words read just before and just after each click | `bar:` S1 |
| 5 | Accepted: finding 6 | ADR 0092, "Drivers"; `tokens/space.tokens.json` | `work:` a driver read by half |
| 6 | Accepted: finding 6 | grounds read in the raw measures | |
| 7 | Accepted: finding 7 | A and B in forced colours: `1@-2 + 1@0` | `work:` one mode left out of a fix |
| 8 | Accepted: finding 9 | forms of `measures/tables.md` | `work:` two fixes never put side by side |
| 9 | Accepted: finding 3 | WCAG 3, "Pointer activation indicated (minimum)", core | `held:` `.ai-docs/crit.md`, "a requirement of principle 21 failed" |
| 10 | Accepted: "Target", finding 9 | the draft of WCAG 3 read again | `work:` the levels of WCAG 3 written |
| 11a | Rejected, then withdrawn: the lines of Motion are drawn and measured in A and D | `solutions/a` and `d`, `elevation.css`; `twins` empty for a menu over a dialog | |
| 11b | Accepted: finding 5, no heavier edge, and the test names the kinds | `cover-twins` of A and B: two windows, a menu and its submenu | `work:` a fix proposed with no drawing |
| 12 | Accepted: finding 12 | the five targets of the article read again | |
| 13 | Accepted: the sentence is gone | ADR 0089, "Decision" | |
| 14 | Accepted: finding 10, the row of the focus | ADR 0059 | |
| 15 | Accepted: finding 1 | the form with errors counted apart | |

### Rebuttal

11a went back once and was withdrawn. The critic added that a window needs a sign too, or one stack of four stays: finding 5 says it.

## Sources

- WCAG 3, W3C Editor's Draft, 9 December 2026, and WCAG 2.2 with "Understanding 1.4.11", as stored and read by `.ai-docs/sources.md`; APCA 0.1.9 as in `internal/contrast`; ARC, Public Beta Draft, 12 March 2023.
- The foundations of space and of motion; ADRs 0006, 0055 to 0061, 0079 to 0092; the tokens and `tokens/contrast.json` at the commit above.
- Figma, Main, read on 2026-12-25: Brand Foundations and Color Specification.
- The cases and the prototypes, at the commits above; the trial signed on 2026-12-24.
- The tool: `source/README.md` says how to run it again. Chromium without a window, Node 22, Go through `mise`, Python 3.14 with Pillow. Its proof plants 21 faults and finds each (`source/proof.txt`).

Not verified: names, roles and values, since no component exists; a screen reader; a finger; a real theme of forced colours; a second browser; any person.
