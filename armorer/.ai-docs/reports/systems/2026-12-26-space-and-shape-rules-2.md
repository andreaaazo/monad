<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# System of the space and shape rules, second design, 2026-12-26

- Skill: /sistema-progetta
- Commit: `8fa15899`, then merged with main at `c2802c7a`, in the worktree `.claude/worktrees/space-and-shape-rules`.
- Answers: `.ai-docs/reports/crits/2026-12-26-design-systems-space-and-shape-rules.md`, findings 1 to 30. "The findings answered" says where.
- Open first: `2026-12-26-space-and-shape-rules-2/index.html`, in the folder beside this file. It opens in a browser with no server, and shows today and the proposal, in light and dark.
- It replaces `.ai-docs/reports/systems/2026-12-26-space-and-shape-rules.md`, which stays as it was, wrong sentences included. "What the first report got wrong" lists them.

## Summary

- **One line of ink says what happens, and a blue one parts:** 1 px at rest, 2 where to look now, 3 pressed, 4 on the one thing that is current. Rows, sections and the bar are ruled in Flux Blue; what can be pressed is grey or ink, and closed on its four sides.
- **Every layer can be used in every window:** a dialog keeps its answers in sight, a menu never leaves the window, and a pane that does not fit beside its list takes its place. The keyboard goes in with Enter and comes back with Escape.
- **One density, three compositions, two kinds of table.** Nine new tokens, two renamed, two removed. No token and no code changed here, and nobody was asked yet. Level: full.

## Goals

| Goal | How it is told | Result |
| --- | --- | --- |
| Each layer can be used, by the keyboard, in the narrowest and in the lowest window | `reach.mjs`: menu, long menu, dialog, pane and form, at two sizes of text, in 320 × 256, 320 × 844, 390 × 844, 844 × 390, 768 × 1024 and 1440 × 900 | 60 layers, 12 ways back up the list and 12 ways out, 84 of 84 opened, 0 faults. **On the first design: 185 faults,** in the 72 views there were then |
| Each state is told from each other, and none passes for one that lasts | `states.py`: 25 controls in six states, light, dark and forced colours, at 100, 150 and 200% | 0 faults, with the allowances of "Tests" |
| One layer alone says that it answers | `layers.py`, two pages, three themes | 0 faults |
| No word goes blank, no figure is cut, no line that parts is grey | `audit.mjs`, 101 views: four pages, 320 to 1920 px, two in forced colours | 0 faults |
| No narrower text while a window grows, and a name changes place once at most | the same tool, at each pixel from 320 to 1920 | never narrower. **One jump for each page,** where names go beside their text: 542 px at 1165 in the measures, 334 at 938 in the settings. At 1200, 0.03 px for 246 today, with piece 5; 38 without it |
| More rows where one finds and compares | whole rows of Files at 1440 × 900 | 14, for 10 today |

Not looked at: a real phone, a second browser, a screen reader, a real contrast theme, paper, a slide, a cover. **Questions asked:** none in this run. The manager session had answered them all on 2026-12-26, on the user's explicit delegation: see "To decide and sign-offs".

### The findings answered

