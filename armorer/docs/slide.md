<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# A slide with a result

A canvas that proves one thing. What to claim and how to draw it is in
[A measured result](results.md): read it first. This page says where each part stands.

Nothing checks these rules on your work.

![A slide. At the top left, "97% faster" in large letters. A thin line goes from it to a violet node, and
from there down to a thick line between the levels of two groups of three runs. At the right, a column of
words.](slide.png)

## What it holds

- **One subject.** A slide holds the whole claim or none of it: the finding, what it is compared with,
  the unit, how many runs, and the conditions that limit it.
- **A slide on a method keeps a title,** and one that decides has
  [its decision as the claim](type.md#a-claim-and-its-proof).
- **On an opening the artwork takes the column of the claim,** and goes dark before the title.
- **Monad signs each work,** and a deck or a sheet adds the name of its author.
- **What does not fit leaves in this order:** the artwork, the name of the study, the drawing, how it was
  measured, which leaves its date and its address. Where the conditions alone are too long, shorten
  them, or the result has no slide.

## Where each part stands

1. **The claim** starts at the left margin, with the top of its letters on the top margin. It is one
   line, no wider than its column. What has no room there opens the label, first the word and then the
   unit before it: "208 Mbit/s", and then "faster to"; "208", and then "Mbit/s faster to".
2. **The drawing** is under the claim, as wide as its column, and its line of zero stands on the bottom
   margin. Its scale is the largest that leaves a blank line between the claim and the highest word, over
   the white that a word keeps around it: 99 px, from the foot of the claim to the top of the word, and at
   least 86 px to the top of the highest run.
3. **The two groups of runs** are parted by one empty lane: three runs and three runs make seven lanes.
   The value of a group and its name stand with their level, at the first of these places where both can.
   There neither is more than 76 px from the level, reaches the line of zero, or is nearer to the line of
   the other level that passes there:
   1. the value over the level, in the lane of the first run that reaches it, and over the highest run
      that it meets; the name under the level, at the start of the runs, with the lowest and the
      highest: "NixOS default, 90 to 154", or "all 151" where they read alike;
   2. the same, with the name under a run that is in its way there: one that would touch the name, or take
      the white that the value has over its own run;
   3. both in one row, the name after its value, "2 monados", over the level and over the highest run that
      the row meets;
   4. the same row under the level and under the lowest run that it meets. With two levels close together
      the value of the lower one has no other place.

   A row with no room at its right ends with the drawing. With a row, no name has its lowest and its
   highest, and the words at zero stand at the end of their line that is free. Where any of these words has
   no place, the drawing leaves.
4. **The tie** is a thin line. It goes from the claim to the node, at the foot of the claim, and down to
   the two levels compared. A line as thin joins each level to it, and all of them take
   `color.border.structure`. Between the two levels the tie is the step, four times as wide, so the thin
   line from the node ends at the higher one, whichever thing it is of. "Not clear" has no node, no line
   to it and no step: its tie starts where the node would be, and ends at the lower level.
5. **The label** is one column at the right of the tie, from the top margin to the bottom one. It keeps
   this order:
   1. what is compared with what, and the two values;
   2. how many runs, and what a line and a value are;
   3. the conditions;
   4. at the foot, over "Monad", where the numbers come from: their date, their study, and its address on a
      line of its own;
   5. "Monad", and under it, on the bottom margin, the name of who signs.

From slide to slide the claim, the node and "Monad" stay where they are.

## Its measures

The style sheet does not hold these values yet, so write them in your page. A slide takes no measure
of a page whose text flows, as `page.margin` or `data.plot.height`.

| Measure | Token | Value |
| --- | --- | --- |
| the canvas, its width and its height | `layout.canvas.width`, `layout.canvas.height` | 1920 px, 1080 px |
| the margin, on the four sides | `layout.margin` | 84 px |
| the column of the claim and of the drawing | `layout.thing` | 1064 px |
| from that column to the label | 3 × `mark.node` | 72 px |
| from the left edge to the middle of the node and of the tie | `layout.margin` + `layout.thing` + 1.5 × `mark.node` | 1184 px |
| the node with its ring, and the ring | `mark.node`, `mark.ring` | 24 px, 3 px |
| the tie, and the step | `mark.tie`, 4 × `mark.tie` | 2 px, 8 px |
| a run, and the space to the next | `data.run.thickness`, `data.run.gap` | 12 px, 4 px |

| Text | Style | Size |
| --- | --- | --- |
| the claim, by the lines of the first part of the label: two, three, four | `type.claim.2`, `type.claim.3`, `type.claim.4` | 117 px, 197 px, 277 px |
| the label | `type.proof` | 36 px |
| "Monad" | `type.heading` | 48 px |
| a name, and the words at zero | `type.data` | 36 px |
| a value, at weight 600 | `type.data` | 36 px |

## Put your result in

[`docs/slide.html`](slide.html) is this slide, to copy. In the copy:

- **Send its two links to the package,** to [`fonts/fonts.css`](../fonts/fonts.css) and to
  [`tokens/generated/armorer.css`](../tokens/generated/armorer.css). With a wrong address the drawing is
  gone, the letters are others, and nothing says so.
- **Give each part its place:** `--value` is what it measures, `--at` its lane, from 0. The step takes
  the two levels, one as `--value` and one as `--to`, in either order. The line from the node, in the
  claim, takes the higher one. The 7 in `--lane` is how many lanes there are. A word that a run is in
  the way of takes the `--value` of that run.
- **For "Not clear",** take away the `lead`, the `node` and the `step`, and give the `fall` the lower level.
- **Set the scale:** `--height-of-one` is how many pixels one unit takes.
- **For a name that follows its value,** put the span of the name in the span of the value, after the
  number, and give the value the `--value` of the highest run under the row. For the same row under the
  level, put the span of the value in the span of the name, before the name, and give the name the
  `--value` of the lowest run over the row. A row that ends with the drawing has `right: 0` and
  `left: auto`. In the second group near zero, give the words at zero an `--at` of 0 too.
- **Give the address twice:** in the words, short enough for one line, and whole in the link, which a PDF
  opens. The link is of a commit where the page has your numbers, whole or rounded, `/blob/<commit>/`, and of
  no branch: there the next runs change them.
- **Set `--white-before-9`,** the white that the first letter of the claim has at its left, or the letter
  stands off the margin. It changes with the letter and with the size.
- **Write what the drawing says** in its `aria-label` too, for who does not see it.
- **A PDF of it is one page,** as large as the canvas, by its `@page`. Show that one: a window smaller than
  the canvas cuts the page. What saves it to a PDF or to an image waits for the faces:
  [Fonts](web.md#fonts). The four states print in another ink: [On paper](web.md#on-paper).
