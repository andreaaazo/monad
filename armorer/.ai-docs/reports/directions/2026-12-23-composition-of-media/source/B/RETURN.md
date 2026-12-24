<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Route B: the label never comes off

## The idea in one line

**The label never comes off.** What makes it true in the form: a line runs from the violet to the gap behind the number, and grows thick along it.

## Its chain

- **Fact.** A cover in a feed, a slide forwarded and a page printed are met alone (the signed brief). A thing that travels alone, such as a specimen, keeps a label. That comparison comes from the lever I was given; I checked it on no source.
- **Reading.** A label stays on when it is tied, not when it is near. A box beside a chart can be cropped, moved or ignored; a line that ends on the measure cannot be moved without becoming false.
- **Form.** The violet node, already signed as the mark that closes a claim with a measured proof, becomes the knot. From it one hairline drops to the two measured levels and holds them like a dimension on a drawing. The claim is attached to the gap it speaks of.
- **The alternative it beat.** The pin (wide-1, number 7): one vertical line through shape and label, with the zero of the bars on it.
- **The comparison that decided.** Numbers 7 and 12 side by side at 390 px. In 7 the line only aligns. In 12 it says what the number is. On slide 3, where the controller is worse, the same line holds 9.6 and 5.3 with nothing redesigned.

## The deciding choice, with its numbers

Two parts, always in the same places.

- **The thing**: the claim, and under it the shape, at one start edge and within one width.
- **The label**: one column on the axis of the proof. Its first line is the first line of the claim; its last line, the name, stands on the floor of the shape. So the label is as tall as the claim and the shape together.
- **The order of the label**, never changed: what and against what; how many and how far; where it comes from; whose it is. No field names, no cells, no box: sentences.
- **The tie**: in the middle of the gutter, from the node down to the two levels.
- On a brand work only the last line is left: Monad, on the same axis and the same floor.

| | Cover | Slide | A4 |
| --- | --- | --- | --- |
| Margin | 56 (1 × text) | 108 (3 ×) | 48 (3 ×) |
| Width of claim and shape | 274 | 972 | 308 |
| Gutter, the tie in its middle | 112 (2 ×) | 72 (2 ×) | 32 (2 ×) |
| Axis of the label | 442 | 1152 | 388 |
| Axis as a share of the width | 0.37 | 0.60 | 0.49 |

Brand work: axis at 1229 of 2048, 0.60 as on the slide; the artwork takes the square of the height, 1152, and the label the rest. On the slide the claim also ends at 1080, the height of the piece, so the opening artwork is a square too.

Slides 2 and 3: claim, axis of the proof, shape and name have the same boxes to 0.1 px (`audit.txt`). The name is at the same place on slide 1.

## The wide sheet: what fell, and why

`wide-1`, 16 versions at 390 px. Number 12 was kept.

| # | Why it fell |
| --- | --- |
| 1 Caption | the claim comes second, and the first thing seen is a bar with no meaning |
| 2 Head | correct and ordinary: any chart with a title |
| 3 Glass slide | a side panel; the ground does the work, not the idea |
| 4 Plate | the strongest object of the sheet, but a box that glares in Brand, against "size and space over boxes" |
| 5 Title block | the office form |
| 6 Rim | the claim is broken into corners, and nothing rises |
| 7 Pin | the strongest rival: the line aligns, but says nothing |
| 8 Callouts | four lines of equal voice; the label is taken apart |
| 9 Engraved | names sit well in the bars, but the shape spans the piece, which is not my ground |
| 10 Notch | the claim loses its lines, and the block means nothing |
| 11 Corner | 12 without its line: the test that shows what the line adds |
| 13 Mirror | the claim is read after its proof |
| 14 Tag | a drawn tag: pastiche |
| 15 Thing first | large shape, but the claim stands over its lines, against ADR 0032 |
| 16 To the floor | the line reaches the floor and measures nothing |

`wide-2`, five ways to draw a pair of beds, on the win and on the loss. The vessel was kept: the timer is the outline, the controller the solid inside it, both from zero. The empty part is what was saved. It needs no legend and no second grey, and holds in both themes.

## Type, by medium

| | Text | Claim, Barlow 500 | Lines | Title, Barlow 500 |
| --- | --- | --- | --- | --- |
| Cover | 56 / 70 | 158.2 | 2 | none |
| Slide | 36 / 54 | 268.8 | 4 | 54 / 81 |
| A4 | 16 / 24 | 85.2 | 3 | 24 / 36 |
| Brand | none | none | | name at 38, Barlow 600 |

"36% less" is 3.62 em wide and "4.3 days" 3.54 em: the win and the loss have the same size, place and weight without a special case.

## Spaces, shape, node