| # | Finding, in short | Answer | Seen in |
| --- | --- | --- | --- |
| 1 | The answers of a dialog leave the window | The text scrolls and the answers stay (ADR 0143) | `files-after-light-320x844-dialog-t32.png`, `files-after-light-844x390-dialog.png` |
| 2 | A menu is wider than a phone at 200% | Never wider than the window; with no room at either side it fills it (ADR 0143) | `files-after-light-320x256-menu-t32.png` |
| 3 | On a phone "Add a face" does nothing | The pane takes the place of the list, from a name and from "Open" in its menu (ADR 0145) | `files-after-light-390x844-pane.png` |
| 4 | The tools have no signature | Four things that show at rest: 5, 6, 8, and the node on a proof | `files-after-light-1440.png` |
| 5 | A line that parts and an edge are one grey | Blue parts (ADR 0148) | `choice-parting-light.png` |
| 6 | The title of a tool at 30 px | 58, as signed, from 75 rem in Product. A page of Evidence keeps 30 (ADR 0096) | `settings-after-light-1440.png` |
| 7 | A page that proves lost its line | Title and introduction start on the seam (ADR 0145) | `measures-after-light-1440.png` |
| 8 | A name 196 to 314 px from its value | 14 px, in every list of values (ADR 0145) | `settings-after-light-1440.png` |
| 9 | The second density gives no row | One density (ADR 0144) | `choice-rows-light.png` |
| 10 | Three names say the wrong thing | `space.within-small`, `edge.attention`, `edge.disabled` | "The words" |
| 11 | Words and values not written | Written | "The words", "The values in each medium" |
| 12 | The first button pressed is any other | It keeps its ground, with 3 px inside (ADR 0142) | `states-after-light.png` |
| 13 | "Ticked" and "open" are one sign | The bar is on the current row alone (ADR 0142) | `files-after-light-1440.png` |
| 14 | The confirmation is not filled | Filled. **So is any removal while pressed,** an entry of a menu too, which the signed rule asks | `files-after-light-1440-dialog.png` |
| 15 | Three buttons are one in forced colours | The first is filled, a removal has a double line (ADR 0142) | `states-after-forced.png` |
| 16 | A field under the pointer looks wrong | An error has 3 px there, and always a sign and a sentence (ADR 0142) | `states-after-forced.png` |
| 17 | A menu does not say whose it is | Its head says it, its button keeps 2 px, a line stands before "Remove" (ADR 0143) | `files-after-light-390x844-menu.png` |
| 18 | "Save" and "Remove" in one row | A part for each | `settings-after-light-1440.png` |
| 19 | The audit says more than it looks at | `reach.mjs`, and seven more checks; first seen red | "Tests" |
| 20 | No rule for the focus | One rule for every layer (ADR 0143) | `reach.mjs` |
| 21 | The marks leave the scale | 3 px when pressed | `states-after-dark.png` |
| 22 | The panes do not fill the window | They stand inside `page.widest`, and the rest stays at the two sides | `files-after-light-1920.png`, "The widths" |
| 23 | The cut falls in a figure | It falls between two columns, while one scrolls too (ADR 0147) | `measures-after-light-390.png` |
| 24 | Words that do not say what they open | One arrow after the word, a cross before "Close" | `choice-signs-light.png` |
| 25 | No rule for the first view of a landing, for panels, for two charts | **Open:** `.ai-docs/topics/design/space.md`, "Open points" | not drawn |
| 26 | Joined controls break as a step | Under their width they stand one under the other | `audit.mjs`, 320 and 390 px at 200% |
| 27 | The outlines cut words; "in the centre" | The ground of the page between them; "near the top" | `choice-dialog-light.png` |
| 28 | The focus goes under the head of a table | It never does, from below and from above | `reach.mjs`, "list" |
| 29 | `mark.ring` becomes the edge of a choice | It does not: that edge is `edge.attention`, and `mark.ring` keeps its words | "The words" |
| 30 | The thicknesses do not grow with the text | **Open,** with people | not tried |

### What the first report got wrong

- "14 rows, a part of it from two densities": none of it comes from there. The rows and the head of the page are shorter. The manager session had given the same reason.
- "`audit.mjs`, text at 100 and 200%, with and without a layer": at 200% it opened a dialog and never a menu or a pane, and never read the bottom of a layer.
- "The title at the margin (ADR 0086)": that ADR says the opposite. "Each state is told from each other": the first button pressed, a field in forced colours and three buttons there were not.
- "The panes fill the window", "a dialog in the centre", "`page.names` is 20 rem everywhere": none is what was drawn, or fits A4. "Same values, new words", for ten tokens whose words were nowhere, and a title that changed size with no line on it.

## Non-goals

- **Components.** Buttons, fields and tables here are specimens: none is specified or signed.
- **The seven real cases,** and the first view of a page of Brand.
- **Colours, faces, icons and motion.** Two roles take steps that exist, and none changes value. The arrows, the crosses and the way back in the pages are drawn only for them: the real signs are those of `.ai-docs/topics/icons.md`.

## Foundations

Only what changed since the first report. All were chosen by the manager session on the user's explicit delegation, 2026-12-26, but for those marked **here**, which this design took to make its fixes and which the crit has not read.

