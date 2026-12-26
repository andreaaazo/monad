<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# System of the space and shape alternatives, 2026-12-25

**Fictitious examples, made only to compare rules. Not the design of any product or component: every real design starts from its own problem.**

- Skill: `/sistema-progetta`
- Commit: `debb0a9b` for the rules of today, read in the worktree `space-and-shape-prototypes`; `e03b7f79` for the pages compared, the images and the measures of the layout.
- The first blind critique saw the pages at `3cde3beb`, and the measures are of `e03b7f79`. The difference: between the two, each solution was drawn again where its page did not follow its own rules, "Are the solutions drawn as their rules say?". It then read the final pages again, with a new critic, and its report is of `e03b7f79` too.
- The page that compares them: `2026-12-25-space-and-shape-alternatives/source/index.html`. How to build and open it is in the `README.md` beside it.

## Summary

- The rules of today were tried on seven real cases against two other sets of rules, with the same words, colours, type and icons. Today's rules hold on a page that is read, and fail on dense pages, on narrow changes of width, on controls that are chosen or in error, and on what covers.
- Of 33 rules: 8 Keep, 10 Refine, 10 Replace, 1 Remove, 4 Needs validation. They were provisional until the blind critique read the final pages. It changed one, the edge of what is disabled, and agrees with the rest or did not judge it: "Against the blind critique". Nothing here changes a token, a document of the foundations or a decision: the user chooses.
- What is measured says that today's spacing costs room at every width, and today's grid in wide windows only. It does not say that another solution is quicker or clearer to use: that needs people. The measures cannot see corners: they are a choice of taste and identity, and it is the user's.
- Most faults found in the pages while they were judged were in the drawing of today's rules, and made them look worse than they are. So every rule of each solution was checked against its text, one by one, and each slip mended: "Are the solutions drawn as their rules say?". What is left in C is what its rules say, or what they do not say.

Level: normal, because this run only proposes. The design that adopts any of it is at the full level.

### Which letter is which

Only this report says it, because the critique that follows must not know.

| Letter | What it is | Its idea |
| --- | --- | --- |
| C | **The rules of today**, in their best form | Names on the left of one line, what is read on the right; distances of 14, 28, 56 and 112 px; square; states told by lines; no shadow, and what a menu touches goes blank |
| A | First alternative | What comes forward bends the line: contained round corners, a bracket for what is chosen, thin lines round what covers |
| B | Second alternative | One field of 12 columns with several official compositions, two densities, small corners, a soft shadow with a line |
| D | Only for what covers: C with the dialog that the Motion rules describe | Three thin lines and a veil in the colour of the page |

D exists because two signed rules contradict each other on a dialog (ADR 0084 of Space, ADR 0058 of Motion). C uses the Space rule: it is the only one of the two that also says what a menu does, so one rule serves the whole case. Which one is right is a gap of the rules, not a choice of style made here.

## Goals

| Goal | How it is met |
| --- | --- |
| The same seven cases for each solution | one HTML for each case, with the space and the shape in six separate style sheets |
| One variable at a time | grid, spacing, corners, edges and states, elevation and colour roles are switched apart in the index page |
| The same measures for all | `measures.js`, `apart-1440.txt`, `apart-768.txt` and `apart-390.txt` in `source/`; the states, targets and layers by the tool of the work `space-and-shape-controls` |
| Light, dark, 320 to 2560 px, text at 200%, forced colours, less motion | the index page for the first three and the last; `states-forced.png` and `dialog-forced.png` for forced colours |
| Each solution in its best form | "Are the solutions drawn as their rules say?" |
| A recommendation for each rule | "The rules, one by one" |

Questions asked, all answered by the manager session on the user's delegation: the values of the colours stay still, and a solution may give another role of the palette only to hover, quiet buttons and the ground of what covers; the icons stay outside the repository, so the images here show words in their place.

## Non-goals

- No specification of a component, no name of a token, no interface, no plan to bring a page into a product.
- No change to the tokens, the styles, the documents of the foundations or the decisions.
- Slides, covers, print and A4: no case of this work holds them, so their rules are not judged.
- No proof that one solution is quicker, clearer or more liked.

## Foundations

### What each variable does alone

C with one variable taken from A or B, the seven cases summed. Each cell holds three windows: 1440 × 900, 768 × 1024 and 390 × 844. Words are those seen before scrolling, sides are those of the edges drawn there.

| Change to C | Words seen | Length of the pages | Sides drawn | Words cut |
| --- | --- | --- | --- | --- |
| none | 777 / 723 / 421 | 39,901 / 43,557 / 56,359 px | 289 / 241 / 128 | 32 / 154 / 274 |
| grid of A | +22 / 0 / 0% | −14 / +5 / +16% | +2 / 0 / 0% | 3 / 3 / 3 |
| grid of B | +25 / 0 / +1% | −15 / −4 / +3% | +7 / +2 / +1% | 3 / 170 / 397 |
| spacing of A | +17 / +15 / +10% | −13 / −11 / −11% | +14 / +10 / +27% | 18 / 82 / 272 |
| spacing of B | +24 / +20 / +13% | −14 / −12 / −13% | +20 / +12 / +33% | 18 / 81 / 273 |
| edges of A | −1 / 0 / 0% | −1 / 0 / 0% | −31 / −33 / −33% | 18 / 111 / 268 |
| edges of B | 0 / −1 / −1% | −2 / 0 / 0% | −22 / −24 / −28% | 18 / 111 / 268 |
| all of A | +33 / +14 / +10% | −25 / −6 / +4% | −15 / −22 / −19% | 3 / 3 / 3 |
| all of B | +46 / +16 / +12% | −25 / −13 / −10% | +8 / −9 / −3% | 3 / 158 / 382 |

