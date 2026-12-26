<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# System of the space and shape rules, third design, 2026-12-26

- Skill: /sistema-progetta
- Commit: `8617ff62`, which is main at `788f3062` merged into the worktree `.claude/worktrees/space-and-shape-rules`.
- Answers: `.ai-docs/reports/crits/2026-12-26-design-systems-space-and-shape-rules-2.md`, findings 1 to 22, all accepted. "The findings answered" says where.
- Open first: `2026-12-26-space-and-shape-rules-3/index.html`, in the folder beside this file. It opens in a browser with no server, and shows today and the proposal, in light and dark, with each state and each layer.
- Corrected on the same day, before the merge, by what the crit's session found when it read this design again: "Independent critique".
- It replaces `.ai-docs/reports/systems/2026-12-26-space-and-shape-rules-2.md`, which stays as it was. A picture that did not change is not copied here: it is named as `-2/<name>`, in the folder of that report.

## Summary

- **The rules hold; their edges are mended.** What is cut does not look whole and can be read by the keyboard, a ring stays in its row, what does not answer is dim to its dot, and two names say what they mean: `edge.current`, `color.border.layer.front`.
- **A page to work opens with what was measured on it,** "24 files", and says the truth with a filter, empty, while it is read, and with a file that does not match.
- **The plan has the piece that was missing:** how a colour that lets something through reaches a program. Ten new tokens, two renamed, two removed, in six pieces. No token and no code changed here, and nobody was asked yet. Level: full.

## Goals

| Goal | How it is told | Result |
| --- | --- | --- |
| All of a layer is read, and each command reached, by the keyboard alone, in the narrowest and in the lowest window | `layers-whole.mjs` and `reach.mjs`: menu, long menu, dialog, dialog with a choice, menu over it, pane, form; text at 100 and 200%; 320 × 256 to 1440 × 900 | 112 views and 132, all of them opened: 0 faults. **On the second design `layers-whole.mjs` finds 276 in 48 views** |
| Each state is told from each other, and what does not answer is dim | `states.py`: 29 controls in six states, light, dark, forced colours, at 100, 150 and 200% | 0 faults. **On the second design, in light: 51** |
| One layer alone says that it answers | `layers.py`, 21 views: pages, menus, dialogs, a menu over a dialog, at 1440 and 390 px | 0 faults |
| Each text has a signed contrast, each number is true, no word goes blank, no figure is cut | `audit.mjs`, 164 views: four pages, 320 to 1920 px, each state of the drawer | 0 faults |
| No narrower text while a window grows, and a name changes place once at most | the same, at each pixel from 320 to 1920 | never narrower; one jump for each page, at 938: 337 px in the measures and 334 in the settings, for 542 before. The list of Files gives its pane room once, at 1122, from 1016 to 641 px, and wraps no row |
| What is under the finger stays there when the reading ends, and when a file stops matching | `still.mjs`: at the top and halfway, with a menu open, with the focus out of sight, with one file alone; 320 to 1440 px, text at 100 and 200% | 160 views in Chrome, and as many in Firefox 158 and in WebKitGTK 2.52: 0 px, the focus stays, the title says the error once |
| More rows where one finds and compares | whole rows of Files at 1440 × 900 | 14, for 10 today |

Not looked at: a real phone, a second browser but for the row above, a screen reader, a real contrast theme, paper, a slide, a cover, a switch. **Questions asked,** both to the manager session, which answered on 2026-12-26 on the user's explicit delegation: how the slope of the margin is written, and how a view says the strength of a colour. See "To decide and sign-offs".

### The findings answered