| Choice | Why, and its cost | Runner-up, and its best case | Kind |
| --- | --- | --- | --- |
| Blue parts, grey and ink are pressed | the idea of the colour is "ruled in blue"; about twenty lines have a colour | a lighter grey between rows: calmer, but Lc 32.6 for a target of 45 | judgement; people |
| One density; `space.read-row` for what is only read | same rows with three values fewer; no denser view for who asks one | two densities: 17 rows for 15 in a table only read | measure |
| **Here:** a pane takes the place of the list when it does not fit beside it | the list and its place come back whole; the two are never seen together on a phone | the pane under the row that opened it: nothing leaves the screen, but the rows after it move, and a form pushes the list away. Not drawn | judgement; people |
| **Here:** 63.5 rem for two panes | 40 for a list on one line, 3.5 of gap, 20 for names and values | a drawer over the list: it covers what one compares | measure |
| **Here:** one arrow after all that opens, a cross before "Close" | one sign for one meaning, and it exists already (ADR 0052); 24 arrows in a table | three dots before "More", as the crit proposed: known, but a second sign for "opens", and a new icon | custom; people |
| **Here:** a question has no "Close" | it said the same as "Keep it", and at 200% took a line from the text. **What disappears:** the button at the top right | keep it: people look for it there | judgement; people |
| **Here:** the focus goes to the title of a dialog and of a pane, with no ring | the question is read before its answers, and nothing there can be pressed | the focus on the safe answer: one key fewer, but the text is out of sight in a low window | judgement |
| **Here:** the edge of a layer has a role of its own, `color.border.layer`, in ink | it covers, and is no control; one name more | the ink of a hovered control, with wider words: no new name, but then a change to the pointer changes every dialog | grammar |
| **Here:** a first button gives up its fill while what it opened is open | one filled button for each task, and "open" can be seen; the button changes most when it is pressed | a line of 2 px inside the fill: it changes less, but "Add a face" and "Add the face" are both filled | judgement |
| **Here:** the head of a table stays in sight only in a window 30 rem high or more | at 320 × 256 with text at 200% it is 88 px of 256, a third of the window | always: the names of the columns are never lost | measure |

### The keyboard

| Layer | First focus | Inside | Out |
| --- | --- | --- | --- |
| Menu | its first entry | arrows, Home, End | Escape: closed, the focus on its button. Tab: closed, the focus on what follows it |
| Dialog | its title | Tab goes round its controls, and never to the page | Escape is the answer that keeps things as they are |
| Pane | its title | Tab, as in a page | Escape or "Back to the 24 files": the same row, the same place, the focus on what opened it. What was typed stays in the form, until "Cancel" |

`source/screen.js` does it in the pages, so it can be tried. Which role and state each layer gives to a screen reader is for its component.

## Colour

No signed value changes. Lc by `internal/contrast` of the project.

| Pair | Light | Dark | Brand | Target |
| --- | --- | --- | --- | --- |
| A line that parts, `color.border.structure` | 56.5 | 52.3 | 53.0 | 45 |
| An edge that can be pressed, `color.border.control` | 58.9 | 49.1 | 49.8 | 45 |
| An edge that does not answer, `color.border.control.disabled`: `neutral.77` and `.58` | 32.6 | 31.3 | 32.0 | **under 45 on purpose**; 40 at the most |
| The line in front, `color.border.layer` | 96.8 | 96.0 | not drawn | 45 |
| The strongest word behind a dialog | 29.5 | 29.3 | 25.9, computed | **30 at the most, on purpose** |
| The line of a round mark, as drawn, the worst of three scales | 58.6 | 48.1 | not drawn | 45 |

Behind a dialog it is 28.7 in forced colours. The 30 is a proposal of a crit and no standard. Whether blue is told from grey rests on nothing: in grey and in forced colours the two are one line, and the form tells them (ADR 0148).

## Space, layout, shape and elevation

`.ai-docs/topics/design/space.md`, "The rules", holds the rules in short. Heights of the same content, today and proposed, in px:

| Page | 1440 | 768 | 390 |
| --- | --- | --- | --- |
| Files | 1837, 1453 | 3273, 1433 | 5312, 2526 |
| Measures | 1303, 1155 | 3037, 1329 | 3333, 1724 |
| Settings | 1424, 1398 | 1550, **1580** | 1766, **1888** |