- **The grid gains in wide windows only.** At 768 and 390 px it shows no more words. A folds its tables, so its pages grow; B and C let them scroll sideways, so words are cut.
- **The spacing gains at every width.** The spacing of B holds two things: its distances, and a compact density on the dashboard and the desktop case. Of its 24 points at 1440 px, 16 come from the distances and 8 from the density. Controls of 36 px in place of 44 give 1 of those 8.
- **These measures cannot see corners, colour roles or what covers**: no layer is open while they run. Their 0% in the files is no result.
- More words in view is not by itself better: it says how much room the rules take, not how well a person reads.

### The solutions side by side

| Case | Image |
| --- | --- |
| Landing | ![Landing in A, B and C](2026-12-25-space-and-shape-alternatives/landing.png) |
| Article | ![Article in A, B and C](2026-12-25-space-and-shape-alternatives/article.png) |
| Benchmark | ![Benchmark in A, B and C](2026-12-25-space-and-shape-alternatives/benchmark.png) |
| Dashboard | ![Dashboard in A, B and C](2026-12-25-space-and-shape-alternatives/dashboard.png) |
| Settings | ![Settings in A, B and C](2026-12-25-space-and-shape-alternatives/settings.png) |
| Desktop application | ![Desktop application in A, B and C](2026-12-25-space-and-shape-alternatives/desktop.png) |
| Form | ![Form in A, B and C](2026-12-25-space-and-shape-alternatives/form.png) |

Also kept: `dashboard-narrow-table.png`, `dashboard-narrow.png`, `article-narrow.png` (390 px), `dashboard-tablet-dark.png` (768 px), `dashboard-widest.png` (2560 px), `windows-dark.png`, `states.png`, `states-dark.png`, `states-forced.png`, `dialog-larger-text.png`, `dialog-forced.png`, `lines-and-grounds.png`.

### Faults of today's rules, and where to see them

They are left visible in C on purpose. "Rule" means that a signed rule gives this result. "Silent" means that no rule says what to do, so C holds my own reading, and the fault is the silence. In the index page choose the case and the state; "real pointer" means to try it by hand with "Open alone".

| # | What one sees in C | Where | From |
| --- | --- | --- | --- |
| 1 | One pixel more of window, from 1199 to 1200, moves the text 246 px to the right and makes it 64 px narrower; it was already moved 334 px at 896 | Landing, article, benchmark: "Open alone" and widen the window; `jump-before.png`, `jump-after.png`; the list "Jumps" under the measures. In the other cases the second move is 38 px | Rule: ADRs 0083, 0087 |
| 2 | At 1440 px the text starts at 598 px, and the left of the page holds only names. The first window shows 116 words of the article, where A shows 204 and B 219 | Article and benchmark, as they open, 1440 | Rule: ADR 0083 |
| 3 | The widest table of results does not fit: it needs 1412 px and has 1328, so it scrolls sideways on a desktop | Benchmark, as it opens, 1440, the table of results | Rule: ADR 0083 |
| 4 | Tiles and application panes have no composition of their own. Settings have one, in a signed sample and in no written rule | Dashboard and desktop, as they open | Silent |
| 5 | A row is at least 57 px high: the tree shows 12 rows whole and the list 6 tokens, where B shows 17 and 16 | Desktop, "A token open", 1440 | Rule: first round, ADR 0083 |
| 6 | A quiet button has an edge like the others, so nothing is quiet | Dashboard, "Clear the filters" and "More"; desktop, the menus of the bar | Rule: 1 px on all that answers |
| 7 | A ring already chosen does nothing under the pointer and nothing when pressed. A chosen tick and a chosen switch take a line under the pointer, and nothing more when pressed | Every control, "What is chosen", real pointer | Rule leaves no room for it; an open point of `space.md` for the tick |
| 8 | A button with the focus and the pointer on it draws the same lines as a pressed one; only the first button does not | Every control, "Button": Tab to it, then the pointer over it | Rule: ADR 0092 with the ring of focus |
| 9 | The first button has the same lines under the pointer and with the focus, and so has the first one that deletes | Landing, "Buttons held: pointer and focus" | Rule: ADR 0092 |
| 10 | A field, a ring or a tick in error does nothing under the pointer, and loses its red while pressed | Form, "With errors", real pointer | Silent on states together |
| 11 | A field that is only read has the line of one that is written, in another hue. Its ground says the rest, in light only | Desktop, inspector, "Name" beside "Description" | Silent |
| 12 | A link says nothing under the pointer or pressed | Article, any link, real pointer | Silent; an open point of `space.md` |
| 13 | Three violet nodes in one view, where the data rules allow one | Desktop, "A token open": the tree, the list, the tabs | Two rules in contrast: `design.md` and `data.md` |
| 14 | Choosing a tab moves the words of the tabs by 26 px, because the node needs a place and none is kept | Every control, the tabs, real pointer. In lists I kept the place | Silent |
| 15 | With all disabled, each control is dashed: 672 strokes in one view, 6 in B, none in A | Form, "Sending" | Rule: `edge.off` |
| 16 | What covers empties the groups it touches, even the words that it does not cover. With the dialog alone open in the settings, 28 of the 128 words in view; with the menu then opened over that dialog, 7 more of the 86 left. A menu, a list or a popover alone empties 7 to 25 | Settings, "Dialog: review the changes", then "A menu in a dialog"; form, "The menu of a row in a dialog": two rows of six are empty | Rule: ADRs 0084, 0091 |
| 17 | With text at 200%, a menu in a dialog leaves one row to read, the one it belongs to; in A and B the rows beside the menu stay | `dialog-larger-text.png`; form, "The menu of a row in a dialog", 1280, text 200% | Rule: ADR 0091 |
| 18 | Behind a dialog the page is out of reach and its text still reads, at Lc 70 | Dashboard, "Dialog: delete the logs" | Rule: ADR 0084 |
| 19 | The same dialog has two signed forms | "Four ways to cover": C and D | Two rules in contrast: ADRs 0058, 0084 |
| 20 | Two windows and a menu have the same ground and the same edge, so nothing says which is on top but the overlap | Desktop, "Two windows and a menu", dark | Silent: no rule for a cover over a cover |
| 21 | Distances of 8 px and less are in use inside menus, beside marks and in the lines, while the rule says four distances and no other | Every control, "A menu open" | The rule contradicts its own use |
| 22 | A disabled group of choices does not say which one is in force: both have the same dashes, the same ground and the same ink. At rest the chosen one has only a darker line of 1 px | Settings, light, 1440, "Who gets an answer" | Silent: no rule says how a chosen segment looks, nor that the mark of what is chosen outlives a disabled state. I read it as the ink of the line, and the dashes take it away |