| # | Finding, in short | Answer | Seen in |
| --- | --- | --- | --- |
| 1 | The text of a dialog that is cut is not read by the keyboard | It is the first stop of Tab, with its ring; the arrows scroll it (ADR 0143) | `files-after-light-320x844-dialog-t32.png` |
| 2 | What is cut looks whole | The edge cuts a line through its letters, at rest **and after each arrow,** which the crit had not asked | `files-after-light-320x256-menu-t32.png`, `layers-whole.mjs` |
| 3 | The ring of a button in a row lies on the rows beside it | Inside it (ADR 0142) | `states-after-light.png`, "Button in a row" |
| 4 | Two boards draw the states by hand | They take those of the pages: `pin.mjs` writes `pinned.css` from `after.css`, and `drawn.css` is gone | `choice-order-light.png` |
| 5 | A disabled choice keeps its dot in full ink | `color.text.disabled`, and a check with an upper limit | `states-after-light.png`, last rows |
| 6 | A name jumps by 542 px | 337 at 938: the claims grow from 20 to 33 rem | the sweep |
| 7, 8 | `color.border.layer` and `edge.chosen` say more than their role | `color.border.layer.front`, `edge.current` | "The words" |
| 9 | Nobody says what a task is | A page, a pane or a layer; the audit counts the filled buttons of each | `audit.mjs`, `two-filled` |
| 10 | Files at rest is close to anybody's | It opens with "24 files" and its proof; five more states are drawn (ADR 0149) | `files-after-light-1440.png`, `files-after-light-1440-find-literata.png` and the four beside it |
| 11 | The checks say more than they look at | Each prints what it does not look at and how many views it opened; the contrast of every text is read; the program and one command are in the folder | "Tests" |
| 12 | Values drawn and not written | Written; ADR 0150 for the label | "The values in each medium", "What a dialog measures" |
| 13 | The plan leaves out a published interface | Piece 4, and the form of the slope in piece 6, both tried on a copy (ADR 0151) | "Plan" |
| 14 | One menu hangs in four ways on the boards; a field does not say it is open | The boards use `place.js`, the script of the pages; "Field, open" has 2 px of ink and an arrow | `choice-dialog-light.png`, `choice-corners-light.png` |
| 15 | Three cases with no drawing or no rule | After a removal the focus goes to the row after, or to the title; a menu stands over its dialog; the three disabled buttons, dark and forced colours on a phone are drawn. **A switch is left to its component** | `files-after-light-1440-removed.png`, `files-after-dark-1440-choice.png`, `files-after-dark-390x844-menu.png` |
| 16 | The first button answers the pointer with its ground alone | 1 px inside, in the ink of its words | `states-after-light.png` |
| 17 | "In focus" and "open" are one drawing | In a row they are told apart. Elsewhere one stands 4 px outside the other, as the crit accepted | the same |
| 18, 19 | Two drawings give way in forced colours; a menu that opens moves its window by 1 px | Drawn as the crit cured them | `states-after-forced.png`, `windows-after-dark-1440-menu.png` |
| 20 | Values stand beside names in two ways | The boards take the list of the pages | `choice-layers-light.png` |
| 21 | Rules and drawings differ in four places | The name of a chosen mark is heavier; a dialog stands on `page.margin`; no form is in a dialog; `color.surface.pressed` loses the row; `page.names` says its two uses | "The words" |
| 22 | Two faults of the sheets | Both mended | `choice-corners-light.png`, `states-after-light.png` |

## Non-goals

- **Components.** Buttons, fields and tables here are specimens: none is specified or signed. The form of a switch, the first view of a page of Brand, and what parts two charts stay open.
- **Colours, faces, icons and motion.** Three roles take steps that exist. The arrows, the crosses and the way back in the pages are drawn only for them.

## Foundations

Only what changed since the second design. The choices of the crit are in its "Decisions", and in the ADRs; those marked **here** were taken to draw its fixes, and the crit has not read them.

| Choice | Why, and its cost | Runner-up, and its best case | Kind |
| --- | --- | --- | --- |
| The margin is a slope between two tokens | the least at `window.least`, 20 rem, the most at `window.wide`; under 20 rem it stays at 18 px, or 36 with text at 200%. One token more | a number in the generator: no new name, but a visual value outside the data | the manager session |
| `alpha`, only where a colour is not whole | who reads `hex` alone gets a whole colour, never another (ADR 0151) | eight figures: one member, but red and alpha change places in Qt | the manager session; tried |
| **Here:** while the arrows scroll a menu it stops only where its edge cuts a name, or at an end | the end of a list and a cut are told apart at every step. The list moves by less or more than one entry | the browser's own scroll: even steps, but on the second design the edge fell between two entries 270 times | measure |
| **Here:** in the lowest window with text at 200% the entries of a menu close up, 61 px each for 84 | a name more is seen, and none is under 44 px. The menu is tighter there | "5 entries" in the head, alone: a count, and one name | measure |
| Filtered, the title is "2 of 24", with "files" for who listens, and the list does not move while one types | what is under the pointer stays there | "2 of 24 files": clearer alone, but at 390 px it takes two lines and pushes the list | the manager session |
| **Here:** a file that does not match is said in the title, in its row and in its pane, with one sign | the row is found without reading 24; three signs in a view | only in the title: quieter, and one has to look for the row | judgement; people |
| **Here:** a question may hold one choice that it needs | "Remove Barlow Medium" asks which face the titles take: without it the titles are left with no face | a pane for it: it has room, but the question is lost | judgement |
| **Here:** what is chosen takes `type.strong`, not a weight by hand | the role exists, 600; its words gain it | a role of its own: exact, and a name for one weight | grammar |

