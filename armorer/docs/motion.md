<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Motion

What moves when something changes, in the window of a web page or of a program. Each time and each
distance says its use in its description, in [`tokens/motion/`](../tokens/motion/): here stands what
joins several.

**Nothing moves on a cover, on a slide or on a sheet,** in any context, and on a screen too. The tokens
give them times and starts all the same: take none.

Nothing checks these rules on your work.

## What moves

- **What moves is what changed, and once.** There is no spinner, no shimmer and no pulse. Nothing loops,
  flashes or blinks, but for the caret of a text field, and nothing enters because the page scrolls.
- **Three thin lines travel, and no word does.** What arrives is whole and in its place from the first
  instant, and what leaves is gone at once. The lines only show where.
- **A wait is said in words,** with how much is done, as "38 of 120 files", or else with the time passed.
- **A chart takes its new data at once,** and never moves from one state to the next.
- **The field of lines, the artwork of the brand, stays in Brand,** and never under words that are read, on
  a cover too. Its many lines, so close, may seem to move when they are still.

## When the lines come

In Product and in Brand. What Evidence shows is in [Who sees them move](#who-sees-them-move).

| What happens | What the reader sees |
| --- | --- |
| a row is added, a result or a message comes | three upright lines, as tall as it is, close on its left edge and are gone |
| an answer opens under its question | the same, and the lines stay beside it |
| a dialog opens | two lines close round its own edge and stay, in place of a shadow |
| something is removed, or an answer closes | three level lines, as wide as the list or the text it was in, close the gap from the empty space under it and are gone |
| the pointer passes, a control is pressed, the focus moves, a key is typed | no line |
| a menu, a tooltip or a tab opens, a dialog closes | no line |
| a list takes another order or a filter, the page or the theme changes | no line |
| several things change together | no line, and the words say how many |
| a text comes a bit at a time | no line until it has ended |
| something changes out of the window | no line, and the words say where |

- **One change at a time has its lines,** and a new act ends those of the one before.
- **An act of the reader is answered in the next frame,** and never waits for a motion to end.
- **An error has its lines on its message,** never on the field that is wrong.

## How they close

- **First the page settles, its focus and its scroll,** and then the lines are measured and drawn: measured
  before, they fall across another row.
- **Take a whole transition by its name,** `motion.arrive`, `motion.leave` or `motion.fade`, and never a
  time of your own. So nothing lasts over 300 ms, nor over 200 with less motion.
- **A line that passes takes `color.mark.change`, and one that stays `color.border.structure`,** but for
  the edge of a dialog.
- **The first line round a dialog is its own edge,** in `color.border.layer.front` and as thick as
  `edge.attention`. It is there from the first instant, and neither travels nor fades. The other two close
  outside it, to `motion.line.rest.2` and `motion.line.rest.3`. Between the lines is `color.surface.page`,
  and nothing darkens it: [a rule for a web page](web.md#links-and-native-controls) draws the veil behind a
  `<dialog>` in that colour, in place of the black of a browser.
- **Draw the lines as borders, never as grounds:** a ground is lost under forced colours.
- **With little room they start nearer, or are not drawn.** `motion.line.start` and `motion.line.rest.3`
  say when, and `motion.line.clearance` what they keep away from.

## Who sees them move

Product and Brand move, and Evidence is still. **Who asks the system for less motion sees every context
as still as Evidence:**

- What is new is there, what is gone is not, and no line passes: the words alone say what changed and
  where.
- The lines that stay fade in where they rest, by `motion.fade`: each `motion.line.start` is then the
  same as its `motion.line.rest`. The edge of a dialog is there at once.

What you build:

- **Follow the setting of the system,** in a web page `prefers-reduced-motion`, and add no switch of your
  own. In a program on Linux it is `reduced-motion` of `org.freedesktop.appearance`, from the settings
  portal: 1 asks for less, and any other value, or none, for nothing. In the tokens it is the choice
  `reduced` of `motion`.
- **Choose one column of [the values](#the-values) by that setting and by the context,** and the setting
  wins. From there on ask only where a line starts. Where it starts at its rest, one that passes is not
  drawn, and one that stays fades in. Anywhere else both travel.
- **When the setting changes while something moves,** go to its last frame at once.

## What the words say

- **What a motion says is in the words too,** and reaches a screen reader once: an answer that opens by its
  state, a dialog by its name, and the rest as a status message.
- **The words say where a row came or went,** as "Boot, between Audio and Disks, is no longer in this
  list". The place is a link: it brings the row beside it into the window, with the focus. The first
  row is "before Disks", and the last "after Memory".
- **A change out of the window is said where the reader is,** and not where it happened.

## The values

Write them in your page or in your program: neither the style sheet nor the JSON file holds them yet.
When both do, this table goes.

| Token | Still: Evidence, and less motion | Moving: Product and Brand |
| --- | --- | --- |
| `motion.arrive`, `motion.leave`, `motion.fade` | 0 ms, 0 ms, 100 ms | 240 ms, 160 ms, 100 ms |
| `motion.line.start.1`, `motion.line.start.2`, `motion.line.start.3` | 1 px, 4 px, 10 px | 8 px, 17 px, 28 px |
| `motion.line.rest.1`, `motion.line.rest.2`, `motion.line.rest.3` | 1 px, 4 px, 10 px | 1 px, 4 px, 10 px |
| `motion.line.thickness`, `motion.line.clearance` | 1 px, 4 px | 1 px, 4 px |

Each time has the curve cubic-bezier(0.2, 0.7, 0.2, 1), as CSS writes it, and no wait. A program takes a
`px` as in [The styles of the text](program.md#the-styles-of-the-text).