The costs of A and B are in "The strongest case against".

### Are the solutions drawn as their rules say?

A rule must lose for what it says, never for how I drew it. So the rules of each solution were written again apart from its pages, with the value each one asks, and `check-rules.mjs` read the pages against them: four widths, light and dark, forced colours, and each state that opens something at three widths. Its answer is `rules.txt`: nothing wrong in the pages compared here, and each slip below found in the ones before them, `dad947c5`.

"Mended" means that the page did not follow the rule, and now does. I changed no recommendation for a mended slip. The slips were many, so the blind critique judged the final pages again from the start: no theme passed to C.

**C, the rules of today**

| Rule | Where it is seen | |
| --- | --- | --- |
| Four distances, 14, 28, 56 and 112 px (ADR 0083) | each case, each width | right |
| The seam, the column of names, one column under 896 px, less margin under 368 (ADRs 0082, 0083, 0087) | each case but the desktop one, each width | right |
| Margins, the top bar at the margin, the page of 1440 px in the middle (ADRs 0083, 0086) | each case, 1440 and 2560 | right |
| A line of text at most 32 or 36 rem wide | article, benchmark | right |
| A table under 896 px puts the name of its row on a line of its own (ADR 0087) | dashboard, benchmark, 390 and 768 | mended: four heads stood over the values of other columns |
| Claims and names lose the air above their letters (ADR 0090) | article, benchmark | mended for the names of groups and of results |
| Lines of 1 px at rest, 2 under the pointer, two when pressed (ADR 0092) | Every control | mended: the first button pressed, in light and dark |
| What deletes has the edge of an error; pressed, its inner lines have its own ink | dashboard, "Delete the logs"; Every control | mended; the edge at rest in A and B too |
| An error is told by 2 px | form, "With errors" | mended for a chosen ring |
| Disabled is dashed, without its ground | form, "Sending" | right |
| Focus is a ring outside a control, inside a row | Every control | mended in the held state, in A and B too |
| What acts stands on the raised ground, a quiet button included | dashboard, "Clear the filters"; the menus of the desktop case | mended: the quiet button had none |
| What is chosen stands on the raised ground | the index of the settings, the tree, the rows of a table | mended for the rows of a table; those of a list were mended in `3cde3beb` |
| What is pressed takes the pressed ground | Every control | mended for a list of choices; a chosen row was mended in `dad947c5` |
| Square everywhere; round only a ring and the node; no shadow | each page | right |
| 44 px for what answers (ADR 0079) | each page, each width | mended: the index of the article, links that stand alone, ticks and "More" in a narrow table |
| What covers has the ground of the page and a line of 2 px (ADR 0084) | each menu, tip, window and dialog | right |
| A dialog has its words on the seam, 28 px from the ends of the window, 28 inside, 14 under 368 px; in the middle when it does not fit (ADR 0089) | form, dashboard, settings | mended: 2 px off the seam, 18 px from the ends, 30 inside |
| A menu hangs from its row, on the side with more room, and never empties its own action (ADRs 0089, 0091) | dashboard, "Menu of a row"; form, "The menu of a row in a dialog" | mended |
| What a cover touches goes blank by whole groups (ADR 0091) | settings, form, dashboard | mended: some words stayed half covered |
| Behind a dialog, all takes the ink of what is disabled, and its dashes (ADR 0084) | desktop, "Dialog: delete a token"; landing | mended: the desktop case and the first part of the landing kept their ink |

**A and B, by the rules I wrote for them**