### The drawer in each state

| State | Title | Beside it | The rest |
| --- | --- | --- | --- |
| Whole | 24 files | "Four families, 2,821.8 KB in all. Each SHA-256 is that of the file of its origin.", closed by the node | |
| Filtered | 2 of 24; heard, "2 of 24 files" | "774.4 KB of 2,821.8. Each is the file of its origin.", and the node | the pane stays on its file |
| Nothing found | 0 of 24; heard, "0 of 24 files" | no sentence, no node | "No name in the drawer holds “roboto”." and "Show all 24 files" |
| Empty | No files yet | "Each file you add is checked against the one of its origin." | no list and no pane: "Add a face" alone |
| Being read | Reading; heard, "Reading 24 files" | "9 of 24 so far. Each of the others answers once it is read.", not on a phone | rows not read are dim, their tools dashed |
| One does not match | 24 files; heard, the sentence too | the sign of an error, "Inter is not the file of its origin.", over the list on a phone | **made up, to show the state:** the real files all match |

### The rows stay under the finger

The first rows answer while the others are still read, so nothing over them may change its height. The end of the reading moves nothing now. The error does, where it stands over the list, and there the page scrolls by as much. **For "Literata Italic":** 70 px at 390 and at 320 px; with text at 200%, 196 at 390, 252 at 320 and 140 at 768, and up to 56 more when its own row, over the finger, grows by a line. **For "Inter",** shorter: 42 at 390, 70 at 320; at 200%, 140, 196 and 84. It is 0 at 768 at 100%, and at 1440.

**The height kept empty from the start was judged and not drawn:** it depends on a name nobody knows yet, and a file can stop matching after the reading, so the longest would stay empty for good. The scroll covers each case alone, the short list too: the page makes itself longer.

### The pictures

- **Kept here,** 46: those that changed or are new. `files-*`, `measures-*`, `settings-*` and `windows-*` are pages, with the theme, the width, what is open, and `t32` for text at 200%; `states-*` the sheets of the states; `choice-*` the boards where each rule stands beside the forms it beat: `-act`, `-behind`, `-chosen`, `-corners`, `-dialog`, `-layers`, `-order`, `-rows`.
- **Not changed, in the folder of the second design,** 12: `-2/choice-claim-light.png`, `-2/choice-compare-light.png`, `-2/choice-read-only-light.png`, `-2/choice-disabled-*`, `-2/choice-parting-*` and `-2/choice-signs-*` in light and dark, `-2/files-after-light-390x844-pane.png`, `-2/files-after-light-844x390-dialog.png`, `-2/measures-after-light-390.png`.
- **Made again** with Chrome, from `source/`: `OUT=<folder> node pages.mjs files,after,light,390,844,menu` makes `files-after-light-390x844-menu.png`, and the others in the same way, by their names; `node sheets.mjs <folder> layers,dark` a board; `OUT=<folder> node sheet.mjs after,light` a sheet of the states.

### The keyboard

| Layer | First focus | Inside | Out |
| --- | --- | --- | --- |
| Menu | its first entry, or the chosen one | arrows, Home, End | Escape: closed, the focus on its button. Tab: closed, the focus on what follows it |
| Dialog | its title | text that is cut first, then its controls, round and round | Escape is the answer that keeps things. **Confirmed:** the row after, or the one before, or the title |
| Menu over a dialog | its chosen entry | the same as a menu | Escape closes the menu alone |
| Pane | its title | Tab, as in a page | Escape or "Back to the 24 files": the same row, the same place |

## Colour