Settings gets longer in a narrow window: "Save" and "Remove" have a part each. Files is not shorter by the rule alone: under 63.5 rem its pane left the page.

### The widths

At which a part changes form: the room of the part, not of the window. Each is the sum of what must fit, so none is a token; a component writes its own.

| Width | What changes | Its sum |
| --- | --- | --- |
| 66 rem | claims stand beside their proof | `page.claims` 33, half a line, `page.measure` 32 |
| 63.5 | a pane stands beside its list | 40 of a list, `space.group` 3.5, `page.names` 20 |
| 53 | names stand beside their fields | `page.names` 20, half a line, `page.measure` 32 |
| 40 | a list to act on takes one line for each row | its longest name, three numbers and "More" |
| 30 | in a table to compare the name goes over its row | the longest name and two columns |
| 24 | options joined side by side stand one under the other | the three longest options |
| 17.75 | values go one under the other | a mark, two numbers and their gaps |
| 16.75 | the tabs of the bar stand one under the other | three tabs |

**Where they do not hold:** the last five come from the words of these pages. With other words they move, so a component measures its own.

## Tokens

Same format, grammar and tiers. Each value in rem in a window follows the text of the reader.

### The values in each medium

| Token | Wide | Narrow | A4 | Slide | Cover |
| --- | --- | --- | --- | --- | --- |
| `space.within-small`, new, a quarter of a line | 0.4375 rem | the same | 6.25 px | 14 px | 17.5 px |
| `space.read-row`, new, a seventh | 0.25 rem | the same | 3.571 px | 8 px | 10 px |
| `edge.pressed`, `edge.chosen`, new | 3, 4 px | the same | the same: nothing is pressed there | the same | the same |
| `mark.choice`, new | 1.5 rem | the same | the same | none | none |
| `page.claims`, new | 33 rem | 33 rem | 290 px | none | none |
| `page.names` | **20 rem,** 33 today | 20 rem | 290 px, as today | none | none |
| `page.measure` | 32 rem | **32 rem,** 36 today | 395 px | none | none |
| `page.margin`, by piece 5 | 3.5 rem | **a slope,** from 1.125 rem at 320 px to 3.5 at 1200; 1.125 everywhere today | the same | none | none |
| `edge.attention`, `edge.disabled`, renamed | 2 px, dashed | the same | the same | the same | the same |
| `window.seam`, `window.stack` | **removed** | | | | |

- On A4 there is one column for claims and names, so the two have one value, that of today: no signed drawing on paper changes. "None" is the way `page.*` already says that it is for no slide and no cover.
- **In Brand** the values are the same. `color.border.control.disabled` takes the step of dark, and `color.surface.veil` the Void Black of its page. Product no longer needs its own `page.names`.

### The words