| Rule | Solution | Where it is seen | |
| --- | --- | --- | --- |
| Distances in parts of a line, or in steps of 4 px, with a density for work | A, B | each case, each width | right |
| Corners by function, the inner one smaller | A, B | each page | right |
| States told by a line, a ground and an ink; one thick line inside when pressed | A, B | Every control | right |
| What deletes has the edge of an error | A, B | dashboard, "Delete the logs" | mended |
| Focus is a ring outside a control, inside a row | A, B | Every control | mended in the held state |
| 44 px for what answers in A; in B 36 in the compact cases | A, B | each page, each width | mended: joined choices in A, 42 px; the choices of the form in B, 40; links that stand alone, in both |
| A tip and a menu stay inside the margin, and never stand on their action | A, B | settings, "A tip", 320; form, "A menu and its submenu", 320 and 390 | mended |
| Nothing goes blank; the dialog in the middle, over a veil | A, B | form, dashboard | right |

**In all three**

| Slip | Where it was seen | |
| --- | --- | --- |
| What covers and is taller than its room could not be scrolled to its end | form, "The dialog that finds a disk"; the long list of choices of the desktop case | mended: 21 covers in C, 22 in A, 14 in B |
| The list of tokens had no height under 768 px | desktop, 390 | mended |
| In forced colours, the words of disabled choices, segments, fields and rows were those of the others | Every control | mended |

What the check does not read: the ratio of 2 round a group (ADR 0081), which follows from the distances; the node, where two rules contradict each other (fault 13); one cover over another, where no rule speaks (fault 20); a chosen one that is disabled (fault 22). In a narrow table of C the name and its values stand 14 px apart, because the 44 px of the link need them, and no rule says it.

Found after the pages were closed, and left as they are, because no verdict turns on them:

- With text at 200% on a phone, the title of a dialog breaks inside its words, and the field "Kind" leaves the dialog, in all three. It is a slip of the pages first; behind it is a rule that all three lack, what yields first when the text grows and the window does not.
- At 320 px the button that closes a dialog stands 1 px past its inner edge in C.
- In a table with fields a long value is cut in all three: no rule speaks of a field in a table.

One limit of a prototype stays, and is no fault of its rule: the bracket of A ends 3 px before the word, so "(Keyboards" reads as a parenthesis. The bracket has to be judged again once it has its room.

## Colour

No value changes. A solution may give another role of the palette to hover, quiet buttons and the ground of what covers only. "None" means that nothing is drawn, so the page shows.

| Part | C, today | A | B |
| --- | --- | --- | --- |
| Button, list of choices, segment, under the pointer or open | `surface.raised` | `surface.pressed` | `surface.pressed` |
| Quiet button, at rest | `surface.raised` | none | none |
| Quiet button, under the pointer or open | `surface.raised` | `surface.pressed` | `surface.pressed` |
| Entry of a menu, under the pointer | `surface.raised`, as a row | `surface.pressed` | `surface.page` |
| Row and tab, under the pointer | `surface.raised`: the token names the row, not the tab | `surface.pressed` | `surface.raised` |
| Ground of a menu and of a tip | `surface.page` | `surface.page` | `surface.raised` |

Lc, the lightness contrast of APCA, of what stands on each ground:

| Theme | Ground | Primary text | Secondary text | Disabled text | Error | Edge of a control |
| --- | --- | --- | --- | --- | --- | --- |
| Light | page | 96.8 | 85.4 | 69.8 | 76.6 | 58.9 |
| Light | raised | 102.8 | 91.4 | 75.7 | 82.5 | 64.8 |
| Light | pressed | 91.0 | 79.6 | 64.0 | 70.8 | 53.1 |
| Dark | page | 96.0 | 77.9 | 61.0 | 73.1 | 49.1 |
| Dark | raised | 94.7 | 76.5 | 59.7 | 71.8 | 47.8 |
| Dark | pressed | 96.4 | 78.3 | 61.4 | 73.5 | 49.5 |

- `tokens/contrast.json` already allows each of these pairs of text and ground.
- Between two grounds the contrast is 0 in dark, and at most 10.9 in light, between raised and pressed. So a ground alone never tells a state. The line does the work, and the ground helps in light only.
- `lines-and-grounds.png` shows the lines of A and its grounds, alone and together.

## Space, layout, shape and elevation

### The rules, one by one

"Measured" is a count, and "Where each number comes from" says of what. "Judgment" is an aesthetic opinion, mine. "People" is what stays open until a test with people: where it is filled, the recommendation gives the direction and not the final form. The numbers of outside systems come from the research of the work `space-and-shape-evidence`.

#### Grid and layout

| Rule of today | Recommendation | Measured | Judgment | People |
| --- | --- | --- | --- | --- |
| The seam: one line where names end and reading starts, in each page (ADR 0082) | **Refine**: one official composition among others, for a claim beside its proof | At 1440 px C shows fewer words than A and B in the first window of each case | It is the most recognisable page of the three, and it empties a dashboard | Whether the claim beside its proof is understood sooner |
| The column of names, 33 rem or 20 (ADRs 0083, 0086) | **Replace** with a width given by the composition | 33 rem comes from one claim of 138 px; it makes the widest table scroll at 1440 | Too wide for short names | — |
| The measure of the text, at most 80 characters, in two widths; the page at most 90 rem | **Refine**: keep the limit of characters; lift the limit of the page for tables, tiles and panes | Longest line: A 77, B 80, C 66 from 1280 px and 75 under it. At 2560 px C uses 12% of a dashboard, B 25%. Outside, 10 views of 15 reach the edge of their panel, and 5 have a limit | — | The best length for this type |
| The top bar at the margin (ADR 0086) | **Keep** | All three solutions do it | It steadies the page | — |
| Three widths where a page changes (ADR 0087) | **Replace**: change where the content asks, never margin, text and seam together, and never narrow the text when the window grows | Fault 1. A never narrows it on the six pages swept, B does once, on the landing, by 76 px at 1040, and must be mended too. The application was not swept | The jump looks like another page | — |
| One composition for a page in a window | **Replace** with a few official ones: a page that proves, a page that is read, a set of tiles, an index with its panel, an application | Fault 4. The signed samples already hold more than one. Outside, Material 3, GitLab, Vanilla and GNOME name theirs | — | — |
| No column grid | **Replace** with one field of 12 columns under all the compositions | Alone, at 1440 px, it gives +25% of words and −15% of length; at 768 and 390 px it gives no words. Never weighed before (G7 of the origins) | It lines up a dashboard as well as an article. On a phone it is one column, and says nothing of tables: the fold of A cuts no word, and makes the page longer | — |

