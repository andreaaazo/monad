<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Colour

Which colour a thing takes, whatever you make. This page holds what joins several roles. What one
role is for is in the [list of the roles](../tokens/generated/roles.md): open it to choose one.
How a web page gets them is in [Colours in a web page](../README.md#colours-in-a-web-page), and
how a program does in [A program that reads no CSS](program.md).

Nothing checks these rules on your work.

## Take a role, never a colour

- **A page or a program names the role,** as `color.text.primary` or `color.action.primary`, never
  a value nor a token whose name starts with `primitive.`. A role changes with the theme, the
  context and the paper, and those do not.
- **Put a role only on the grounds it was measured on.** They are in
  [`tokens/contrast.json`](../tokens/contrast.json), each pair with its use.
- **No product has a colour, a hue or a typeface of its own.** It differs by its name and by what
  it holds.

## The colours of the brand

| Colour | Where it stands | Never |
| --- | --- | --- |
| Signal Violet | the node alone, `color.mark.node`, inside `color.mark.ring` | a text, a fill, a button, a link |
| Flux Blue | the lines of structure alone, `color.border.structure` | a text, a link, the edge of a control, `color.border.control` |
| Resonance Ember, and every step of copper and of violet | the artwork | a text, a control, a chart |

No colour of the brand means error, warning, success or information.

A glow and a gradient stay in the artwork. It starts from Void Black, keeps the violet for its
crests, and each halo close to its line. Logos, text, icons, controls, states and charts are flat.

## Words, states and focus

- **Words are in ink.** Only the word that names a state takes the colour of the state.
- **Colour, motion and sound never carry a meaning alone.** A state is told by its icon and its
  word.
- **Never take away the ring of focus:** it shows a reader who uses the keyboard where they are.

## Contrast

Contrast is measured in Lc, by APCA. A text has what the level Gold of ARC asks for its size and
its weight. The ring of focus, an icon and each part of a drawing have Lc 45 or more against what
is next to them.

Each pair in [`tokens/contrast.json`](../tokens/contrast.json) holds, at the size and the weight
that it gives. What misses at another size, or on white paper, is in
[On paper](../README.md#on-paper), and a large text while it is selected in
[Links and native controls](../README.md#links-and-native-controls).
