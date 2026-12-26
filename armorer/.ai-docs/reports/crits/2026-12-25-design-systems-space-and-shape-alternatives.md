<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Crit of design systems space and shape alternatives, 2026-12-25

- Skill: `/direzione-critica`
- Commit: `c1f4b426`, the head of `main` at the start of the run
- The work: a page that shows seven fictitious cases under three sets of rules for space and shape, A, B and C, and a fourth dialog, D. It is a prototype outside the repository, `~/.local/share/armorer/space-and-shape-prototypes-2/`, at its final commit `e03b7f79`
- A blind crit: one letter is the solution of today. No reader was told which, and none recognised it
- Part: `2026-12-25-design-systems-space-and-shape-alternatives/critique.md`, the briefs and the replies of the two critics, word for word
- Renders: beside this report, A, B and C from left to right, each window at 1:1. The readers judged pages with the icons, which stay out of the repository while their licence is not in it. The renders here were drawn again from the same commit without them: words stand in their place, and the first line of the page is longer. The ones the readers saw are in `~/.local/share/armorer/crits/2026-12-25-space-and-shape-alternatives/`

## Verdict

**Revise.** None of the three is enough alone. B serves the tasks best on a wide window; A has the better rules for a narrow one, for what lies still and for what floats; C fails as a general system.

Level: normal, because the run compares options before a decision and changes no published token. First crit of the work.

Three readers looked. The first critic, E, saw earlier copies of the page. The second critic, F, had an empty context and saw the final page alone. The lead, L, judged the final page anew, and froze that judgment before F replied. **The verdicts below are those of F and L on the final page**; those of E stand in "Before and after", and count where "Proposed direction" counts readers.

### By theme, the two verdicts

The verdict of F weighs more for the user: it saw neither the index page nor the Figma file, and it knew of no earlier round. Where the two differ, nothing is averaged.

| Theme | The critic, F | The lead, L | Same? |
| --- | --- | --- | --- |
| Grid and layout | B from 1024 px up; on narrow windows it loses to A and C | B; A below 896 px | yes |
| Shapes and corners | A, narrowly: its bracket is the only form both its own and useful; the corners of A and B are nearly the same | A, low confidence: round for what one operates, square for what one reads | the winner, not the reason |
| Edges and states | A, narrowly: its mark survives rest, error and disabled, and nothing else uses its form | B for the mark of what is chosen, A for what divides groups | **no**: question 3 |
| Spacing and density | B, high confidence, with 44 px for a finger | B, with a mouse | yes |
| Elevation and depth | A: in the dark the shadow of B is not seen and the page behind stays strong | B for what is on top, A for how far the page behind recedes and for windows in the dark | in the dark yes, in the light no: question 2 |

### By case, the two verdicts

| Case | The critic, F | The lead, L | The fact |
| --- | --- | --- | --- |
| Landing | B | B | At 1440 × 900 promise, actions and proof stand side by side in B; A stacks them, C needs five lines of title |
| Article | B, just over A | B, A close | A and B keep the contents beside the text; C puts them above it |
| Benchmark | B from 1024 px; none below | B; A below 896 px | 8 columns of 8 in A and B at 1440. At 390 B hides 618 px and the answer, A hides nothing but loses the column to compare |
| Dashboard | B wide, A on a phone | the same | The shortest page is B, 4126 px against 6111 in C; on a phone only A shows a whole run |
| Settings | A | B | **They differ.** F: with text at 200 % A keeps each control beside its name, 10,288 px against 12,253. L: the controls of B share one left edge near their text |
| Desktop application | B, clearly | B, clearly | 16 whole rows of tokens against 6 and 6, and only B shows Save |
| Form with errors | B, narrowly: its least sure | B, narrowly | The box ties each error to its disk; A does it with a rule |
| Menus | A | B | **They differ.** F: the contour is clear in both themes. L: the ground of B lifts the menu with one line instead of three |
| Dialogs | A | A | Strongest words behind, Lc in the light and in the dark: A 27.9 and 10.5, B 54.8 and 52.0 |

### Blocking faults, and where to see them

Each was found again on the final page, and each is the fault of a rule, but for the last.

| Solution | Fault | Page, theme, window |
| --- | --- | --- |
| A | None of its own | |
| B | Wide tables are cut with nothing that says so, and the answer is in the part cut (4) | Benchmark, light, 390 × 844 and 768 × 1024, at "Every measure of each layout"; dashboard, light, same windows, at "Runs" |
| C | An open layer erases the words around it (1) | Settings, state "A menu in a dialog", 1440 × 900; form, state "A list of choices in a dialog"; dashboard, state "Menu of a row"; both themes |
| C | What is chosen in a group is almost unmarked, and once disabled not marked at all (2) | Settings, light, 1440 × 900, at "Who gets an answer" |
| C | The table that answers is cut on every wide window, beside empty page (3) | Benchmark, light, 1440 × 900, 1920 × 1080 and 2560 × 1440 |
| A, B, C | The title of a dialog breaks inside its words, and a field leaves the dialog (5): first a fault of the pages, then a rule all three lack | Form, state "Dialog: choose a disk", light, 390 × 844, text at 200 % |