- Unit: the text for what is across (margin, gutter), its line for what is down. Groups of the label are 1.5 lines apart; 71 px on the cover.
- Shape: outline 3 px and gap 4 px on a slide, 1 and 1.5 on A4, 4 and 7 on the cover. The names stand on the level they name.
- Node: 32, 14 and 40 px, on the baseline of the claim. The tie starts at its ring.
- The tie: 2, 1 and 3 px, about 1 px at the size of use, in the structure blue.

## The field

Many lines are pulled to one point, tied, and then part round a place that no line crosses. It is the tie of the other pieces in the owner's matter: the violet is where it is tied, and the open place is where a label can stand. The largest dark place is about 450 × 165 px at the right of the wide one.

- `fields.py` defines both; the phone has its own point, axis, folds and light, and is not a crop. Its upper third is quiet, for a clock.
- Check: hue within 3.2 of 10 degrees; near-full violet 0.79% wide and 0.71% phone, of 1%.
- Beside the owner's Open field: mine has one clear subject and stronger dark. The owner's is softer, has more second events, and its ground turns violet towards the foot, which `render()` does not do.

## Motion, described

Claim, shape and label are there from the first frame. Only the tie moves: from the node to the first level in 200 ms, then to the second in 160 ms, easing out. It runs once. With reduced motion it is simply there. Three stills are on the stylescape. The timings are a proposal; I have not seen them move.

## Voice, three samples

- "36% less water than a timer: 304 litres a bed, not 478."
- "It used less water. It also let the soil go too dry on more days."
- "One garden, one summer, sandy soil. It says nothing of other soils, nor of the harvest."

## What it gives

- The number can be checked by eye on the piece: follow the line.
- One recognisable part that is not decoration, made only of elements already signed: node, hairline, claim, lines of proof.
- A win and a loss take the same form.
- The A4 page has a figure and a voice of its own, not a slide laid on paper.

## Where it is weak

1. **The cover is full.** It holds everything at 18 px, but it is the least spacious piece, and its claim is only 2.8 times its text. It says "Controller" and never that it reads the soil.
2. **The tie needs two levels.** It suits a difference between two measures. A trend, a share or a single count needs its own way to be tied, not designed here.
3. **The axis is not at one share of the width**: 0.37, 0.60 and 0.49. The order and the relation hold, the proportion does not.
4. **The brand work and the opening are near half black, with a hard cut edge.** That is the idea, a thing and its label, but someone may want the artwork whole. The Monogram is shown at 0.92 and cropped at the sides and the top; its initials are whole.
5. **On slide 3 four pairs have no outline**, since the timer had no dry day there. The text alternative says so; the slide does not.
6. **The lower right of the slide and of the page is empty.** I left it calm; it may read as unfinished.
7. With the names covered, the family rests on the tie. Slide 1 and the brand work have no tie, and are held only by the axis and the floor.

## What it would cost as a system

- One component with four slots and three sizes: 36 lines of CSS here.
- The tie as a part of the chart: two levels, one end, one start. About 10 lines in `shape.py`.
- A rule for shapes that do not compare two levels, still to design.
- A check that the tie ends on the values of the data, and that the label ends on the floor.
- Each field is authored by hand and approved by the owner.

## Audits

`audit.txt`: 0 failures on all pages, and on slides 2 and 3 in dark. Two alarms on slide 1 and on the stylescape were false: one heading of several lines was read as several things, so it is marked `data-one`. One was right: secondary ink is too light at 12 pt, so the A4 page uses the primary.

`page.pdf` is one A4 page, tagged, with headings and a text alternative for the shape. Chromium wrote its fonts as Type 3 outlines; poppler warns of a bad glyph box, with no visible fault. It has not been printed.

## What I needed and did not have

- The Figma file: the project asks to read it first, and this task forbade it. The brand comes here from the brief, the docs and the kit.
- The signed units of space and the final data language: the spaces here are the route's own.
- A real print, and a person who has not seen the piece: every "it reads" above is mine.

## After the critique, and the choice of the user

The text above is the return of the explorer. These parts changed, and win over it:

- The tie grows thick between the two levels: that stretch is the difference. Above it, the line only leads there.
- Cover: the thing is 304 px wide and the axis of the label at 472; the names stand on the right of a slimmer pair, each on its level.
- Slide 3 and the page draw the zero line, and a pair with 0 days has a flat foot on it; the page says so.
- Brand work: the owner's artwork whole, 2048 px wide, with the name in its quiet upper left. No axis, no cut.
- The page draws both findings (the user decided): the win over three lines of proof, the loss over two, each with its shape, on one axis.
- Points 4 and 5 of "Where it is weak" no longer hold for the brand work and for slide 3; the opening slide keeps its cut.