No signed value changes. Lc by `internal/contrast` of the project.

| Pair | Light | Dark | Brand | Target |
| --- | --- | --- | --- | --- |
| The line of the layer in front, `color.border.layer.front`: `neutral.20` in light, `neutral.95` in dark and Brand | 96.8 | 96.0 | 96.7, computed | 45 |
| The dot and the tick of what is disabled, `color.text.disabled` | 69.8 | 61.0 | not drawn | under the ink of what is live |
| An edge that does not answer, `color.border.control.disabled`: `neutral.77`, and `.58` in dark and Brand | 32.6 | 31.3 | 32.0 | **under 45 on purpose**; 40 at the most |
| The strongest word behind a dialog | 29.5 | 29.3 | 25.9, computed | **30 at the most, on purpose** |

The others are those of the second design: a line that parts 56.5, 52.3 and 53.0; an edge that can be pressed 58.9, 49.1 and 49.8. Behind a dialog it is 28.7 in forced colours.

## Space, layout, shape and elevation

`.ai-docs/topics/design/space.md`, "The rules", holds the rules in short. Heights of the same content, today and proposed, in px: Files 1837 and 1453 at 1440, 3273 and 1445 at 768, 5312 and 2526 at 390; Measures 1303 and 1190, 3037 and 1329, 3333 and 1724; Settings 1424 and 1398, 1550 and **1580,** 1766 and **1888,** longer because "Save" and "Remove" have a part each.

### The widths

At which a part changes form: the room of the part, not of the window. Each is the sum of what must fit, so none is a token; a component writes its own.

| Width, rem | What changes | Its sum |
| --- | --- | --- |
| 63.5 | a pane stands beside its list | 40 of a list, `space.group` 3.5, `page.names` 20 |
| 53 | claims and names stand beside their text; the column of the claims then grows to `page.claims` | `page.names` 20, half a line, `page.measure` 32 |
| 50 | the sentence of a page stands beside its title while it is empty | the longest title, half a line, the first button |
| 40 | a list to act on takes one line for each row, and the sentence of its page stands beside the title | its longest name, three numbers and "More" |
| 30, 24, 17.75, 16.75 | the name goes over its row in a table to compare; joined options stand one under the other; so do values; so do the tabs | the longest words of these pages |

**Where they do not hold:** the last six come from the words of these pages, so a component measures its own.

### What a dialog measures

Its line, its veil and its place are of the system. The rest is **left to its component,** and written here so that it starts from what was drawn: 36 rem wide at the most, and never nearer to a side than `page.margin`; 8% of the window from the top, between 12 px and 5 rem; `space.next` inside, 5% of a narrow window; three lines of text at least, 5.25 rem, under which the whole sheet scrolls; its two outer outlines 4 and 10 px out.

## Tokens

Same format, grammar and tiers. Each value in rem in a window follows the text of the reader.

### The values in each medium

| Token | Wide | Narrow | A4 | Slide | Cover |
| --- | --- | --- | --- | --- | --- |
| `space.within-small`, new, a quarter of a line | 0.4375 rem | the same | 6.25 px | 14 px | 17.5 px |
| `space.read-row`, new, a seventh | 0.25 rem | the same | 3.571 px | 8 px | 10 px |
| `edge.pressed`, `edge.current`, new | 3, 4 px | the same | the same: nothing is pressed there | the same | the same |
| `mark.choice`, new | 1.5 rem | the same | the same | none | none |
| `page.claims`, new | 33 rem | 33 rem | 290 px | none | none |
| `page.names` | **20 rem,** 33 today | 20 rem | 290 px, as today | none | none |
| `page.measure` | 32 rem | **32 rem,** 36 today | 395 px | none | none |
| `page.margin` | 3.5 rem | 1.125 rem, today everywhere; **the least of a slope,** by piece 6 | 48 px, the same | none | none |
| `window.least`, new | 20 rem, one value: a query takes no variable | | | | |
| `edge.attention`, `edge.disabled`, renamed | 2 px, dashed | the same | the same | the same | the same |
| `window.seam`, `window.stack` | **removed** | | | | |