### What kind of conclusion each one is

| Conclusion | Kind |
| --- | --- |
| A menu or a list of C, by itself, erases from 7 to 25 whole words that it does not cover: 7 of 86 in the settings, 9 of 108 in the dashboard, 24 of 73 in the form, 24 of 144 in the benchmark, 25 of 158 in the desktop application. A dialog of C erases up to 32 of 89. A and B erase none | Measured |
| The price of A and B is words cut in half by the edge of the layer: at a menu or a list up to 6 in A and 7 in B, at a dialog up to 18 and 8, at a window up to 9 and 16. C cuts none but at its windows, up to 13 | Measured |
| A word cut in half costs less than a word erased: it shows that something covers it | Aesthetic judgment |
| C hides 84 px of the comparison at 1440, 1920 and 2560 | Measured |
| At 390 B hides 618 px of both tables, A none | Measured |
| B shows 16 whole rows of tokens in one window, A and C 6 | Measured |
| C is 23 to 48 % longer than B on the six pages that scroll | Measured |
| The words behind a dialog recede to Lc 27.9 and 10.5 in A, and stay at 54.8 and 52.0 in B | Measured |
| With forced colours the grounds and shadows of the layers are gone, and only lines part them, `forced-colors-windows-1440.png` | Measured |
| A draws 44 lines in the first window of the dashboard, B 81; on the other pages but the desktop application they are close | Measured |
| At 200 % text the title of a dialog breaks inside its words in all three | Measured |
| Round for what one operates and square for what one reads | Aesthetic judgment |
| A's bracket and C's axis are recognisable; B looks like any tool | Aesthetic judgment |
| Three contours are too many when layers stack | Aesthetic judgment |
| A box around each group is the default look, and costs B its face | Aesthetic judgment |
| Which layer is on top is said at a glance | To test with people |
| The bracket is found as fast as the bar | To test with people |
| The dashed edge says "not available" better than grey text | To test with people |
| A line under a value says "read only" better than plain text | To test with people |
| Fewer lines make a dashboard quicker to read | To test with people |

## First look

Written before the first critic was launched and before any measure of another session was opened.

- What they say. A: a quiet technical manual, where what you operate is rounded and what you read is square, and a small bracket holds what is chosen. B: a working tool, compact and boxed, where what lies on top looks on top. C: a printed specimen hung on one vertical axis, all lines and right angles, with a violet dot on where you are.
- To whom. A and B speak to someone with a task to finish; C to someone who looks at a poster of a result.
- What makes them different. A by its bracket and by the parallel contours of its layers; C by its axis and its dot; B by nothing one could name, only by being easy to use.

F, who read none of this, saw the same three: "a precise instrument, drawn with lines", "a compact, familiar product tool", "a typeset sheet hung on an axis".

## Against the references

The interface row of the level references of the project: `space-live-cloudscape-table` (ordinary), `type-linear-app` (good), `govuk-table` (excellent). None was chosen for space and shape, so this is a rough measure.

- B reaches "good" for density and falls to "ordinary" for its boxes: a figure in a rounded box is what any console ships.
- A is nearer to `govuk-table`: groups held by rules and space, no box around text.
- C has the air of `govuk-table` without its economy: there the table keeps its whole width.
- None reaches "excellent": no solution keeps a table readable from 320 px to 2560 px.

## Creative rubric

| Criterion | A | B | C |
| --- | --- | --- | --- |
| Idea | One can name it: a bracket holds, parallel lines lift | None beyond "compact" | The strongest: one axis, labels to its left |
| Distinctiveness | Bracket and contours, at menus and windows | Low, `dashboard-1440-light.png` | High, `landing-1440-light.png` |
| Specificity | Holds with another name, but for the contours | Holds for any admin tool | Holds for any printed report |
| Fit | Evidence yes; tool partly | Tool yes; evidence partly | Evidence read once; tool no |
| Simplicity | Fewest lines at rest, too many when layers stack | 81 lines in the first window of the dashboard | Few lines, much space, a box on each "More" |
| Coherence | Rounded dialogs hold square code; the readers differ on whether it reads as meant | The ring inside a rounded menu is square | Whole on a page, broken where a layer opens |
| Craft | The veil turns the black hero grey | One lower line for disabled and for chosen | Cut tables, erased rows |

## System rubric

| Criterion | Result | Proof |
| --- | --- | --- |
| Fidelity | NOT APPLICABLE | Nothing is built, and the tokens were closed to a blind crit |
| Completeness | FAIL | No solution keeps both the comparison and its answer in a table below 896 px (4, 9) |
| Generativity | FAIL | No solution has a rule for the head of a dialog, for the order of columns, or for which window stands on which |
| Accessibility | FAIL | Text at 200 % breaks the dialogs in all three (5). Forced colours, seen on two pages: marks and layers hold in A and B; in C "Fast" and "Saving" cannot be told apart, `forced-colors-settings-1440.png` |
| Behaviour | FAIL | The same faults; keyboard and focus order: NOT SEEN, the pages show held states, not a session |
| Words | NOT APPLICABLE | The content is the same in all three and was not judged |

