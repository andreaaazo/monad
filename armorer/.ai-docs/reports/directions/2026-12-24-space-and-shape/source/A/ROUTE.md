<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Route A: a gap is a line left blank

First written before any page was drawn; corrected as the pages taught. "Learned" marks what changed.

## 1. The idea and its chain

**A gap is a line left blank.** Half a line ties, one says "next", two say "another thing", four say "another subject".

1. Brief: the gap draws the form, so a distance has to say something a reader already knows.
2. Truth of the making: the signed type counts in lines, a claim is as tall as its 2, 3 or 4 lines; and in plain text a blank line has always said "something else begins".
3. So distances are counted in lines of the medium, and a claim stands off its lines by the white that already stands between two lines of text: 28 minus the 13.1 of a capital (0.7275 of 18) is 14.9, near half a line.

It measures the distance between things. It does not put things on rows: heights stay free (a control is 44, a Literata line 36).

## 2. The unit and the set

| Blank | Says | Window and phone, 28 | A4, 24 | Slide, 54 | Cover, 64 |
| --- | --- | --- | --- | --- | --- |
| half a line | the same thing: a claim and its lines, a word and its edge, a head and its text | 14 | 12 | 27 | 32 |
| one line | the next one: the other claim, the next paragraph, the next field | 28 | 24 | 54 | 64 |
| two lines | another thing | 56 | 48 | 108 | not used |
| four lines | another subject | 112 | not used | not used | not used |

Each is twice the one before, so "twice around a group" is one step up the set. It stops at four because a claim does. Margins of a page: 56 window, 14 phone, 48 A4, 81 slide, 48 cover; the slide's 81 is a line and a half, the one margin out of the set.

Learned: A4 has no four-line blank. With 96 after the name the CV ran over its sheet, and a CV is one subject.

A text's box is its lines; a claim's box is its letters. Between two claims the blank is a true empty line: 28 between boxes, 43 between letters.

## 3. The lines of alignment

As the tool counts them:

| Page | Lines | Where |
| --- | --- | --- |
| Evidence | 2 | 602 and 616, the seam |
| Brand | 2 | 836, 850 |
| Product | 6 | 312 rings, 434 and 448 the seam, 948 settings and actions, 982 the words of the settings, 1132 the second column of actions |
| A4 | 2 | 338, 350 |
| Slide | 2 | 1125, 1152 |
| Cover | 2 | 95 (the claim's own left end), 470 |
| Phone | 1; Product 5 | 14; in Product also 28, 48, 62, 198 |

The seam is a gap of half a line, not a stroke. Names end on it, reading starts on it, and "Monad" is a name: it ends on the seam in Evidence, Brand, Product and the slide, so the margin is no longer a line.

Learned: the seam falls where the mass of the page balances, on a whole line of 28 from the left where the claims allow it: 616 in Evidence, 448 in Product, 850 in Brand, where the longest claim decides. In Evidence what is wide (the table, the two sentences in Literata, the samples, the versions) runs 768 px to the right margin; the claims and their lines stand 287 from the left edge and 312 from the right.

## 4. A claim and its lines

Beside, half a line; on a phone over them, by the same half. The next claim is one line away: twice, so each claim is nearer to its lines than to its neighbour. The violet node closes the lines of the measured claim, as a mark closes a proof. It is 18 px and does not fit the 14 px gap.

## 5. The corner: square

A line of text has square ends, and an edge is the outline of a line. Round belongs only to what is a choice: the ring and the node.

Rejected: half a line of radius. Its geometry is right, since the edge then keeps the same distance round the corner, but it looks like every other product.

## 6. The edge

- 1 px, `--color-border-control`, for what is pressed or typed in; half a line from the letters. At 44 px that is 13.1 of capital and about 15 above and below, 14 at the sides.
- 2 px for a hovered secondary control, the focus, an error, and what covers, which has to be heavier than the hairlines under it. Dashed for what is disabled.
- A drawn line only between rows that are pressed, and between the rows of a table, where the cells stand farther apart than the rows.
- What covers has a 2 px edge on the raised ground, no shadow and no veil. A line is whole or blank: each group that a menu comes within half a line of, or a dialog within one line, goes blank whole. A menu blanks the smallest group, a dialog the outermost. `covers.js` measures it when a cover opens, when the page scrolls and when the window changes; without the script a cover would cut words.
- Under a dialog the page is out of reach, and looks like all that is out of reach: disabled ink, dashed edges, no fill, no ground. In forced colours it is `GrayText`.
- An entry of a menu draws its state 4 px inside its 44: ground and a 1 px edge under the pointer, a 2 px ring for the focus. Two neighbours never touch, and in forced colours the edge stays.
- The ring stands at the start: of the row in a list, of the words in a setting, on every window.

## 7. When a view is full

The gaps stay. Actions that depend on settings stand under them, in two columns. A head goes beside its text and not over it, two lines are joined into one (date and commit), what is left goes below or is cut.

## 8. The groups of each page

- evidence: title with its author; the pair, with 7.34 s and 15 s; the opening; "What was measured"; "What this does not say"; "Where monados is slower", with its text, its pair (83 ms, 35 ms) and its table; "Run it again".
- brand: the opening, with "Controlled" and "Performance"; the artwork; monados, Armorer, Boot benchmark.
- product: the task; the list with five runs, and in Boot its two claims; the three settings; the actions; in the dialog its two fields and its actions.
- cv: who, with the name on one line and its one text; monados with its results, and in it "Where monados is slower", which is one group of three parts (head, claim, lines) because it has one claim; Armorer; Monad; at the foot, where they would stand, the note on experience, education and contacts. The name takes the fixed step of two lines (50.9 px) and is not a claim: its text has three.
- slide: the title; the pair; the command with its date. cover: the title; the claim.

## 9. What fell

The two claims (`wide-1.html`), kept 2:

1 letters to letters, the claims nearly touch. 3 one line beside with the node in it, handsome, but every outer level doubles again. 4 two between, the pair falls apart. 5 a drawn line where distance already speaks. 6 28 and 28, equal ties that need a line to repair. 7 the proof is read before the claim. 8 stacked, longer, no equal height; kept on the phone. 9 crossed sides, the central line breaks. 10 two columns, narrow text, one left edge. 11 the claim is shorter than its four lines. 12 four between, two subjects. 13 a word space, the letters crowd. 14 claim at the margin, 15 s stands far from its lines. 15 the node in the blank line belongs to neither.

The rest (`wide-2.html`), kept 1, 9, 11 (with the ring moved to the start of the row), 16 and 19 (with the 2 px edge of 14):

2 a radius of 2 has no reason. 3 see "The corner". 4 a pill, no line ends so. 5 and 6 controls of 56 are too heavy. 7 a head with no blank. 8 a head over its text, only where the view is narrow. 10 the name over its line leaves the seam; kept on the phone, and its ring at the start is now the rule everywhere. 12 rows with nothing drawn do not look like things to press. 13 and 14 the edge touches the text it cuts. 15 was kept at first and fell: its blank cut words and figures, "Audic", "7.", "was not fo". 17 16 px is out of the set. 18 settings below the list, an alternative.

## 10. What the check still reports

| Page | Reported | Measure | Whose |
| --- | --- | --- | --- |
| brand | gap 893.5 (1440), 488 (390) | the artwork fills it; the tool leaves images out of the gaps | the tool's |
| product, 1440 | gap 11.5 | "Memory" to the icon of its error. The name's box is stretched by its grid row to y 611.5; its own line ends at 591 and the line of the icon starts at 619, one line blank | the tool's |
| product, 1440, menu open | gap 71 | title to the first row, 56 + 1 + 14 | the tool's: it adds across a drawn line |
| product, 390 | gaps 43 and 71 | 28 + 1 + 14, and 14 + 1 + 56 | the tool's |
| product, 390, covers open | gaps 280.5 (menu) and 659 (dialog) | the group between is blank, and the cover stands there | the tool's: it does not see the cover |
| product, dialog open | contrast of the page under it, Lc 69.8 | the disabled ink on the page, 18 px | the palette's, chosen: nothing there can be used while the dialog is open. By WCAG the pair is 4.94 light, 8.93 dark |
| parts | contrast of what is disabled or under a dialog: Lc 69.8 light, 61.0 dark | the same pair | the palette's |

Two faults the check passed and the eye found, both fixed: in the CV the head "Where monados is slower" stood 24 from what is above and 24 from its own lines; in forced colours the node of the chosen run was empty, like a run not chosen.

## 11. Against a step of 4 px

See `unit.html`. Side by side, at the size of use, almost nothing: 14 looks like 16 and 28 like 32. The line adds a reason to pick, four distances instead of seven, a double at every step, and the same four words in every medium. It costs the values between 28 and 56.
