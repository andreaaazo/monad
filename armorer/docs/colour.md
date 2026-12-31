<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Colour

Which colour a thing takes, whatever you make. This page holds what joins several roles. What one
role is for is in the [list of the roles](../tokens/generated/roles.md): open it to choose one.
How a web page gets them is in [A web page](web.md), and
how a program does in [A program that reads no CSS](program.md).

Nothing checks these rules on your work.

## Take a role, never a colour

- **A page or a program names the role,** as `color.text.primary` or `color.action.primary`, never
  a value nor a token whose name starts with `primitive.`. A role changes with the theme, the
  context and the paper, and those do not.
- **Put a role only on the grounds it was measured on.** They are in
  [`tokens/contrast.json`](../tokens/contrast.json), each pair with its use. There the names of
  `color.action.primary`, `color.border.control` and `color.data.series` end in `$root`, since other
  roles stand under each: they are the same roles.
- **No product has a colour, a hue or a typeface of its own.** It differs by its name and by what
  it holds.

## The colours of the brand

| Colour | Where it stands | Never |
| --- | --- | --- |
| Signal Violet | the node alone, `color.mark.node`, inside `color.mark.ring` | a text, a fill, a button, a link |
| Flux Blue | the lines that part, and the few others that its role names, `color.border.structure` | a text, a link, the edge of a control, `color.border.control` |
| Resonance Ember, and every step of copper and of violet | the artwork | a text, a control, a chart |

No colour of the brand means error, warning, success or information.

A glow and a gradient stay in the artwork. It starts from Void Black, keeps the violet for its
crests, and each halo close to its line. Logos, text, icons, controls, states and charts are flat.

## Words, states and focus

- **Words are in ink.** Only the word that names a state takes the colour of the state.
- **Colour, motion and sound never carry a meaning alone.** A state is told by its icon and its
  word.
- **Never take away the ring of focus:** it shows a reader who uses the keyboard where they are.

## Lines and edges

- **A line that parts takes `color.border.structure`, and an edge `color.border.control`** when the
  thing can be pressed or typed in. Once it does not answer, its edge is dashed, `edge.disabled`, and
  takes `color.border.control.disabled`, dimmer than any edge that answers. A menu, a dialog or a window
  in front has `color.border.layer.front`, and so has the window under its menu; a window behind has the
  grey of a control. The inner side of that ink always meets the ground of the page; the outer one can
  cross a filled button or a highlight, of the same ink, and is not seen there.
- **The colour of a line never says alone that a thing can be pressed.** Close its edge on its four
  sides, or give it a mark, an underline or a sign beside its word. A line that parts stays open, but
  for the frame of a cover and the outer lines of a dialog.

## Contrast

Contrast is measured in Lc, by APCA. A text has what the level Gold of ARC asks for its size and
its weight. The ring of focus, an icon, a line, an edge and each part of a drawing have Lc 45 or
more against what is next to them. **Only `color.border.control.disabled` may have less on both its
sides,** from Lc 30 to Lc 40: it is seen, and stays behind `color.border.control`.

**Another line or edge may have less on one side alone,** where something that stands on it, or that it
crosses, touches it. It has the whole 45 against the ground it is drawn on, and the ring of focus has it on
each side. Three that have less: the edge of a layer in front, down to 0 where it crosses a filled button
or a highlight; the line that a run of a chart stands on, 24 in light and 0 in dark and in Brand; and the
line of a progress bar, under the part that is done, 38.3 in light and 42.9 in dark and in Brand.

Behind a dialog the words have Lc 30 at the most, on purpose, those in `color.text.primary` too: nothing
there can be used until the dialog closes. `color.surface.veil` does it, with no pair: its contrast is
that of what it covers.

Each pair in [`tokens/contrast.json`](../tokens/contrast.json) holds, at the size and the weight
that it gives. What misses at another size, or on white paper, is in
[On paper](web.md#on-paper), and a large text while it is selected in
[Links and native controls](web.md#links-and-native-controls).