## Findings

"Found by": L the lead, E and F the critics, each with the number of its own list. The kind is concept, composition or execution.

| # | Solution | Finding | Gravity, kind | Render and evidence | Fix, and how it will be seen | What the fix costs the character | Found by |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 1 | C | An open layer erases words it does not cover: both choices "When they start", the disks one is filtering, the head of the table and "Delete the logs". From 7 to 25 words at each menu or list, none in A and B, which cut up to 7 in half instead | blocking, concept | `settings-menu-in-dialog-1440-light.png`, `form-list-in-dialog-1440-light.png`, `dashboard-row-menu-1440-light.png` | A layer covers its own rectangle and nothing else; the same three renders | Its flatness: a layer then needs an edge it can stand on | L, E1, F1 |
| 2 | C | In a group the chosen one is a 1 px edge a little darker; disabled, "Its cable" and "Anywhere" are the same; the one under the pointer looks more chosen than the chosen one | blocking, execution | `settings-disabled-choice-1440-light.png`, `dashboard-held-states-1440-light.png` | A mark for "chosen" that no other state uses and that every state keeps; the same renders | None | F2; L and E5 for the pointer |
| 3 | C | The comparison table is cut on every wide window, beside empty page | blocking, composition | `benchmark-table-1440-light.png`: a box of 1328 px for 1412 px of table | A table leaves the axis and takes the width it needs | The axis stops at tables | L, E2, F5 |
| 4 | B | Below 896 px a wide table is cut between two columns and looks complete | blocking, composition | `benchmark-table-390-light.png`: it ends after "One NVMe"; at 768 after "monadOS", before the difference | Rule 8; the tables at 390, 600, 768 and 896 | None | L, E3, F3 |
| 5 | A, B, C | At 200 % text on a phone the title of a dialog breaks inside its words, and "Kind" leaves the dialog | blocking, execution | `dialog-text-200-390-light.png`; "The dialog at 200 %" below | The title on its own row, a field never wider than its dialog; the same render at 390 and 320 | None | E4, L |
| 6 | B | In the dark a window has the ground of the page, its shadow is not seen, and the page behind a dialog stays strong | important, execution | `desktop-two-windows-1440-dark.png`; Lc 52.0 behind a dialog, against 10.5 in A | Rule 1 and question 2 | None | L, E11, E12, F7 |
| 7 | A | Contours pile up: three lines on a window, two on a menu, in the colour of the rules of a table | important, concept | The same render | One contour, on the top layer | Its most own form is reduced | L, E13, F18 |
| 8 | A | The desktop application loses its lists, and Save is below the fold | important, composition | `desktop-1440-light.png`: 6 whole rows of tokens against 16 | Lists side by side from 1024 px, compact rows for a tool | None | L, E8, F14 |
| 9 | A | A table becomes records too early and for every task: at 960 no column can be compared; sorting and "choose all" go with the head | important, composition | `dashboard-table-390-light.png`: the head is not drawn, and no control in sight sorts or chooses all | Rule 8 | None | E9, F4 |
| 10 | C | Space delays the task | important, composition | Heights at 1440, A / B / C: dashboard 4170 / 4126 / 6111, settings 4566 / 4601 / 6743, form 4206 / 4357 / 5511 | Half the space inside groups, the same between them | Some of its air | L, E6, F6 |
| 11 | B | Targets under a finger are smaller where actions are densest | important, execution | At 390, 70 of 90 targets of the dashboard are under 44 px, 3 of 87 in A and 1 of 90 in C; none is under 24 px and crowded | 44 px for a coarse pointer, compact for a fine one | None | L, E10, F9 |
| 12 | A | Disabled and quiet look alike: "Apply" beside "Discard" | important, execution | `settings-1440-light.png` | An edge of its own, rule 6 | None | L, E17, F15 |
| 13 | B | One lower line means two things: thin is disabled, thick is chosen, side by side on one control | important, concept | `settings-disabled-choice-1440-light.png` | Rule 6 for disabled, the lower line for chosen alone | None | F16, E17 |
| 14 | B | Interchangeable: a box around each group that needs none | important, concept | `dashboard-1440-light.png` | Rule 2 | It gains one | E18, F17, L |
| 15 | B | Between phone and desktop the title of a run gets about 110 px and five to seven lines | important, composition | `dashboard-table-390-light.png` | The title on a line of its own | None | E21, F12 |
| 16 | C | The violet dot means "you are here" and also "this is the result"; "More" is a box on every row | important, concept | `desktop-1440-light.png`, `benchmark-table-1440-light.png` | The dot for the result only, no box on the actions of a row | Loses the dot in navigation | L, E7 |
| 17 | D | It mends the dialog of C and not its menus | important, concept | `dialog-of-d-1440-light.png`, right: the two choices are gone | As 1 | As 1 | L |
| 18 | B | At a zoom of 200 % the fixed first column runs over the next headings | important, execution | Dashboard, state "Menu of a row", light, 1280 × 800 zoomed to 200 %: "Merge" over "Started" | An opaque column with its own edge, free when it takes over a third of the width | None | F8 |
| 19 | A, B, C | In a table with fields the wrong value cannot be read: 84, 80 and 84 px at 390 for a name of 177; in C 98 px at 1440 too | important, composition | Settings, light, at "Keyboards with a layout of their own" | On a phone a field takes the full width, its error the whole row | None | F11, E16 |
| 20 | A, B, C | At a zoom of 200 % a long menu is cut on a clean edge and seems complete | important, execution | As 18: "Delete the logs" is out of sight in all three | The cut goes through an entry, or a cue says "more" | None | F10 |
| 21 | C | At 320 the dialog cuts its own close button | important, execution | Form, state "Dialog: choose a disk", light, 320 × 640 | The button inside the margin | None | F13 |
| 22 | C | A pointed row takes the ground of the chosen one | minor, execution | `desktop-held-rows-1440-light.png` | One ground, one state | None | L, E20 |
| 23 | A, D | In the light theme the veil turns the black hero grey | minor, execution | `dialog-of-d-1440-light.png`, left | A veil that darkens what is dark | None | L, E14, F19 |
| 24 | A | The bracket is fragile: a "(" in the margin of a list | minor, execution | `article-scrolled-1440-light.png` | Question 3 | It is the character | L, E15 |
| 25 | A | The column of names breaks them into up to four lines at 1024 | minor, composition | Benchmark, light, 1024: 3 or 4 lines in 5 rows of 11, 2 in B, 1 in C | A least width for the column of names | None | F20 |
| 26 | A, B | Corners inside corners follow no rule: square code in round dialogs in A, a square ring in a round menu in B | minor, execution | `form-list-in-dialog-1440-light.png` | Rule 4 | None | F21, E |
| 27 | C | The contents of the article lose their levels and push the text down | minor, composition | Article, light, 1440: options and chapters stand in one grid, above the text | Kept at the side, with an indent | None | F22, L |