#### Shape and corners

| Rule of today | Recommendation | Measured | Judgment | People |
| --- | --- | --- | --- | --- |
| Square for each control, row and cover | **Needs validation**; my own choice is to round only what acts or comes forward, and to keep square what is read | Nothing here measures them. In three live tests on 7.1 million visitors round buttons gained 0.16 to 0.73%, none of it significant | "A line of text ends square" is a taste, not a function. Square is calm on an article and hard on a panel of 30 controls. Round tells a control from a cell at a glance | Whether people tell a control from a block sooner, and which one they call Armorer |
| No token for a radius | **Refine**, only if the row above changes: a small closed set, given by function, the inner corner smaller than the outer | — | A radius for each component would be noise | — |

#### Borders and states

| Rule of today | Recommendation | Measured | Judgment | People |
| --- | --- | --- | --- | --- |
| 1 px at rest on what answers | **Refine**: not on a quiet button, if people still see a button there | The edges of A alone draw 31% fewer sides | Fault 6 | Whether a button with no edge is still seen as one |
| 2 px for hover, error, open and covers | **Refine**: one weight must not mean four things | A field under the pointer and one in error have the same lines, and 18 Lc between them in light, 22 in dark; so have a tick, a switch and a list of choices. In favour of C: its hover changes the line itself, where A and B change only its ink and the ground | — | — |
| Pressed draws the line twice (ADR 0092) | **Replace** with one thicker line, inside | Faults 8 and 9. A line of 3 px holds the three drivers of the ADR: seen without colour, nothing moves, one rule for all. It was not among its options. Outside, 0 of 12 systems double the line for pressed, and 2 draw the focus so | The double line reads as a focus | — |
| Dashed for disabled | **Needs validation**: an edge of its own, dimmer than a live one, that forced colours leave and that keeps the mark of what is chosen. Broken or whole is open. No dashes on a page behind a dialog. Before the blind critique I wrote **Replace**, with the line below of B | Faults 15 and 22. Outside, 0 of 12 systems use dashes for it, and in 8 they mean "drop a file here". For the dash: in C alone a field still looks like a field while a form is sent. Against the line below: in B a thicker one, in the same place, means "chosen" | Many dashes are the loudest thing in the view, on what matters least. The three blind readers call them the clearest "not available" of the three | Which buttons work, and where the fields are, with a broken edge, a broken and dimmed one, and a whole and dimmed one |
| The ring of focus, 2 px after a gap of 2 | **Keep**, and give it room inside groups | Some controls show less than a whole ring in each solution. The least is the chosen segment: 56% of it in C, 71% in B, 82% in A | — | — |
| Chosen is the violet node | **Refine**: the node stays the sign of a result; what is chosen in a control takes a mark of the line | Faults 13, 14 and 22: whatever the mark, it must outlive a disabled state | Three nodes take away what makes one special. The bracket of A is the most its own, and today reads as a parenthesis; the bar of B is the clearest and the most common | Bracket or bar, once the bracket has its room |
| A state is never told by a ground alone | **Keep** | In dark no ground reaches Lc 1 on another | — | — |
| A line between rows only where distance misleads | **Keep** | Outside, lines do not make a table quicker, and people prefer them | — | — |
| Hover, pressed and focus have no motion | **Keep** | All three solutions do it | — | — |

#### Spacing and density

| Rule of today | Recommendation | Measured | Judgment | People |
| --- | --- | --- | --- | --- |
| The unit is a blank line of the text | **Refine**: for what is read; the inside of a control needs a finer step | The spacing of A counts in parts of a line, down to 7 px, the one of B in steps of 4 px. They give 17% and 24% more words | Text and figures sit well on the line | — |
| 14, 28, 56 and 112, and no other | **Replace** with a set that goes on under 14 | Fault 21. Outside, in 15 views of dense tools the median share of spaces under 14 px is 91% | — | — |
| Round a group, twice its widest inner gap (ADR 0081) | **Needs validation** | The study behind it stops before a ratio of 2. In a dense view a line does the same work, and the rule allows it | It is a good first guess | The ratio, on real panels |
| 14 px from a claim to its proof (ADR 0083) | **Keep** | — | It reads well on the benchmark and on the landing, the two cases with a claim | — |
| A row of a table is 57 px | **Replace** with a height for each density | Fault 5. In 7 outside systems, 37 to 53 px at the usual density and 24 to 37 when compact | — | — |
| One density | **Replace** with two: comfortable for reading, compact for work with a pointer | The compact density of B gives 8 points of words at 1440 px, 1 of them from controls of 36 px | "Dense" can stay calm if the lines are few | Errors and speed in a long day |
| One blank line between texts of more than one line (ADR 0085) | **Refine**: for paragraphs, not for the items of a list | The gaps in lists of A, 14 px, and of B, 12, break it | A list that is spaced as paragraphs falls apart | — |
| 44 px for what answers (ADR 0079) | **Refine**: 44 with a finger; less with a precise pointer, never under 24 | 24 px is the floor of WCAG 2.2 at level AA, 44 is AAA. Outside, controls are 20 to 40 px | — | Wrong clicks at 36 px |

