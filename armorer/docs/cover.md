<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# A cover

The image that stands for a page where its link is shared. Two kinds: one says what the page measured,
the other is artwork alone. How to say a result is in [A measured result](results.md), and what a cover
shares with a slide is in [A slide with a result](slide.md): read them first.

Nothing checks these rules on your work.

![A cover, dark. At the top left, "97%" in large letters, tied by a thin line to a violet node. Under it
two groups of three runs, with their values, 151 and 298. At the right, a column of words.](cover.png)

## Which one a page takes

- **Proof or artwork, never both.** A cover with a result has no artwork.
- **The cover of a page with a result shows it:** the value, what it is compared with, the conditions and,
  where they have room, how many runs.
- **A cover of artwork is the artwork whole,** with "Monad" in its quiet part. A wallpaper for a phone has
  no name.
- **The initials stay inside the lines of the artwork.** On a desktop its upper left stays clear on the main
  display, and the second display has no mark.

## A cover with a result

It has the parts of a slide, but for these:

1. **The claim is the number and its sign,** "97%" or "208". Its word opens the label. A claim wider than
   its column, as "86,776", has no cover.
2. **"Not clear" is one row,** smaller than a win, in `type.claim.unclear`. It may pass over the tie, which
   then starts 32 px under it.
3. **The values stand in the drawing with no name.** The label names both things, in the order of its
   sentence, and each by its own name: "NixOS", never "NixOS default". A value of the first group starts
   with its runs, and one of the second ends with them. It stands over its level or under it, where it
   comes nearer: 10 px clear of each run that it meets, at most 118 px from its level, and never closer to
   the other line. Where it stands over the words at zero with less than 41 px between them, take the
   other side, if it is allowed.
4. **The words at zero say the order of the runs,** "0, lowest first": the label has no room for it. Where
   that has no free place they are "0", and with none for it either the result has no cover.
5. **The label has four rows at most,** then the address, then "Monad" on the bottom margin. First what is
   compared, with the two values. Then what those rows left out, "Per second" or "First read", how many
   runs, and the conditions. What has no room leaves in this order: "Median of", the number of runs.
   **That number then stands one row over the words at zero,** "10 runs", 10 px clear of what is drawn, on
   the side where both have room, first the right and then the left. With room on neither, it leaves the
   cover.
   **A condition never leaves.** Shorten it, or the result has no cover: use its slide.
6. **The address is short enough for one row.** An image opens nothing, so give the whole one,
   [of a commit](slide.md#put-your-result-in), in the link that shows the cover.

A cover is always dark, in the context Brand. It is drawn as large as leaves 84 px between its claim and
its highest word, and 64 px between its claim and its highest run.

## Its measures

| Measure | Token | Value |
| --- | --- | --- |
| width and height | `layout.canvas.width`, `layout.canvas.height` | 1200 px, 630 px |
| the margin | `layout.margin` | 56 px |
| the column of the claim | `layout.claim` | 366 px |
| where the label starts | `layout.margin` + `layout.claim` + 3 × `mark.node` | 530 px |
| the middle of the tie | `layout.margin` + `layout.claim` + 1.5 × `mark.node` | 476 px |
| the node, its ring | `mark.node`, `mark.ring` | 36 px, 4 px |
| the tie, the step | `mark.tie`, 4 × `mark.tie` | 3 px, 12 px |
| a run, its gap | `data.run.thickness`, `data.run.gap` | 18 px, 6 px |
| the same, from nine lanes on | `data.run-small.thickness`, `data.run-small.gap` | 8 px, 3 px |

| Text | Style | Size |
| --- | --- | --- |
| the claim, whatever the lines of its label | `type.claim.2` | 158 px |
| "Not clear" | `type.claim.unclear` | 112 px |
| the label | `type.proof` | 56 px |
| "Monad" | `type.heading` | 56 px |
| a value, at weight 600, and the words at zero | `type.data` | 56 px |

## Copy it

[`docs/cover.html`](cover.html) is this cover. Change what [the slide](slide.md#put-your-result-in) names,
and:

- **Choose the place of a value by its class:** `over` its level, with the `--value` of the highest run that
  it meets, or `under` it, with that of the lowest. It starts at its `--at`. With `end` too it ends before
  its `--at`, so give it the lane after its last run.
- **For "Not clear",** give the claim 112 px and -1.12 px between its letters, and start the `fall` at
  `calc(100% + 32px)`.
- **For the number of runs over the words at zero,** put it in a copy of the `unit`, with a
  `margin-bottom` of 93 px. At the left both take an `--at` of 0.
- **Save it as an image** of 1200 × 630, and look at it as
  [a phone shows it](type.md#a-size-as-it-is-seen). An image has no words: where you put it, give it those
  of the `aria-label` and of the label, for who does not see it.