| Token | Today | Proposed |
| --- | --- | --- |
| `edge.attention`, was `edge.active` | What acts now: hovered, focused, in error, or over the page. What is pressed draws it twice, with `edge.gap` between the two lines. | Where to look now: in front, in focus, open or in error. Also the line of a round mark, which a thinner one would lose between the pixels. |
| `edge.disabled`, was `edge.off` | What does not answer: disabled, or behind an open dialog. | What does not answer. Nothing else is dashed. |
| `edge.gap` | The ground left between two lines: the two of what is pressed, or an edge and the ring of the focus. | The ground left between an edge and the ring of the focus. |
| `edge.pressed` | | What is held down, all round. |
| `edge.chosen` | | The one that is current, on one side alone. |
| `space.within` | Half a line: the parts of one thing. A claim and its proof, a label and its field, a ring and its words, an edge and the text it holds, the two sides of the seam. An icon keeps its own gap from its word. | Half a line: the parts of one thing. A claim and its proof, a name and its value, an edge and the text it holds, the two sides of the seam. An icon keeps its own gap from its word. |
| `space.within-small` | | A quarter of a line: the parts of one control. A label and its field, a mark and its word, a menu and the row it is about. |
| `space.read-row` | | Above and under the words of a row that is only read. A row that is pressed takes `target.least`. |
| `mark.choice` | | The width and height of the box, or of the circle, of a choice. |
| `page.claims` | | The width of the column of claims, which end on the seam of a page that proves. |
| `page.measure` | The longest line of what is read, which starts on the seam. (…) | The longest line of what is read. On a page that proves it starts on the seam. (the rest stays) |
| `edge`, the group | The edge of what is pressed, typed in or covers, and the line between rows. (…) | The thickness of a line, which says what happens. (the rest stays) |
| the three edges of a control, in `contrast.json` | The edge of a control or a row against what is next to it. | The edge of a control against what is next to it. |
| `page.names` | The column of names and claims, which end on the seam. | The width of the column of names, which end half a line from their values. |
| `color.border.control` | The neutral edge of a control, a list row or a table rule at rest. | The edge of what can be pressed or typed in, at rest; a window that is behind too, since pressing it brings it in front. Never a line that parts. |
| `color.border.control.hover` | The edge of a control while it is hovered. | The edge of a control under the pointer, or of one that has something open. |
| `color.border.layer` | | The edge of the layer in front, and the line under its title: a window, a menu, a dialog. |
| `color.border.structure` | Structure: section rules, chart grids and axes, the frame of a cover, and the lines that stay beside an open answer or round a dialog. | A line that parts: sections, rows, the head of a table, the bar; the grid and the axes of a chart, the frame of a cover, and the lines that stay beside an open answer or round a dialog. Never what can be pressed. |
| `color.border.control.disabled` | | The edge of what does not answer: dashed, and dimmer than any that does. |
| `color.surface.veil` | | Over the page behind a dialog, in the colour of the page. |
| `color.surface.raised` | The faces of controls, hovered rows, and selected rows with their mark (the node for the one current choice, a check in ink for each of several), and the plate of a figure: lighter than the page in light, higher in dark; never under body text. | The faces of controls, what is chosen, and the plate of a figure: lighter than the page in light, higher in dark; never under a menu, a dialog or body text. |
| `color.mark.node` | The one node: the result, the selection or the origin; one meaning per view. (…) | The one node of a view: it closes a claim with its proof, and marks no choice. (the rest stays) |
| `color.text.disabled` | (…) a disabled control also keeps its dashed edge and loses its fill. | (…) a disabled control loses its fill, and its dashed edge takes `color.border.control.disabled`. |
| `color.action.primary.pressed` | The fill of the primary action while pressed: one step further toward the page than hover. | The same, then: A line of `edge.pressed` stands inside it, in the ink of its words. |
| `color.action.destructive.pressed` | (…) Lines inside its edge, in the ink of its words, tell the state: one under the pointer, two while pressed. (…) | (…) A line inside its edge, in the ink of its words, tells the state: of `edge.rest` under the pointer, of `edge.pressed` while pressed. (…) |

## Patterns and guidelines

| Rule | Do | Do not |
| --- | --- | --- |
| A dialog is a question | "Remove Inter from the drawer?", `files-after-light-1440-dialog.png` | A form that needs its list: `files-after-light-1440-add.png` |
| What removes stands apart | the last entry, under a line; the last part of a page, with what it costs | 14 px from "Save" |
| A cut is seen | between two columns, with a line and "N of 10 columns are further right.", `measures-after-light-390.png` | half a figure |

## Governance and doors

No version is published and nothing reads the tokens, so each change ships in 0.x with its line in `CHANGELOG.md` (ADR 0011). **After 1.0.0 each is nearly one-way:** a major version, with the old name kept as an alias for one of them.

1. **Two names change:** `edge.active` to `edge.attention`, `edge.off` to `edge.disabled`. `space.within-small` was only drawn, never published. No alias: nobody has the old ones.
2. **`window.seam` and `window.stack` go away.** Migration: a query on the part (`@container`) for a query on the window.
3. **The page changes:** `page.names` loses the claims, in Evidence and Brand, to `page.claims`; `page.measure` is 32 rem in a narrow window, for 36; `page.margin` grows with the window, for a step.
4. **Words change under the same name:** `color.border.control` and `.structure` (ADR 0148); `color.mark.node` loses the selection and the origin; `color.surface.raised` the hovered rows and what covers; `edge.gap` the lines of what is pressed; `space.within` the label, to `space.within-small`. A product that used the old words would be wrong with no error. A need that these rules do not meet comes back through this skill, never as a variant of one product.

## Pre-mortem

A year later the products copy around these rules, because:

1. **"Our list is not 40 rem wide."** It holds. Changed here: the widths are sums and not tokens, and "The widths" says which ones come from the words of these pages.
2. **"The pane hid my list."** It may hold on a phone. Changed here: the way back names the list, and the row and its place come back. A test with people is not written yet.
3. **"The dashes look like a place to drop files."** Still a risk: test 4 comes before the first component ships.

## Tests

**The checks of this report** run beside it, in `source/`, on Chrome Headless Shell 159.0.8154.112, which `mise.toml` pins, with Node 22 and Python 3.14. **The new ones were first run on the first design:** `reach.mjs` failed in all 72 views, 185 faults: 60 layers that the keyboard did not open, 48 with a command out of reach, 36 where the focus left. A part of it is that the first pages were still: they had no behaviour to fail.

| Check | Faults planted, each caught | What it does not see |
| --- | --- | --- |
| `reach.mjs` | 13: `r-*` | a finger, a screen reader |
| `audit.mjs` | 38: `p-*` | the bottom of a page; a word that is false |
| `states.py` | 19 | a menu open over a control |
| `layers.py` | 5: `l-*` | 390 px, but for the dialog |
| `kept.py`, the colours of the images kept | 1, a pane painted in another colour | |

- **Two checks lied, and were mended.** With a name that matched no view, `reach.mjs` and `audit.mjs` said "0 faults" having opened nothing: now they stop. `p-whole` planted a list cut between two entries and passed: the check read the menu, and the list inside it scrolls.
- **Allowed, by name:** at 320 × 256 px with text at 200% the answers and a line of text do not fit, and the whole dialog scrolls; a field has no pressed form; the first button tells the pointer by its fill alone; a menu that fills the window may touch a line. In `kept.py`, four colours that are no token: two of the black veil, a rejected form, one of a white button under the veil, and the `Highlight` of Chrome in forced colours.
- **The findings of the two critics are checks now,** each first seen red. Two of them passed with their fault in at first: `audit.mjs` opened nothing in forced colours, and took a state that is not said for a button that is not there.
- After the last change all ran whole again, on the files kept here.

**In the code,** each where its increment puts it:

| Test | Level | The fault that makes it fail |
| --- | --- | --- |
| `TestTokensAreTheSignedOnes` holds each new value | unit, CI | a value changed |
| `TestRoleNamesFollowTheGrammar`, `TestChangelogNamesTheRoles`, `TestSheetHoldsTheRolesAndTheLengthsAlone` hold each new name | unit, CI | a token added and not written |
| the four edges grow by whole px, in order | unit, CI, new | `edge.pressed` at 4 px |
| a line of `type.data` and twice `space.read-row` are 36 px in a window | unit, CI, new | `space.read-row` at 0.3 rem |
| `color.border.control.disabled` stays under 40 on each ground | unit, CI, new, in `contrast.json` | the step of the live edge |
| the pinned browser gives each length in each view | browser, CI, exists | a value written twice |
| reference images of each state, and `reach.mjs` on the real layers | with each component | the planted faults of `source/faults/` |

**With people.** The drawings of the six tests were made again with these forms and stay outside the repository; the source is in `source/people/`. Test 2 no longer asks for a density: it compares the row of 57 px of today with that of 36. Test 3 was not opened on a real phone.

## Plan

Each is one pull request, green and reverted alone. The changes were tried one at a time on a copy of the tokens and of their Go tests, at `4b430a71`; the tokens are the same in main. The number says how many tests failed and have to follow.