| Colour, new | Light | Dark | Brand |
| --- | --- | --- | --- |
| `color.border.layer.front` | `neutral.20` | `neutral.95` | as dark |
| `color.border.control.disabled` | `neutral.77` | `neutral.58` | as dark |
| `color.surface.veil` | the page, `neutral.96`, at 0.75 | the page, `neutral.19`, at 0.55 | Void Black, its page, at 0.55 |

### The words

| Token | Today | Proposed |
| --- | --- | --- |
| `edge.attention`, was `edge.active` | What acts now: hovered, focused, in error, or over the page. (…) | Where to look now: in front, in focus, open or in error. Also the line of a round mark, which a thinner one would lose between the pixels. |
| `edge.disabled`, was `edge.off` | What does not answer: disabled, or behind an open dialog. | What does not answer. Nothing else is dashed. |
| `edge.gap` | The ground left between two lines: the two of what is pressed, or an edge and the ring of the focus. | The ground left between an edge and the ring of the focus. |
| `edge.pressed` | | What is held down, all round. |
| `edge.current` | | The one that is current, on one side alone. What is only chosen has its tick. |
| `edge`, the group | The edge of what is pressed, typed in or covers, and the line between rows. (…) | The thickness of a line, which says what happens. (the rest stays) |
| `space.within` | Half a line: the parts of one thing. A claim and its proof, a label and its field, a ring and its words, an edge and the text it holds, (…) | Half a line: the parts of one thing. A claim and its proof, a name and its value, an edge and the text it holds, (the rest stays) |
| `space.within-small` | | A quarter of a line: the parts of one control. A label and its field, a mark and its word, a menu and the row it is about. |
| `space.read-row` | | Above and under the words of a row that is only read. A row that is pressed takes `target.least`. |
| `mark.choice` | | The width and height of the box, or of the circle, of a choice. |
| `page.names` | The column of names and claims, which end on the seam. | The width of the column of names, which end half a line from their values, and the least of the column of claims. |
| `page.claims` | | The most the column of claims takes, which end on the seam of a page that proves. |
| `page.measure` | The longest line of what is read, which starts on the seam. (…) | The longest line of what is read. On a page that proves it starts on the seam. (the rest stays) |
| `page.margin` | The least distance from the text to the edge of the window or of the sheet. | The distance from the text, or from a dialog, to the edge of the window or of the sheet. In a window it grows from `window.least` to `window.wide`. |
| `window.least` | | The narrowest window a page is drawn for. Under it nothing gets smaller. |
| `type.strong` | (…) and the name of a part inside a part. (…) | (…) the name of a part inside a part, and the name of what is chosen. (the rest stays) |
| `color.border.control` | The neutral edge of a control, a list row or a table rule at rest. | The edge of what can be pressed or typed in, at rest; a window that is behind too, since pressing it brings it in front. Never a line that parts. |
| `color.border.control.hover` | The edge of a control while it is hovered. | The edge of a control under the pointer, or of one that has something open. |
| `color.border.control.disabled` | | The edge of what does not answer: dashed, and dimmer than any that does. |
| `color.border.layer.front` | | The edge of the layer that answers, and of the one it was opened from, and the line under its title. |
| `color.border.structure` | Structure: section rules, chart grids and axes, (…) | A line that parts: sections, rows, the head of a table, the bar; the grid and the axes of a chart, the frame of a cover, and the lines that stay beside an open answer or round a dialog. Never what can be pressed. |
| `color.surface.veil` | | Over the page behind a dialog, in the colour of the page. The one colour that lets something through. |
| `color.surface.raised` | The faces of controls, hovered rows, and selected rows with their mark (…) | The faces of controls, what is chosen, and the plate of a figure: lighter than the page in light, higher in dark; never under a menu, a dialog or body text. |
| `color.surface.pressed` | A control or a row while it is pressed. | A control while it is pressed. A row keeps its ground, which says whether it is chosen. |
| `color.mark.node` | The one node: the result, the selection or the origin; one meaning per view. (…) | The one node of a view: it closes a claim with its proof, and marks no choice. (the rest stays) |
| `color.text.disabled` | (…) a disabled control also keeps its dashed edge and loses its fill. | (…) a disabled control loses its fill, its tick or its dot takes this ink, and its dashed edge `color.border.control.disabled`. |
| `color.action.primary.pressed` | The fill of the primary action while pressed: (…) | The same, then: A line stands inside it, in the ink of its words: of `edge.rest` under the pointer, of `edge.pressed` while pressed. |
| `color.action.destructive.pressed` | (…) Lines inside its edge, in the ink of its words, tell the state: one under the pointer, two while pressed. (…) | (…) A line inside its edge, in the ink of its words, tells the state: of `edge.rest` under the pointer, of `edge.pressed` while pressed. (…) |
| the three edges of a control, in `contrast.json` | The edge of a control or a row against what is next to it. | The edge of a control against what is next to it. |

