<!-- SPDX-FileCopyrightText: 2026 Andrea Zorzi -->
<!-- SPDX-License-Identifier: AGPL-3.0-or-later -->

# Route B: near or far, and nothing between

## Idea

**Near or far, and nothing between.**

- Fact: who checks a claim asks one thing of each piece on the page: does it go with this, or not?
- Reading: a question with two answers needs two distances. A third one is a "maybe" that the reader has to measure.
- Form: three answers are drawn. One thing holds together; what goes with it stands near; everything else stands far, six times as much. Between near and far there is nothing. Where far has no room, or would say something false, one drawn line stands for it.

Reference: `kit/refs/cp-composition.png`, where about 22 to 31 px part the things of a group and 257 part two groups, with no box.

## The set

| Medium | Near | Far |
| --- | --- | --- |
| Window, 320 to 1440 | 16 px (1rem) | 96 px (6rem) |
| A4 | 12 px | 72 px |
| Slide, at 1920 | 32 px | 192 px |
| Cover, at 1200 | 52 px | 312 px |

- **One thing: no gap, or 8 px where something drawn has to pass.** No gap: a heading and its text, a name and its lines in the list, a title and its author. 8 px, the space of a letter: a radio, a tick or an icon before its word, and whatever takes the ring of the focus, that is a field with its name and its error, or a button under a line. The ring reaches 4 px, and 4 stay free. The white between two paragraphs (26.5 px in Inter, 38.8 in Literata) is of this kind too: it belongs to the type, as the line height does.
- **Near: it goes with this.** A claim and its lines, two options, two fields of one form, two runs of one list, the edge of a phone.
- **Far: it does not.** Two claims, two settings, two texts, a title and the list under it, the edge of a wide window.
- Near is 16 because two targets of 44 px that touch, each with a line of 28 px, leave 16 px between their words. It is also twice the 8 that a ring needs inside a field, so two fields still part. Far has a floor of 77.6 px, twice the widest white a text can hold; 96 was chosen by eye on `wide-1.html`, where 48 still reads as one block and 192 as two posters.
- Far is a floor. Two columns that share a row take far from the taller one, so the shorter one leaves more.
- Three nested levels fit: thing, group (near), page (far). The start of a part is a fourth thing to say: one drawn line says it, inside the far.

## The outer margin

- A window from 1104 px up: far, 96 px. Under it: near, 16 px.
- Slide: 96 px on the left, the right and the top, 129 at the foot. It is no distance of the set but the edge of the instrument, as the 48 px of A4: 5% of the width, for a projector that crops. No standard was read for the 5%: check it before it is signed.
- Cover: near, 52 px. The header of a page sits at the top edge, over the far that opens the page.

## Lines of alignment

| Page | Lines | Where |
| --- | --- | --- |
| Evidence, 1440 | 2, and one inside the list of versions | 96, 655; 191 |
| Brand, 1440 | 3 | 96, 436, 661 |
| Product, 1440 | 5 | 96, 124, 230, 856, 884 |
| A4 | 2 | 48, 412 |
| Slide | 3 | 96, 490, 1162 |
| Cover | 2 | 52, 533 |
| Phone | 1; 2 in Product | 16; 44 |

The tool counts 7 in Product and 5 on the slide: the second and third button of one row (1060, 1251), and the command and the date after the name (232, 588), start where the words before them end. The commit of a run follows its date and is a sixth start to the eye.

## A claim and its lines

The claim closes its lines. It stands after them, as tall as they are, and near the longest one. The width of the lines is chosen so that their uneven edge stays within 16 to 35 px of the claim. In a window too narrow for both, the claim stands over its lines, near. On A4 the results are rows of a table: the claim starts on the second line of alignment, up to 124.5 px from its words, and a drawn line holds each row together.

How the claim wins the first glance, although small text stands on its left:

- Nothing else shares its row. The title is over it and the opening under it, each a far away.
- The figure starts near the middle of the window (655 of 1440), with nothing after it.
- Blurred by 22 px, the page keeps the two figures as its darkest masses: 27.6 points under the ground, against 16.5 for the next one.

One stream: title, two claims, opening, what was measured, what this does not say, in the order of the document.

## Corner

**A button is round, a box is square.** Nothing between.

- Round, half its height (22 px): it is pressed as one thing, from anywhere, and holds nothing to align with. The words start where the curve ends. A radio is a button.
- Square: it holds something, words, a mark, a form, and what it holds lines up with its edges. A field, a tick, the menu, the dialog.
- Source: what each thing does. The names agree: radio button; text box, check box, dialog box.

## Edge