| # | Piece | Files | Tests | Command |
| --- | --- | --- | --- | --- |
| 1 | **The lines and the small distances:** two names, `space.within-small`, `space.read-row`, `edge.pressed`, `edge.chosen`, `mark.choice`, their words | `tokens/space.tokens.json`, `tokens/mark.tokens.json`, the media, `README.md` on buttons and fields, `CHANGELOG.md` | 5 follow, 2 new | `/progetta .ai-docs/reports/systems/2026-12-26-space-and-shape-rules-2.md 1` |
| 2 | **The colour of a line:** the words of ADR 0148 and of the other colours, `color.border.control.disabled`, `color.border.layer` | `tokens/theme/`, `tokens/contrast.json` and its schema, `internal/contrast/`, which refuses a maximum today, `README.md` on lines, `CHANGELOG.md` | 7 follow, 1 new, and new code for the maximum | `/progetta .ai-docs/reports/systems/2026-12-26-space-and-shape-rules-2.md 2` |
| 3 | **The grid:** `page.claims`, `page.names`, `page.measure`, `window.seam` and `window.stack` out | `tokens/space.tokens.json`, `tokens/medium/`, `tokens/context/`, `cmd/generate/`, which names the two that go, `README.md` on the page, `CHANGELOG.md` | 5 follow | `/progetta .ai-docs/reports/systems/2026-12-26-space-and-shape-rules-2.md 3` |
| 4 | **The veil:** the reader takes an alpha, which `internal/dtcg/color.go` refuses today; then `color.surface.veil` | `internal/dtcg/`, `internal/css/`, `tokens/theme/`, `CHANGELOG.md` | new, not tried | `/progetta .ai-docs/reports/systems/2026-12-26-space-and-shape-rules-2.md 4` |
| 5 | **A margin that grows with the window,** in place of a step of 38 px at 1200. Small, but the pages here are drawn with it: without it that step stays, and at 320 px with text at 200% a part is 8 px wider than its column | `internal/css/`, `tokens/medium/`, `CHANGELOG.md` | inferred, not tried | `/progetta .ai-docs/reports/systems/2026-12-26-space-and-shape-rules-2.md 5` |

The components come after: each is designed with `/sistema-progetta`, once 1 to 5 are in.

## To decide and sign-offs

| To decide | Recommended | Answer |
| --- | --- | --- |
| Blue lines; one density; the title at 58 px; names on the line of their values; the bar on the current row; the first button with its ground; three names | yes | **yes,** by the manager session on the user's explicit delegation, 2026-12-26 |
| A row only read: a token named by its role; a pane that takes the place of the list; the text of a dialog that scrolls under its answers | yes | **yes,** the same. The other choices marked "here" were left to this design; two of them, the role of a layer and the fill of an open button, came after the critique |
| **Sign-off of the foundations,** told their costs: the column "Why, and its cost", and "Close", which leaves a question | sign after the second crit | **open** |
| The doors 1 to 4 | now, while nothing reads them | 1 and the first half of 4 were asked by name: **yes.** The others follow from ADRs 0142 and 0145 |
| Two lines of bar proposed by the crit, for `.claude/skills/sistema-progetta/SKILL.md` and `.ai-docs/craft.md`, and one of the first report | yes | **open:** only the user can say yes. No file was touched |

## Independent critique

- Level: full. This is the short reading of what changed, which the manager session asked for before the commit; the second crit follows.
- Critics: A, `critic-visivo`, on the renders; B, `critic`, on tokens, words, ADRs and plan. Neither knew of the other.
- Count: 21 findings: 21 accepted, 0 rejected, 0 to decide; 0 withdrawn, since nothing was sent back. None is blocking, 9 are important. Cost: 372,943 tokens, 7 minutes.
- **The strongest:** B1, "no jump" was false: the jump had moved from 1200 px to 1165, and is larger. A3, on a phone "Open" in a menu did nothing, the complaint of finding 3 one door along. B3, no word named the ink of a layer.
- Briefs and replies word for word, and each verdict: `2026-12-26-space-and-shape-rules-2/critique.md`, in the folder beside this file.

## Sources

- The crit of "Answers", with its drawings and its two trials; the first report; `.ai-docs/reports/research/2026-12-25-plan-signs-and-densities.md`.
- DTCG 2025.10, WCAG 3 (Editor's Draft of 2026-12-09) and APCA as the project pins them. The Figma file, read only, on 2026-12-26: Brand Foundations and Color Specification.
- ADRs 0011, 0042, 0052, 0058, 0079 to 0092, 0096, 0098, 0126 and 0131. The samples: the 24 font files of `fonts/`; the sentence on the SHA-256 of Inter was checked against the list of `fonts/`. Read for conflicts on 2026-12-26: the ADRs 0140 and 0141 of other worktrees. The numbers 0142 to 0148 are free in main and in each of them.

**Not verified:** anything with people; a screen reader; a real phone; a second browser; a real contrast theme; the margin that grows; the new Go tests, which are planned and not written; the values of the new tokens on paper, on a slide and on a cover, which are computed from the line and not drawn.