## Governance and doors

No version is published and nothing reads the tokens, so each change ships in 0.x with its line in `CHANGELOG.md` (ADR 0011). **After 1.0.0 each is nearly one-way:** a major version, with the old name kept as an alias for one of them.

1. **Two names change:** `edge.active` to `edge.attention`, `edge.off` to `edge.disabled`. No alias: nobody has the old ones. The names the second design drew and the crit changed were never published.
2. **`window.seam` and `window.stack` go away.** Migration: a query on the part (`@container`) for a query on the window.
3. **The page changes:** `page.names` loses the claims, in Evidence and Brand, to `page.claims`; `page.measure` is 32 rem in a narrow window, for 36; `page.margin` is a slope, for a step.
4. **Words change under the same name,** those of the table that have a "Today". A product that used the old words would be wrong with no error. A need that these rules do not meet comes back through this skill, never as a variant of one product.
5. **The views gain a member,** `alpha`. A program that reads `hex` alone sees the veil whole, and hides the page behind a dialog: the changelog says it in that line.

## Pre-mortem

A year later the products copy around these rules, because:

1. **"The title is a number, and ours has none."** It holds. The rule says it: only when there is a real measure; the settings keep their title.
2. **"The dialog is too small for our form."** It is a question, with one choice at most; the form has the pane. If three products ask, the rule is wrong, and it comes back here.
3. **"The dashes look like a place to drop files."** Still a risk: test 4 comes before the first component ships.

## Tests

**All of them with one command,** from the folder: `node source/check.mjs`, run whole again after the last change; `node source/check.mjs faults` plants each fault and wants its own finding. It builds the program for the contrast from `source/lc.go`, on the code of the project. Chrome Headless Shell 159.0.8154.112, which `mise.toml` pins, Node 22, Go 1.27.5, Python 3.14 with Pillow.

| Check | Faults planted, each caught | What it does not look at, as it prints |
| --- | --- | --- |
| `audit.mjs`, 164 views and three pages at 1601 widths | 53 | the bottom of a page, but for its texts; the colours of an image; a false word, but for the count and the file that does not match; texts under a veil and in forced colours |
| `states.py`, 9 sheets | 24 | a screen reader; other words; Brand; a real contrast theme; a switch |
| `reach.mjs`, 132 views | 17 | a screen reader, a pointer, a touch, other keys |
| `still.mjs`, 160 views; `still-firefox.mjs` and `still-webkit.py`, by hand, 160 each | 9 | a real finger and a screen reader; a pointer over a row, tried once by hand; the buttons of an open pane, which are not the same when its file stops matching; a list that is scrolling at that moment |
| `layers-whole.mjs`, 112 views | 3 | a text of a dialog once scrolled; dark and forced colours; text between 100 and 200% |
| `layers.py`, 21 views | 6 | any width but 1440 and 390 px; the words in a layer; what moves when it opens |
| `kept.py`, 46 images | 2, by hand: a part painted in another colour, a folder with no image | a colour on less than 0.4% of an image |

- **Three checks lied, and were mended.** The browsers of two checks could take one port and read each other's page, so a "0 faults" was not always of its own view: each now asks its own browser for the port, and every number here is from after. `kept.py` said "0 faults" on a folder with no image. The sweep said "0 views" of the 4803 it opened. A fourth, the new one on a text under a control, was red on a text clipped by its own layer: it does not look there now.
- **Two faults that no check saw** while these fixes were drawn: names 10 px under the line of their values, seen by eye and now read by `audit.mjs`, and a scroll bar that takes 12 px from the page when it appears, seen by Firefox alone, since the other checks hide the bars; `still.mjs` shows them. Walked with the real Tab at 320 and 390 px, the focus stays and the next one goes on from it.
- **Allowed, by name:** at 320 × 256 px with text at 200% a dialog, with or without a choice, scrolls whole, answers included; a field has no pressed form; a tab and a quiet button that are disabled have no edge, as at rest; the list of Files narrows once. In `kept.py`, four colours that are no token: two of the black veil, a rejected form; a white button under the veil; the `Highlight` of Chrome.

