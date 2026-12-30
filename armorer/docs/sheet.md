<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# A sheet with two results

One page of A4, to hand out or to print, with a title and two results of one subject. How to say each is in
[A measured result](results.md), and what a result shares with a slide is in
[A slide with a result](slide.md): read them first. A page of text that is printed is another thing:
[On paper](web.md#on-paper).

Nothing checks these rules on your work.

![A sheet of A4 with a title. Under it "97% faster", with a violet node, its drawing and its words; under
that "Not clear", with no node, its drawing and its words, and at the foot "Monad".](sheet.png)

## Where it differs from a slide

1. **A title names the subject,** on the top margin. Each result stands four lines under what is above it.
2. **"Not clear" has the size of a win,** since [the two claims have one](type.md#a-claim-and-its-proof).
3. **The node is on the first result that holds,** and on no other. The second one that holds has its step
   and its tie, with no line from the claim.
4. **The label has two headings,** "How it was measured" and "The conditions". Each result has its own.
5. **Each result ends its label with its study and its day,** "Boot benchmark, 14 December 2026". Two
   results of one study and one day say them once, under the last. The address is said once, there too, and
   "Monad" with who signs is on the bottom margin. Where they have no room, the last result takes the height
   that it needs from the one before.
6. **A name stands alone,** with no lowest and no highest: the column has no room for them. Its other
   [places](slide.md#where-each-part-stands) are those of a slide, at most 34 px from the level.
7. **The words at zero can be shorter,** "0 fragments", where a row stands beside them.

A sheet is always light. Each drawing has a scale of its own, as large as leaves 44 px from the claim to
the highest word, and 38 px from the claim to the highest run.

## Its measures

| Measure | Token | Value |
| --- | --- | --- |
| width and height | `layout.canvas.width`, `layout.canvas.height` | 794 px, 1123 px |
| the margin | `layout.margin` | 50 px |
| the column of the claims | `layout.thing` | 296 px |
| where the label starts | `layout.margin` + `layout.thing` + 3 × `mark.node` | 382 px |
| the middle of the tie | `layout.margin` + `layout.thing` + 1.5 × `mark.node` | 364 px |
| the node, its ring | `mark.node`, `mark.ring` | 12 px, 2 px |
| the tie, the step | `mark.tie`, 4 × `mark.tie` | 1 px, 4 px |
| a run, its gap | `data.run.thickness`, `data.run.gap` | 5.333 px, 1.778 px |
| over each result | `space.part` | 100 px |

| Text | Style | Size |
| --- | --- | --- |
| the title | `type.title` | 27 px |
| the claims | `type.claim.2` | 52 px |
| the label | `type.proof` | 16 px |
| a heading, and "Monad" | `type.heading` | 21 px |
| a name, a value at weight 600, the words at zero | `type.data` | 16 px |

## Copy it

[`docs/sheet.html`](sheet.html) is this sheet. Change what [the slide](slide.md#put-your-result-in) names, and:

- **Each result is a `section`** with its own `--lanes`, `--height-of-one` and `--white-before`.
- **To move height from one result to the other,** set `--finding` on both: 402 px each, and always 804 px
  together.
- **A second result that holds** takes the `step`, copied from the first and given its two levels. Where the
  first does not hold, move the `lead` and the `node` to the second too.
- **With two studies, or two days,** end the label of the first with a `p` of its own: its study and its
  day, in an `a` that opens its page. Each study has [a commit of its own](slide.md#put-your-result-in).
- **Print it with no margin.** Its PDF is one page. With backgrounds it keeps its grey ground, and without
  them the paper stays white and the drawing is whole.