### The dialog at 200 %

It is a fault of the pages first. In all three the title shares one row with the button that closes, and may break anywhere: 5, 3 and 4 lines for "Choose a disk". With the title on a row of its own, and no rule touched, it takes two lines of whole words in A, B and C.

A rule common to the three makes it worse: margins and gaps grow with the text, from 28 to 56 px in A and C and from 24 to 48 in B. With the side margins alone halved, the title is whole in B and still takes three lines in A and C. The field "Kind" leaves the dialog in every trial.

So it is corrected in two places: in the dialog, the row of the title and the width of a field; in the rules of space, one that is missing, what yields first when the text grows and the window does not (rule 9).

### To decide

Asked of the manager session, which answers for the user. It supports the proposed direction of each row, the fifth after the comparison; **the choice stays open, for the user**, who asked to see research, alternatives, prototypes and conclusions before anything changes. None is a one-way door: removing or renaming a published token would be one, and belongs to the design that follows.

| # | Question | The positions | What would decide | Proposed direction, supported by the manager session |
| --- | --- | --- | --- | --- |
| 1 | Which direction goes on? | All three readers would sign a mixture that starts from the grid and the density of B. If it does not hold, F falls back on A repaired; E too, if the phone comes first | How much of the use is on a phone, and the mixture drawn on the five pages F names | The rules of "Proposed direction" |
| 2 | How is a layer told from what is under it? | F: one contour. E: a raised ground in the dark, a shadow in the light. L: a ground in the light, contours in the dark | The test of rule 1. Forced colours already say that a ground or a shadow alone fails, `forced-colors-windows-1440.png` | The principle now; the form drawn from zero and chosen on the render |
| 3 | How is the chosen one marked? | E and F: the bracket. L: the bar, which holds in a list, a tab and a group | Both drawn from zero on rows of 36 px, beside the ring of the focus and the rule of the row: if the bracket touches one of them, the bar | Draw both, choose on the render |
| 4 | How is a read-only value shown? | E: a line below it. L: plain text, since a line looks like a field to fill. F did not judge it | People asked which fields they can change | A line below, once what is disabled has another form |
| 5 | Is the edge of what is disabled broken or whole? | E, F and L: dashed. The internal crit: solid and dimmed, dashes in forced colours alone | A bar of ten buttons, four of them off, and a form while it is sent, each with three edges: dashed as live, dashed and dimmed, solid and dimmed; light, dark, forced colours. People asked which buttons work, and where the fields are: fewest errors, then the least time | Draw the three from zero, choose on the answers |

Two cases have no question of their own. Settings: a build of both, with text at 200 %, and people asked to change the third control. Form: people asked to mend the third disk of four.

### Proposed direction

Rules, not pieces of a prototype. The pages are fictitious examples: the design that follows starts from the problem and does not open them. "Readers" counts who supports the rule, of three; E judged on earlier copies. The manager session supports them in this form, rule 4 as narrowed once the readers were counted. One density and no shadow were signed by the user: the rules say what the evidence shows, and the user decides whether to reopen them.