- 1 px in `--color-border-control`: it answers, to a press or to typing.
- 2 px in the same colour: it covers. 2 px in the colour of an error: it is refused.
- Dashed: it is disabled.
- Ring of 2 px with a gap of 2 px: it has the focus. The ring goes around the whole thing that answers. Where neighbours touch, as in the list and the menu, it is drawn inside the row, 2 px from its edge.
- No edge anywhere else but the lines that stand for a far. The ground of a hovered row shows only where a press would land. In forced colours, where a ground is lost, a hovered entry of the menu takes an edge of 1 px.

## What covers

It has an edge of 2 px and brings its own near: a band of page 16 px wide around it. The band starts where the words of the page start, so it covers whole words and leaves their marks in view: a column of radios with a box over their names says that something is under it. A run that the band would cut through a line of text loses all its words and keeps its mark (a few lines of script in `product.html`).

A dialog has three signs more, and all three hold in forced colours:

- The page fades: a veil of its own ground at 72%, and `GrayText` in forced colours.
- The page has no first action and no ring while the dialog is open. One "Add the run" is full.
- It opens over the list it adds to, just above its button, at 1440 and at 390. Where there is no room above, it goes to the foot of the window and covers the button.

The menu opens over its button. No shadow.

## When a view is full

The gaps never shrink. In order: the page grows down in one stream; a tool, whose list and settings are used together, takes a second column; something is joined, cut or moved to another view; a drawn line stands for a far.

## What the unit adds against a step of 4 px

As a unit, nothing: 16 and 96 stand on that step. What the route adds is what it leaves out, 24, 32 and 48. A gap answers yes or no, and a check can say which gap is wrong. `unit.html` says so on the page.

## What fell

`wide-1.html`, two claims:

1. The signed page: 28 px between the claims, 44 to their lines, so the claims go together.
2. Near 8: a line of text runs into the 7.
3. Kept for its two distances; its place at the right edge fell.
4. Near 40: the text is one column, the figures another.
5. Far 48: right by the rule of twice, still one block.
6. Far 192: two posters, and the comparison is lost.
7. Claims at the left, lines aligned: the hole after 15 s is a third distance.
8. Claims at the left, lines right after: the lines start in two places.
9. Claims that end on the right edge: the lines of 15 s move away from the others.
10. Side by side: seven lines, and the claim is no longer as tall.
11. One pair at each side: place says too much of what is one comparison.
12. Pairs on one left line: kept, with the title over them, or the page starts on fine print.
13. Pairs at the foot: the best poster, with the proof last. Its form is used on the slide.
14. A line for a far: kept for paper and tables.
15. A box each: against the brief, only to compare.

`wide-2.html`, the page and its parts: one stream from the middle (1), two streams (2: kept at first, then fallen, since the opening stood level with 15 s and margins of 16 px looked like a fault), two streams with far margins (3), dates at the end of the row (5), far between runs (6), a heading near its text (8) or beside it (9), a line (11) or near (12) between settings, 2 px corners for all (14), all round (15), a menu with an edge alone (16), a dialog with a band of 96 px (18), the cover with title over claim (20) or parted by a line (21), a dialog over whole runs on a page at full strength (23). Kept after the critique: one stream with far margins (22), the dialog over a list whose marks stay (24). Each says why under its picture.

## What `out/check.txt` still says

No contrast, target, width or overflow fails. Evidence, the slide, the cover and `parts.html` have no failure.

- **The artwork is not seen by the tool.** Brand: 752 px at 1440 and 496 at 390 between Performance and monados, where the artwork stands, near under the claim and far over the works.
- **A drawn line between two nears.** A4: 25 px is 12 + 1 + 12. 30 is the same gap seen from the words: they share the baseline of a figure of 24 px, whose capitals rise 5.2 px higher, and near is taken from the figure.
- **Two columns that share a row.** A4: 84 is 72 and the 12 px by which the statement is shorter than the name.
- **Runs under the dialog.** Product at 390 with the dialog open, at 200% of the text (672 px) and with the spacing of the reader (302 px): the tool reads as a hole in the list the runs whose words the dialog hides. With the dialog closed the same list passes both.
- The words behind the veil are measured at full strength: the tool does not see the veil. They are faint on purpose, since nothing there answers while the dialog is open.

The tool does not check `unit.html`, `stylescape.html` and the two wide sheets.

## Risks

- Two distances leave no way to say "a little less related". A page that needs it must be written again, or take a line.
- Pages grow longer: Evidence at 1440 is one stream of 2796 px.
- At 1440 the right third of Evidence is empty. It is what lets the figures win; a window with more to say has to fill it.
- The small text of a claim is still on its left: the claim wins by mass, not by order.
- The marks left in view work where a list has marks. What covers plain text needs its own look.
- The distance from a claim to its lines depends on where the lines break: new words ask for a new look at the width.

## Motion, described and not built

Nothing travels between near and far: what covers appears in place with its band, and a list that opens pushes what follows without passing through a middle distance.

## Voice

"A default is rarely wrong everywhere."