**In the code,** each where its increment puts it. A row marked "exists" follows the change.

| Test | Piece | The fault that makes it fail |
| --- | --- | --- |
| `TestTokensAreTheSignedOnes`, `TestRoleNamesFollowTheGrammar`, `TestChangelogNamesTheRoles`, `TestSheetHoldsTheRolesAndTheLengthsAlone`, exist | each | a value changed, a token added and not written |
| the four edges grow by whole px, in order; each distance is ¼, ½, 1, 2 or 4 lines; a line of `type.data` and twice `space.read-row` are 36 px | 1 | `edge.pressed` at 4 px; `space.read-row` at 0.3 rem |
| `color.border.control.disabled` stays under 40 on each ground, in `contrast.json` | 2 | the step of the live edge |
| a view is refused when a colour that is not whole has no `alpha`, and when a whole one has it; an `alpha` of 0, 1 or 1.2 is refused | 4 | the member left out; `alpha: 1` |
| the veil has the three components of `color.surface.page`, in light, dark and Brand; a pair with it is refused | 5 | the page changed alone; a pair added |
| the pinned browser gives the margin at its least, 36 px, at 320 px with text at 200%, and 18, 21, 37.3 and 56 px at 320, 390, 768 and 1200 | 6 | the slope with no least |

**With people.** The drawings of the six tests were made again with these forms and stay outside the repository; the source is in `source/people/`. Nobody was asked. Test 3 was not opened on a real phone.

## Plan

Each is one pull request, green and reverted alone, in this order. Tried on copies of the tokens and of their Go tests: 1 to 3 at `4b430a71`, whose tokens and generator main still has; 4 and 5 together on `worktree-type-resolved-views` at `f5caa0a5`; 6 on main. The number says how many tests failed and have to follow.

| # | Piece | Files | Tests | Command |
| --- | --- | --- | --- | --- |
| 1 | **The lines and the small distances:** two names, `space.within-small`, `space.read-row`, `edge.pressed`, `edge.current`, `mark.choice`, their words, those of `type.strong` | `tokens/space.tokens.json`, `tokens/mark.tokens.json`, `tokens/type.tokens.json`, the media, `README.md` on buttons and fields, `CHANGELOG.md` | 5 follow, 3 new | `/progetta .ai-docs/reports/systems/2026-12-26-space-and-shape-rules-3.md 1` |
| 2 | **The colour of a line:** the words of ADR 0148 and of the other colours, `color.border.control.disabled`, `color.border.layer.front`; `front` and `disabled` join the grammar | `tokens/theme/`, `tokens/contrast.json` and its schema, `internal/contrast/`, which refuses a maximum today, `README.md` on lines, `CHANGELOG.md` | 7 follow, 1 new, and new code for the maximum | `/progetta .ai-docs/reports/systems/2026-12-26-space-and-shape-rules-3.md 2` |
| 3 | **The grid:** `page.claims`, `page.names`, `page.measure`, `window.seam` and `window.stack` out | `tokens/space.tokens.json`, `tokens/medium/`, `tokens/context/`, `cmd/generate/`, which names the two that go, `README.md` on the page, `CHANGELOG.md` | 5 follow | `/progetta .ai-docs/reports/systems/2026-12-26-space-and-shape-rules-3.md 3` |
| 4 | **The strength of a colour, in every output** (finding 13, ADR 0151): the reader takes `alpha`, the style sheet writes it in the colour, a view in a member of its own. **It waits for `type-resolved-views`,** which changes the same two files | `internal/dtcg/`, `internal/css/`, `internal/views/views.go`, `tokens/armorer.views.schema.json`, `internal/contrast/`, which has to refuse such a colour, `CHANGELOG.md`, with the line on who reads `hex` alone | 3 follow, 2 new | `/progetta .ai-docs/reports/systems/2026-12-26-space-and-shape-rules-3.md 4` |
| 5 | **The veil:** `color.surface.veil`, in light, dark and Brand; a colour by hand and with no pair, so two tests name it as their exception | `tokens/theme/`, `tokens/context/brand.tokens.json`, `README.md`, `CHANGELOG.md` | 7 follow, 2 new | `/progetta .ai-docs/reports/systems/2026-12-26-space-and-shape-rules-3.md 5` |
| 6 | **A margin that grows with the window:** `window.least`, and a slope in the style sheet, `max(1.125rem, 1.125rem + (100vw - 20rem) * 0.04318)`, made from the four values. Until it ships the margin is a step of 38 px at 1200 | `tokens/space.tokens.json`, `internal/css/`, `cmd/generate/`, `CHANGELOG.md` | 7 follow, 1 new | `/progetta .ai-docs/reports/systems/2026-12-26-space-and-shape-rules-3.md 6` |