| # | Rule | Readers |
| --- | --- | --- |
| 1 | What floats is told from what is under it in both themes, never by a shadow alone, and the page behind a dialog recedes without losing a word | 3 of 3 on the principle; the form is question 2 |
| 2 | A still group is divided from the next by a rule and by space, not by a box | 3 of 3 for the figures of a dashboard; 2 of 3 as a rule with no exception: F keeps a box for an object that repeats, as a disk in a form |
| 3 | A layer covers its own rectangle, and nothing else changes place or disappears. Its price is known: its edge cuts some words in half, up to 7 at a menu, and the design that follows says how it keeps them few | 3 of 3 on the rule; the price was counted after they had judged |
| 4 | One stated rule for every corner, the inner ones too | 3 of 3 on having one; "round to operate, square to read" is L alone, so it is one candidate and not the direction |
| 5 | One mark means "chosen", and no other state uses it | 3 of 3; the bracket 2, the bar 1: question 3 |
| 6 | What is disabled has a form of its own, dimmer than what works and told without a ground, and keeps under it the mark of what is chosen: the value in force is always readable | 3 of 3 on a form of its own, and on the dashed edge among the three they saw; whether the edge is broken or whole is question 5. 2 of 3 on the mark that stays, F and L: E did not look at it |
| 7 | Density follows the task and the pointer: compact in a tool with a mouse, 44 px under a finger | 3 of 3 |
| 8 | A wide table declares its task. To compare: it keeps its columns, the name above the row, the difference first, and a cut that is seen. To act on: each row becomes a record, with "sort" and "choose all" above | 2 of 3 on the two kinds, F and L; E asks records for every table below 600 px, and the form with columns above |
| 9 | When the text grows and the window does not, margins yield before words do | 2 of 3, E and L; F did not judge it |

**The test of rule 1.** The two windows and the menu of the desktop application are drawn again from zero, in each candidate form, in four conditions: light, dark, forced colours, and a screen at its lowest brightness. A form passes when:

- five people, shown each image for one second, all point at the top layer, in all four;
- the line or the ground that parts the top layer from what touches it keeps 3:1 on each side, in both themes, the ratio WCAG 2.2 asks in 1.4.11 for what identifies a control, borrowed here for a layer;
- no word that the layer does not cover disappears: 0, by the count that gives 0, 0 and 9 at the menu of the dashboard. The words its edge cuts are counted beside it, 6, 7 and 0 there today, with no limit proposed;
- the strongest words behind a dialog stay at or below Lc 30 in both themes: A passes today with 27.9 and 10.5, B does not.

The five people, the second and Lc 30 are proposals of this crit, not a standard.

**Who decides the kind of a table, rule 8.** The design of the experience, once for each table, before its form, by one question: does the reader look down a column, or act on a row? When both, the first task that the brief of the page names wins, and the other keeps its tools: a table to compare may still open a row, and records may still be sorted. The component asks for the kind and has no default: a table that does not say it does not build, so no product chooses by chance.

`mixture-1440.png` tries a part of the direction, the corners of A on B, with the layers of B and then of A: it holds as one system, with one seam, a notch between joined choices when each is rounded by itself. The other rules have no render yet, so whether the whole holds is not shown. F names the five pages to draw first: the two windows in the dark, the dashboard at 390, the benchmark at 768, the settings with text at 200 %, the dialog of the form at 320.

### Proposal for a bar

Awaiting the yes of the user; nothing is changed. In "Renders" of `.ai-docs/craft.md`, after "Render the worst case too: … each theme and density.":

> The smallest window and the largest text are looked at together, once with a layer open.

It would have caught finding 5, which the lead missed at first and F did not name. No case of `.ai-docs/evals/` can hold it yet: the renders of the project read "none".

## Character

What must survive the next round:

- From A, the economy: groups held by rules, one form that says "this is the one", and layers that hold in both themes.
- From B, how much of the work is in sight at once.
- From C, the clearest "not available" and the courage of one alignment, for a page that is only read.

The risk of the direction is a correct system with no face: B lends the frame and has the least of its own. Questions 2 and 3 are where the character is won or lost.

## Before and after

Only what changed between the earlier copies and the final page, by any reader.

| What | Before | After | Why |
| --- | --- | --- | --- |
| Elevation, the critic | E: B for menus and windows, A for how the page recedes | F: A | Another reader, and the dark theme weighed more |
| Elevation, the lead | B in the light theme, A in the dark | The same for layers; A for dialogs in both themes, by the numbers | Lc 10.5 against 52.0 in the dark |
| The rule for what floats | "A ground of its own and a shadow, in both themes" | Rule 1, a principle and a test | F and L against it in the dark; with forced colours ground and shadow vanish |
| Edges and states, the critic | E: B, narrowly | F: A, narrowly | The mark of A survives error and disabled; the lower line of B means two things |
| Settings; menus, the critic | E: B in both | F: A in both | Text at 200 %; the dark theme |
| Form with errors, the critic | E: A, very narrowly | F: B, narrowly | Two readers near the middle: only people can settle it |
| Narrow tables | Records for every table on a phone | Two kinds, by task | F: records lose the column, the sorting and "choose all" |
| Corners | "Round to operate, square to read" as a rule | One candidate | F and E do not support it |
| C, menu of a row | The row it acts on was erased | The row stays; 9 words of 108 erased | The page was corrected; the old count is not comparable and is dropped |
| C, chosen row in a list | The hardest to find | The quickest, by dot and ground | The page was corrected |
| Lines in the first window of the dashboard | 43, 101, 44 | 44, 81, 44 | The page was corrected; "less than half of the lines of B" falls |
| Disabled choice in C | Not seen | Blocking, finding 2 | F; the lead had missed it |

