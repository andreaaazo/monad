<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Colour

Which colour a thing takes, whatever you make. This page holds what joins several roles. **What one role is
for, and where it stands, is in the [list of the roles](../tokens/generated/roles.md):** open it to choose one. How a web page
gets them is in [A web page](web.md), and how a program does in [A program](program.md).

Nothing checks these rules on your work: they are yours. Armorer's own roles already keep them.

## Take a role, never a colour

- **Name the role,** such as `color.text.primary` or `color.action.primary`. A role changes with the theme, the context and the paper;
  a value, and a name that starts with `primitive.`, do not.
- **A role stands only on the grounds it was measured on.** They are in
  [`contrast.json`](../tokens/contrast.json), each pair with its use.
- **No product has a colour of its own.** It differs by what it holds and by its name.

## The colours of the brand

| Colour | Where you meet it | Never |
| --- | --- | --- |
| Signal Violet | the node alone, `color.mark.node` | a text, a fill, a button, a link, a state, the ring `color.focus.ring` |
| Flux Blue | the lines of structure alone, `color.border.structure` | a text, a link, a state, the edge of a control, `color.border.control` |
| Resonance Ember, and every step of copper and of violet | the artwork of a brand moment | a text, a control, a chart |

A glow and a gradient stay in the artwork. It starts from Void Black, keeps the violet for its crests and
each halo near its line. Logos, text, icons, controls, states and charts are flat.

## Words, actions and states

- **Words are in ink,** a link too: its underline says what it is. Only the word that names a state takes
  the colour of the state.
- **A state is told by its icon and its word,** and never by its colour alone. The same holds for a motion
  and for a sound.
- **A state has no ground of its own.** Equal series take a hue only beside their marker and their name.
- **Never take away the ring of focus:** it shows a reader who uses the keyboard where they are.

## Contrast

Contrast is measured in Lc, by APCA. A text has what ARC Gold asks for its size and its weight; the ring of
focus, an icon and each part of a drawing have Lc 45 or more against what is next to them. The pairs of
`contrast.json` already do.