#### Elevation and depth

| Rule of today | Recommendation | Measured | Judgment | People |
| --- | --- | --- | --- | --- |
| No shadow | **Keep**, as "never needed" | A tells its levels with lines alone. The shadow of B is not seen in dark and is gone in forced colours, where its line is left | The shadow of B is quicker to grasp in light, and looks like any other product | Which level people say is on top |
| What covers has the ground of the page and a line (ADR 0084) | **Keep** | The weakest point of the border of a cover, light and dark: Lc 63.6 and 49.3 in C, 62.4 and 51.1 in A, 41.6 and 39.1 in B, on a window in light and on a menu over a dialog in dark. The raised ground lifts by 6 Lc in light and 0 in dark, and the ADR refused it for a meaning that nobody has opened again | — | — |
| What a cover touches goes blank (ADRs 0084, 0091) | **Remove** | Faults 16 and 17. In light at 1440 px, with all that a state opens, C empties 9 to 35 words that nothing covers, in 12 states of 13; A and B none. The cost of the other way: the edge of a cover cuts words that C would have emptied. A menu, a list or a popover cuts up to 6 in A and 7 in B, a dialog or a window up to 18 in A and 16 in B. C cuts none with a menu, a list, a popover or a dialog; its desktop windows cut 6 and 13 | It looks like a page that failed | — |
| Behind a dialog the page takes the ink of what is disabled, with no veil | **Replace** with a veil; its colour and its strength stay open | Outside, 15 systems of 15 use a veil. How much is left behind follows from the strength, and I chose both: in light, text at Lc 55 under the dark veil of B at 32%, and 28 under the pale one of A and D at 76%. At one strength the dark veil hides more: 34 against 57 at 50% | The pale one is calmer and keeps the lines of the dialog in contrast. With it the page stays in sight behind the dialog, while the menu of D still empties rows | — |
| A dialog stands where its subject is, a menu hangs from its row (ADR 0089) | **Needs validation** for the dialog; the menu stays | A and B centre the dialog | With a veil the place matters less | Whether people look for the dialog at its subject |
| One level only | **Replace** with an order: page, window, dialog, menu | Fault 20 | — | — |

One more, which is about two of them:

| Rule of today | Recommendation | Why |
| --- | --- | --- |
| Space and Motion give one dialog two forms (B9 of the origins) | **Refine**: one rule, the one of Motion | `dialog-four-ways.png`: D keeps the page in sight and says that it is out of reach. Motion signs a veil that fades: its colour is the one of its trial, and 76% is a number of mine |

![Four ways to cover, light](2026-12-25-space-and-shape-alternatives/dialog-four-ways.png)

![Four ways to cover, dark](2026-12-25-space-and-shape-alternatives/dialog-four-ways-dark.png)

### Which direction

Which rules win, part by part:

| Part | Where it comes from | Open |
| --- | --- | --- |
| Grid | B, with the seam of C as the composition of a page that proves | how a table behaves on a phone: the fold of A or the scroll of B |
| Spacing | B, with its two densities | 36 px, until it is tested |
| Lines and states | A | the bracket of A or the bar of B for what is chosen |
| Disabled | none of the three | an edge of its own, broken or whole; the mark of what is chosen stays under it |
| Menu, window | A: lines on the ground of the page, nothing goes blank | how many lines are too many when three layers meet |
| Dialog | D, the one of Motion | the colour and the strength of the veil |
| Corners | the user | — |

The images below are nearer to it than any solution, and are not it: they have the disabled controls, the dialog and the corners of A. Over the seven cases, with the windows in the order of the table above: words +47 / +17 / +14%, length −26 / −14 / −11%, sides −11 / −22 / −16%, words cut 3 / 158 / 382. It is a check that the parts hold together, and not a fourth solution: nobody but its author and one critic has seen it.

![The settings with the parts together](2026-12-25-space-and-shape-alternatives/mixed-settings.png)

![The desktop application with the parts together](2026-12-25-space-and-shape-alternatives/mixed-desktop.png)

![A dialog and a menu with the parts together, light and dark](2026-12-25-space-and-shape-alternatives/mixed-dialog.png)

![The table of the dashboard on a phone: A, B, C and the parts together](2026-12-25-space-and-shape-alternatives/dashboard-narrow-table.png)

### Against the blind critique

The report of `space-and-shape-blind-crit`, `.ai-docs/reports/crits/2026-12-25-design-systems-space-and-shape-alternatives.md`, was opened when this one was written. Three readers, none told which solution is of today: two critics, E on earlier pages and F on the final ones, and the lead, L.