Two conclusions of the first measures no longer hold, on targets that are too small and on words erased. Nothing here rests on them: the numbers were taken again on the final page. The first count there was wrong too in its shares, "35 of 128" at the menu of the settings and "28 of 103" at the list of the form: it added the words erased by the dialog to those erased by the menu over it, and compared readings taken at different moments. Each layer now has a reading just before and one just after. Finding 1 stays blocking, for what is erased and not for how much: both choices of a question, the disks one is filtering, the head of a table. In the dashboard the counts alone would not decide: 9 words erased in C, 6 and 7 cut in A and B.

## Independent critique

- Level: normal, because the run compares options before a decision and changes no published token. The manager session asked for a second critic when the page changed.
- Critic: `.claude/agents/critic-visivo.md`, two in turn: E on the earlier copies, resumed once, and F on the final page.
- Count, E: 21 findings: 21 accepted, 0 rejected, 0 to decide; 0 withdrawn, no rebuttal. Cost: 193,489 tokens and 7.2 minutes, then 227,804 tokens and 3.3 minutes.
- Count, F: 22 findings: 22 accepted, 0 rejected, 0 to decide; 0 withdrawn, no rebuttal. Cost: 234,266 tokens, 7.6 minutes.

### Brief

In `critique.md`, word for word. Each critic received renders with shuffled letters, in two different orders, and a command that opened any state without showing its path. Neither received the index page, the bar on space and on shape, or a verdict of the lead; F was not told that another critic had looked.

### Reply

In `critique.md`, word for word.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| E1, E5 | Accepted | Found again on the final page, findings 1 and 2 | `work:` rules of C |
| E2, E6, E7, E20 | Accepted | Found again: 1328 px for 1412; the heights; the dot; one ground for two rows | `work:` rules of C |
| E3, E10, E18, E21 | Accepted | Found again: 618 px hidden; 70 targets under 44 px; the boxes; the title at 110 px | `work:` rules of B |
| E4 | Accepted | Its render shrank the window to 195 px. Rerun with only the text enlarged at 390 px, it holds | `held:` `.ai-docs/craft.md`; "Proposal for a bar" asks the next rung |
| E8, E9, E13 | Accepted | Found again | `work:` rules of A |
| E11, E12 | Accepted | `#121319` for the window and for the page; Lc 52.0 | `work:` a rule of B |
| E14, E15 | Accepted | Seen by the lead too | |
| E16 | Accepted, widened by F11 | 208 px for a name of 239 in A at 1440 | `work:` no rule for a field in a table |
| E17 | Accepted | "Apply" beside "Discard" | `work:` rules of A and B |
| E19 | Accepted, as a fault of the page; mended there, so not in the findings | The headings now stand over their columns | |
| F1 | Accepted | The same words gone in the lead's renders | `work:` a rule of C |
| F2 | Accepted | Rerun: the two disabled choices have the same edge, ground and ink | `work:` a rule of C. The lead had looked at rest and at the pointer alone |
| F3 | Accepted, its gravity raised from important to blocking | The part cut holds "Against Plain NixOS", the answer of the page | `work:` a rule of B |
| F4 | Accepted | Rerun: at 390 the head is not drawn in A, and no control in sight sorts or chooses all | `work:` a rule of A |
| F5 | Accepted, raised to blocking as finding 3 | The same cut at 2560, where there is room | `work:` a rule of C |
| F6 | Accepted | The same heights | |
| F7 | Accepted | Measured by the lead and by another session: 52.0 and 10.5 | `work:` a rule of B |
| F8 | Accepted | Rerun: "Merge" over "Started" | `work:` no rule for a fixed column |
| F9 | Accepted | Rerun: 44 controls of 36 px and 5 of 34 | |
| F10 | Accepted | Rerun: the cut falls on a separator in A and C, after an entry in B | `work:` no rule for a menu taller than its window |
| F11 | Accepted | Rerun: 84, 80 and 84 px for 177 | `work:` no rule for a field in a table |
| F12, F14, F15, F17, F18, F19 | Accepted | Seen by the lead or by E too | |
| F13 | Accepted | Rerun at 320 | |
| F16 | Accepted, raised from minor to important | E17 met the same line as "unfinished"; the two marks share one place on one control | `work:` a rule of B |
| F20 | Accepted | Rerun: 3 or 4 lines in 5 rows of 11 | |
| F21, F22 | Accepted | Seen in the lead's renders | |

## Compared with the internal crit