- **Inferred, not tried:** how the ten tests of 4 and 5 fall between the two, that `internal/contrast` refuses a colour that is not whole, and the new code for a maximum in 2.
- 1, 2, 3 and 6 wait for nobody. 5 needs 4. The components come after: each is designed with `/sistema-progetta`, once 1 to 6 are in.

## To decide and sign-offs

| To decide | Recommended | Answer |
| --- | --- | --- |
| How the slope of the margin is written | a token, `window.least`, 20 rem; over a number in the generator, and over the step kept | **the token,** by the manager session on the user's explicit delegation, 2026-12-26: it is a visual value, so it is data; its name says what it is; under it the margin stays at its least, and a test holds it at 320 px with text at 200% |
| How a view says the strength of a colour. **One-way door from 1.0.0** | a member `alpha`, there only when the colour is not whole; over eight figures, and over the veil left out | **`alpha`,** the same, with three conditions: ADR 0151 |
| **A label at 7 px from its field, for 14.** It changes a distance that **the user** decided (ADR 0083) | 7 px (ADR 0150) | **yes,** by the manager session on the same delegation; **the user looks at it again at the sign-off below** |
| An error that comes over the list on a phone | the page scrolls by its height; over its height kept empty, and over rows that answer only at the end | **the scroll,** the same, chosen on the measures above (ADR 0149) |
| The choices marked "here" | as drawn | read again by the crit: they hold |
| **Sign-off of the foundations,** told their costs: the column "Why, and its cost" here and in the second design, and "Close", which leaves a question | sign | **open:** only the user can |
| The lines of bar proposed by the two crits, for `.claude/skills/sistema-progetta/SKILL.md` and `.ai-docs/craft.md` | yes | **open:** only the user can say yes. No file was touched |

## Independent critique

- Level: full. The second crit is the last of this work. Its session, `armorer-forma-critica-2`, read again what changed, at `cffd97f1`: **"ready with fixes", nothing blocking.** The 22 findings are answered; the choices marked "here", ADRs 0150 and 0151 and the order of the pieces hold. It gave four corrections, all accepted and made here:
  1. important: the list went down by 30 to 324 px when the reading ended, under the finger. The check read the filter alone; it reads each state now;
  2. important: the pane stayed empty when the one file a filter shows was removed. It takes the file after it, in the whole drawer;
  3. minor: a field that does not answer grew by 2 px, and moved "Find". The width of its heavier word is kept from the start;
  4. minor: "2 of 24" did not say of what to who listens.
- No critic has read how the page scrolls, nor `still.mjs`: the crit asked for no other reading, the checks are enough.

## Sources

- The crit of "Answers", with its `cure.patch`, its check and its two measures; the second design; ADRs 0011, 0013, 0038, 0083, 0086 and 0142 to 0149; `internal/dtcg/`, `internal/css/`, `internal/views/`, `cmd/generate/` and their tests, in main and in `worktree-type-resolved-views`.
- DTCG 2025.10, for the `alpha` of a colour; Qt 6.10.2 on this machine, tried and not read. The Figma file, read only, on 2026-12-26.
- The samples: the 24 font files of `fonts/`. The sentence on a SHA-256 was checked against the list of `fonts/`.

**Not verified:** anything with people; a screen reader; a real phone; a second browser, but for `still.mjs`; a real contrast theme; the new Go tests, which are planned and not written; the values of the new tokens on paper, on a slide and on a cover, and those of Brand, which are computed and not drawn.