| Part | Here | There | Then |
| --- | --- | --- | --- |
| Grid | B, with the seam for a page that proves | B from 1024 px up; under 896 A or C | the same. A table declares its task: to compare, or to act on a row. It answers what I left open |
| Spacing | B, with two densities | B, 44 px with a finger | the same |
| Corners | the user; my taste is round for what acts | A narrowly, for its bracket and not for its corners; one reader of three wants round by function | the same: open, and a judgment |
| Lines and states | A | F: A, narrowly. L: B for the mark of what is chosen | the same; bracket or bar stays open |
| Disabled | the line below of B | the dashes are the clearest of the three; the line of B means two things | **mine changed**: see the row |
| What a cover touches | Remove | a blocking fault of C, three readers of three | the same, and the surest |
| Menus and windows | A: lines, on the ground of the page | F: A. L: B in light, A in dark. All: never by a shadow alone | the same in dark. The form is open: three lines on a window are too many for each reader |
| Dialog | D, a veil | A, for the words that recede: Lc 27.9 in light and 10.5 in dark, against 54.8 and 52.0 in B | the same: D has the veil of A |
| Settings, menus, form | no verdict by case | F and L differ on settings and menus | open, for people |

Two proposals of that report are for the user, and are in no recommendation here: a line for a bar, and the test of what is on top.

### The strongest case against

- **For C, as it is.** On an article and on a benchmark it has the most character. Its lines alone tell a hover from a rest, also in forced colours, where A and B needed a rule of their own. In a wide window its text has the shortest lines. Who builds only pages that prove needs little more than the mending of faults 1, 3, 7 to 17 and 22. On a phone its grid loses nothing to the others.
- **For B, whole.** It has one logic, where the direction above joins parts of two. It shows the most, its shape asks nothing of who comes from other tools, and one author can hold it in mind. It loses on identity, and it draws the most edges in dense views.
- **Against A.** On a phone its tables become long lists: the dashboard is 11,852 px high, against 8,265 in B and 8,155 in C. In dark its hover is told by the ink of the line alone. A menu inside a dialog draws many lines close together. Its disabled button looks like a quiet one in a paler ink. Its bracket reads as a parenthesis.
- **Against B.** At 768 and 390 px its tables scroll sideways, and nothing says that the answer is in the part cut. In dark its shadow is not seen, and its windows run together. Its controls of 36 px break the target of 44.

## Governance and doors

No version of Armorer is published (`CHANGELOG.md`), so no door is one-way today. These become one-way with 1.0.0, and are better settled before it: the widths where a page changes, the width of the names, the dashed edge, the set of distances, the density. Two more need a plain yes of the user, because the user signed them as limits of the brief: the target of 44 px and the single density.

## Pre-mortem

| A year later | What is done about it |
| --- | --- |
| Several compositions became one for each page | the list stays closed and short, each with the need it serves; a page that fits none is a gap to bring back |
| "Compact" spread to pages that are read, because it shows more | a density follows the kind of work, never the wish to fit more |
| The round corners were copied from other products, and Armorer lost its face | the corners wait for the choice of the user and for a test of recognition |

## Tests

| Check | What it says | Seen to fail |
| --- | --- | --- |
| `prove.mjs`, answer in `proof.txt` | the measures of the layout | 45 faults planted, 15 in each solution, 45 caught |
| 59 states in 3 solutions and 2 windows, 354 pages | no script error, no page wider than its window, no cover outside it | the script error, once; the other two were never seen to fail |
| `check-rules.mjs`, answer in `rules.txt` | each solution is drawn as its rules say, and what covers can be read to its end | on `dad947c5`, which had the faults: 929 places wrong in C, 355 in A, 171 in B |
| A real pointer on thirteen kinds of control in each solution | faults 7, 10 and 12 | it tells a changed control from an unchanged one in the same run |
| A real wheel over a long dialog, in 3 solutions and 4 windows | it scrolls | on `dad947c5` it never did |
| The colours of the kept images | page, raised, primary and control found in the images of the pages at their exact values | not tried |

What the measures record as failing, in every solution: at 320 px with text at 200% each page but the desktop case is wider than the window, by 35 to 258 px; five to seven fields of the form and one to four of the settings hold a value longer than themselves; five words of "Every control" are cut.

### Where each number comes from

| Numbers | From |
| --- | --- |
| Words, length, sides, words cut, longest line, area used, jumps | `measure.mjs` and `apart.mjs` of `source/`, on `e03b7f79`; the answers are `measures.js`, `apart-1440.txt`, `apart-768.txt`, `apart-390.txt` |
| 672 dashes, the words emptied by a cover, the contrast of the borders of covers, the lines that two states share | the tool of `space-and-shape-controls`, at `d5618251`, its tables in `.ai-docs/reports/accessibility/2026-12-25-space-and-shape-controls/measures/tables.md`, on `e03b7f79`: faults 7 to 10, 15, 16, 18 and 20 and the tables of borders and elevation. I counted the words emptied and cut again in five of these states, with a script that is not kept: the same, within two words. In the list of the form that tool counts 24 emptied by C, the blind critique and my script 22 |
| Text behind a veil at equal strength, text on each ground | `internal/contrast`, on the values of the tokens |
| Everything said of outside systems and studies | the report of `space-and-shape-evidence` |

These works must reach the repository together: the cases, the controls, the evidence, the origins, the blind critique and this one. Without the first two the pages do not open and the second row cannot be run again.

## To decide and sign-offs

Nothing is signed here. The user chooses:

| Question | My recommendation |
| --- | --- |
| Which corners? | Round by function, square for what is read |
| Two densities, against the single one of the brief? | Yes |
| Less than 44 px with a precise pointer? | Yes, never under 24, after a test at 36 |
| Which of the two dialogs? | The one of Motion |
| Bracket or bar for what is chosen? | Draw both from zero, with room for the bracket, and choose on the render |
| Broken or whole, the edge of what is disabled? | Draw three from zero and ask people |
| The line for the bar of `/sistema-progetta`, under "Independent critique"? | Add it as it is |