Written after the first commit of this report, when the crit of the rules of today was opened for the first time: `2026-12-25-design-systems-space-and-shape-foundations-3.md`, made on the pages signed on 2026-12-24. From here on nothing is blind: the square corner, the dashes, the violet node and the layer that blanks what it touches are the rules C draws, so **the solution of today is C**. No verdict above was changed after that; one rule of the direction was, rule 6, and question 5 is new.

Of its 33 rules, 20 get the same verdict here, 5 differ in whole or in part, 8 were not seen here. An agreement is worth less than it looks: every reader of both crits is a model, and no person has tried either page.

### What it replaces or removes

| # | Rule | There | Here | The proof it stands on, and which weighs more |
| --- | --- | --- | --- | --- |
| G2 | The column of names, 528 or 320 px | Replace | Same: finding 3 | Measured, both. There, names that start at four places; here, a table cut beside about 300 px of blank. Ours weighs more, because it shows what is lost |
| G5 | The jump at 1200 px | Replace | Not seen: no render at 1199 and 1200 | Measured there: the text moves by 246 px and narrows as the window grows. It stands alone, and is enough |
| G6 | One composition for every page | Replace | Same: C fails in tables, forms and tools, and wins no case | Measured there: 0 px left for the text in a pane of 600. Here seven cases, by two readers. Together the strongest of the ten, with D3 |
| B4 | Dashes for what is disabled | **Replace**, but in forced colours | **Kept by three readers of three** | "The dashed edge" below: neither proof is enough |
| S5 | 57 px as the only row | Replace | Same: rule 7 | Measured, both: 11 rows against 15 there, 6 against 16 here. That more rows help the task is a judgment in both |
| S6 | One density | Replace | Same: rule 7, 3 of 3 | As S5. The user signed one density at the start of the brief: only the user reopens it |
| D2 | What covers has the ground of the page | Replace | Same, with a limit: rule 1 | Measured there: contrast 0 between a menu and the page in the dark. Measured here: with forced colours a ground of its own vanishes too. Ours weighs more for the fix: a new ground alone would replace one fault with another |
| D3 | What a cover touches goes blank | Remove | Same: finding 1, blocking, 3 of 3 | Measured, both: 14 words outside a dialog there; from 7 to 25 at each menu or list here, against none in A and B. **The reason for the rule is real, though:** there a menu cut no word once nothing was erased, here, on denser pages, up to 7. Ours weighs more on both sides. Erasing still loses: it takes more whole words in every list, and among them the ones the person needs. The most certain conclusion of the two crits |
| D4 | Behind a dialog, the ink and the dashes of what is disabled | Replace | Same: rule 1 | Measured, both: Lc 69.8 and 61.0 there, the same numbers here, against 27.9 and 10.5 in A |
| D6 | Nothing says what a cover over a cover is | Replace | Same: findings 1 and 6 | Seen there on a list in a dialog; here two windows and a menu too, where a window loses its words. Ours weighs more: more levels, in three solutions |

### The dashed edge

Two verdicts, and no middle between them.

| | There: replace it by a dimmed ink and a solid dimmed edge | Here: keep it |
| --- | --- | --- |
| Proof | Behind an open dialog "Milliseconds", truly disabled, and "Entry before", only out of reach, are drawn the same. Six broken outlines are the loudest texture of the page. The dashed edge has the colour of a live one | A disabled button without an edge reads as a quiet one in A; the lower line of B means "chosen" too. L and F called the dash the clearest "not available", and E took it too |
| What it does not prove | The first two are faults of D4, which both crits replace: once a page behind a dialog takes no dashes, they are gone. The third is a fault of the colour, not of the dash | The three compared it with A and with B alone. **Nobody here saw a solid dimmed edge**, so the dash won against two weak rivals. "Clearest" is a judgment, not a measure |

Two facts of this run, one for each side. In C the edge of "Apply", disabled, and of "Review the changes", live, are the same colour, in both themes: there they are right, it is as loud as what works. While a form is being sent, C draws 12 lines in 672 pieces, and yet it is the only one of the three where a field still looks like a field: in A only the words are left (`form-sending-1440-light.png`).

Four points follow from the two proofs together: no dashes behind a dialog, an edge dimmer than a live one, a sign that forced colours do not take away, and the mark of what is chosen kept under it. Dimmer is allowed: WCAG 2.2, 1.4.11, asks no contrast of a control that is off. The shape of the edge, broken or whole, is not settled by any proof we have. **It goes to people**: question 5, and rule 6 no longer names the dash as decided.

### The other 23

