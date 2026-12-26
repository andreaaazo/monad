<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# A slide with a result

A canvas of 1920 × 1080 px that proves one thing. What to claim and how to draw it is in [A measured
result](results.md), which you read first; here is where each part stands. Nothing checks the rules of
this page on your slide: they are yours.

![A slide. At the top left, "97% faster". A thin line goes from it to a violet node, and down to a thick step
between the levels of two groups of three runs. At the right, a column of words.](slide.png)

[`slide.html`](slide.html) is this slide, to copy.

## Where each part stands

1. **The claim** starts at the left margin, with the top of its letters on the top margin. No title
   stands over it. It stays in that place from slide to slide.
2. **The drawing** is under the claim, in the column of the claim, down to the bottom margin. Its scale
   is the largest that keeps every run and every word of the drawing under the claim.
3. **The two groups** are parted by one empty lane: three runs and three runs make seven lanes.
4. **The tie** is a thin line, `mark.tie`, from the claim to the node, at the foot of the claim, then
   down to the two levels. Each level reaches it with a line as thin. They are all
   `color.border.structure`. Between the two levels the tie is four times as wide: that is
   the step.
5. **The label** is one column at the right of the axis, from the top margin. It keeps this order, with
   one line of space between two parts:
   1. what against what, and the two values;
   2. how many runs, and what a line and a value are;
   3. the conditions that make it true;
   4. where the numbers come from, and their date;
   5. at the bottom margin, "Monad", and under it the name of who signs.

One subject for each slide. A slide holds the whole claim, with its conditions, or none of it. What does
not fit leaves in this order: the artwork, the drawing, how it was measured.

## Its measures

A slide takes no measure of a page whose text flows, such as `page.margin` or `data.plot.height`.

| Measure | Token | Value |
| --- | --- | --- |
| the canvas | `layout.canvas.width`, `layout.canvas.height` | 1920 px, 1080 px |
| the margin, on four sides | `layout.margin` | 84 px |
| the column of the claim and of the drawing | `layout.thing` | 1064 px |
| from that column to the label | 3 × `mark.node` | 72 px |
| from the left edge to the axis, in the middle of that space | `layout.margin` + `layout.thing` + 1.5 × `mark.node` | 1184 px |
| the node, its ring included | `mark.node`, `mark.ring` | 24 px, 3 px |
| the tie, and the step | `mark.tie`, 4 × `mark.tie` | 2 px, 8 px |
| a run, and its gap | `data.run.thickness`, `data.run.gap` | 12 px, 4 px |
| between two parts of the label | `space.next` | 56 px |

| Text | Style | Size |
| --- | --- | --- |
| the claim, by the lines of the first part of the label | `type.claim.2`, `type.claim.3`, `type.claim.4` | 117 px, 197 px, 277 px |
| the label | `type.proof` | 36 px |
| a value on the drawing, at weight 600 | `type.data` | 36 px |
| a name on the drawing, and the words of zero | `type.data` | 36 px |
| "Monad" | `type.heading` | 48 px |

The claim keeps its word, "97% faster", when both fit its column at that size. When they do not, the word
goes to the label: "97%", then "faster to upload".

The style sheet does not hold these values yet: write them from this table. The colours it has.