## Independent critique

- Level: normal, because this run only proposes.
- Critic: `.claude/agents/critic-visivo.md`
- Count: 13 findings, the second in two parts: 13 accepted, 1 rejected, 0 to decide; 1 withdrawn after the rebuttal. Cost: 255,847 tokens, 5 minutes.

It saw the pages and the draft of this report at `f264cc99`. The brief, the reply and the rebuttal are word for word in `2026-12-25-space-and-shape-alternatives/critique.md`, with the paths of the computer replaced. The blind critique is another work, `space-and-shape-blind-crit`, with its own report.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted | "Which direction" says for each part which rule wins, and the three `mixed-*` images show it with a dialog and a menu, in light and dark | `held:` `.claude/skills/sistema-progetta/SKILL.md`, a goal is met only where it was checked |
| 2, the chosen row without its ground, faults 4 and 7 | Accepted | the ground is drawn, the faults say what is signed and where, and each rule of C is now checked against its text | `bar:` the line proposed below; it is proved by `check-rules.mjs`, which finds these slips on `dad947c5` |
| 2, draw C again from the signed sample `product.png` | Rejected | the sample shows one page, and no rule says when its composition is used: fault 4 is that silence. Withdrawn after the rebuttal | — |
| 3 | Accepted | the table of one variable has three windows, and the grid is said to gain in wide ones only | `held:` the same line as 1 |
| 4 | Accepted | the bracket is named as a limit of the prototype, and bracket or bar is asked again | `work:` a mark drawn too near its word |
| 5 | Accepted | the row on the veil says that the menu of D still empties rows | `held:` `.claude/skills/sistema-progetta/SKILL.md`, each sentence of a sample is checked on its data |
| 6 | Accepted | "Where each number comes from" | `held:` `.ai-docs/principles.md`, 15 |
| 7 | Accepted | at equal strength, 32, 50 and 76%, the text behind a dark veil stands at Lc 55, 34 and 8, behind a pale one at 75, 57 and 28, in light | `work:` two strengths of my own compared as if they were the colours |
| 8 | Accepted | the measures are said not to see corners, roles and covers | `held:` `.claude/skills/sistema-progetta/SKILL.md`, a claim has a fault planted against it |
| 9 | Accepted | the verdicts are split: the direction is given, its form waits where "People" is filled | `work:` a scale of verdicts used in two senses |
| 10 | Accepted | the distances and the density of B are told apart: 16 points and 8 | — |
| 11 | Accepted | the joined choices of A stand 44 px high, in line with their neighbours | — |
| 12 | Accepted | the row on the widths says that the application was not swept | — |
| 13 | Accepted | the dashboard on a phone with no menu, and in dark at 768 px, are kept | — |

A line for a skill. It waits for the yes of the user, and is written nowhere yet; I recommend it. It goes in the bar of `/sistema-progetta`: "The solution of today, when it is compared, is checked rule by rule against its signed text before anyone judges it: its values written apart from its pages, and each slip mended, so that a rule loses for what it says and never for how it was drawn." It would have caught finding 2, and the slips of "Are the solutions drawn as their rules say?" before two critiques read the pages.

## Sources

Read in this work, at `debb0a9b` unless said otherwise:

- `CLAUDE.md`, `README.md`, `CHANGELOG.md`, `.ai-docs/principles.md`, `agency.md`, `craft.md`, `crit.md`, `critique.md`, `.claude/skills/revisiona/checklist.md`.
- `.ai-docs/topics/design.md`, with `design/space.md`, `design/motion.md`, `design/data.md`; ADRs 0043, 0058 and 0079 to 0092; the three rounds of the space and shape foundations of 2026-12-24, with the sources of their samples.
- `tokens/space.tokens.json` and its contexts and media, `tokens/contrast.json`.
- The Figma file *Personal Brand → Main*, Brand Foundations and Color Specification, read only, on 2026-12-25.
- The seven cases: the work `space-and-shape-cases`, `.ai-docs/reports/ux/2026-12-25-space-and-shape-cases.md` at `929ee4d3`. These pages do not open without them.
- What each rule was decided on, 33 of them: the facts sent by the work `space-and-shape-origins`, `5f356ac4`. Its crit was not read.
- What other systems and studies do: `.ai-docs/reports/research/2026-12-25-landscape-space-and-shape.md` of the work `space-and-shape-evidence`, `2b5e8635`, which names each origin and its date. I took its facts. While I checked them I saw some of its recommendations: mine were already written, and none changed for it.
- The blind critique: the work `space-and-shape-blind-crit`, at `60d3f617`, opened after the recommendations here were written.
- The states, the targets and what covers: the tool of the work `space-and-shape-controls`, at `d5618251`, run by that session on `e03b7f79`.

Tools: the headless Chrome pinned by `mise.toml`, 159.0.8154.112; ImageMagick; `internal/contrast` for the Lc.

### Not verified

- No person was asked anything: each reader of both critiques is a model. Everything under "People" is open.
- Firefox and Safari, a real phone, a screen reader, a printed page, a real theme of forced colours on Windows.
- The images here have words where the controls have icons. The complete pages were looked at outside the repository.
- The parts put together were looked at in four cases at 1440 px, one of them also in dark, and in the dashboard at 768 and 390 px.
- C holds my reading wherever the rules are silent: faults 4, 10 to 12, 14, 20 and 22, and the tables on a phone. Another reading could be better.