| # | Rule | There | Here |
| --- | --- | --- | --- |
| G1 | The seam | Refine: the signature of a page that proves, and no more | Same: the axis helps in short facts and hinders in tables, forms and tools |
| G3 | The widest page | Refine; calm or waste, a judgment | Same, and further: it is waste when a table is cut beside it, which is measured |
| G4 | The top bar at the margin | Keep | Not seen alone |
| G7 | No grid of columns | Needs validation | **In part**: the grid of B wins, but it came with everything else of B, so the grid alone is still untried |
| B1 | An edge of 1 px on what answers | Keep | Same: a button without an edge is one of the doubts about A and B |
| B2 | 2 px for what acts now | Refine | Same, and graver: under the pointer a choice looks more chosen than the chosen one, finding 2 |
| B3 | Pressed draws two lines | Refine | Not judged |
| B5 | The ring of the focus after a gap | Keep | Same: clear in the three, in both themes |
| B6 | Chosen: node and raised ground | Refine | Same: one ground for a pointed and a chosen row, finding 22; a dot with two meanings, finding 16 |
| B7 | No state told by a ground alone | Keep | Same, with a proof more: `forced-colors-settings-1440.png` |
| B8 | A line between rows only where distance misleads | Keep | **In part**: both refuse boxes; the readers here also want a line between still groups, which there are told by distance. To test with people |
| B9 | The two edges of a dialog | Refine, left open | **In part**: D, with contours and a veil, keeps every word of the page behind it, and C does not. How many lines is question 2 |
| S1 | The blank line as origin of the distances | Keep | Not seen: a page does not show where a number comes from |
| S2 | Four distances and no other | Refine: smaller ones for the inside of controls | Same direction: finding 10 |
| S3 | Twice around a group | Refine | Same: the settings are 47 % longer than in B |
| S4 | 14 px between a claim and its proof | Keep | Not judged alone |
| S7 | Paragraphs one line apart | Keep, for prose | Not judged alone |
| S8 | 44 px for what answers | Refine | Same: 44 px under a finger, less with a mouse, rule 7 |
| S9 | Smaller distances on canvases | Needs validation | Not seen: no canvas among the cases |
| C1 | Square corners | Needs validation, all judgment | Same: A wins narrowly, for its bracket and not for its corners; one reader of three wants round and square by function |
| C2 | No radius token | Follows C1 | Same |
| D1 | No shadow | Needs validation: no version was ever drawn | **In part**: here one was. In the light it lifts a menu; in the dark it is not seen, and with forced colours it vanishes. So it may help and can never be the only sign. The user signed "no shadow" as taste: only the user reopens it |
| D5 | A dialog stands on what it is about | Refine | Not judged |

### What the comparison changes

- It confirms the core of the direction: levels, no erased words, more than one composition, a second density.
- It takes the dash out of what is proposed as settled, and adds question 5.
- It adds what this crit could not see: the jump at 1200 px, to be tried in any grid that follows.
- It leaves two choices that only the user reopens, since the user signed them: one density, and no shadow.

## Sources

- The prototype page and its cases, opened in the pinned Chrome headless shell 159.0.8154.112 with the network closed, driven by a script of this run: windows of 320, 390, 768, 960, 1024, 1440, 1920 and 2560 px, both themes, text and zoom at 200 %, forced colours emulated on two pages. Read on 2026-12-25. ImageMagick 7.1.2-18 joined the renders.
- The numbers of another session on the final page, `~/.local/share/armorer/space-and-shape-controls/numbers-e03b7f79.md`: targets, words erased, lines, words behind a dialog. Opened after the lead had frozen its judgment and F had replied. That session corrected the file on the same day, for the words erased and for the targets of each solution; the corrected one is used. The lead measured the words behind a dialog by itself, with the same result, and counted the words erased again: the same at each layer it counted, but for 22 against 24 at the list of the form. By its own threshold the menu of the dashboard cuts 9 words in A and 6 in B, against 6 and 7.
- `.ai-docs/crit.md`, `.ai-docs/critique.md`, `.ai-docs/craft.md` without its sections on space and on shape, `.ai-docs/agency.md`, principles 19 to 21; the level references named above.
- `2026-12-25-design-systems-space-and-shape-foundations-3.md`, the crit of the rules of today, opened after the first commit of this report, for the comparison alone.
- WCAG 2.2, 1.4.11, by a search on w3.org on 2026-12-25.

What the lead saw that a blind reader should not, all before any judgment was written, and none of it made it recognise a solution:

- In the Figma file of the brand: Strategic Foundations, Visual Alignment, five cards of colour and two wallpapers. The nearest sentences ask for quiet surfaces and controls in Product, with alignment, spacing and type to show what matters first. The scales Flat–Spatial and Sparse–Dense were read too: a signed preference, taken as no proof. Density and elevation are judged here by the tasks alone.
- By a search, the beginnings of three lines of the craft on space and shape: the scale comes from the type, the inner corner is the outer less its margin, a surface and a border come before a shadow.
- In `.ai-docs/topics/design.md`, the numbers of some decisions and one line on the margins of a page.
- In the index of the prototype, a table of the colour roles with a column "Before". It matched no letter whole, and no critic saw it.

F saw, in the list of changed files of its session, the names of the files of this report, and opened none.

Not verified:

- Which solution is the one of today: not looked for. It came out only with the comparison, after the first commit.
- The keyboard, a screen reader, a real finger, a real screen at its lowest brightness, Firefox and Safari; forced colours on the other pages.
- The proposed direction as a whole: only the part in `mixture-1440.png` has a render.
- Whatever "What kind of conclusion each one is" marks "To test with people": nobody but the three readers looked.
