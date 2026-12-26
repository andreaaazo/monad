<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# A program that reads no CSS

[`tokens/generated/armorer.views.json`](../tokens/generated/armorer.views.json) gives the roles
of colour to a program, as an application or a script. Its `views` are a list. Each view is one
choice of theme, context and medium, the `input`, and holds every role for it in `tokens`. The
error on a dark page of a product, in a wide window, is `color.state.error` in the view whose
`input` is `{"context": "product", "medium": "wide", "theme": "dark"}`, `#EABFB9`.

Find a view by its whole `input`, never by its place in the list. Two views that are equal today
may differ tomorrow. Which one to take is in [Choose the view](../README.md#choose-the-view).

Nothing checks what your program does with them.

| Member of a colour | What it holds |
| --- | --- |
| `components` | The exact colour, in OKLCH: lightness, chroma, and hue in degrees. |
| `hex` | The same colour in sRGB, rounded to 8 bits a channel, for a program that does not take OKLCH, such as one in Qt. |

- On a screen, where the reader forces the colours of the system, take those, and none of the
  views: for a slide shown there too. On a sheet, and for a slide or a cover that a program
  writes to a file, take those of the views.
- In Brand a toolkit draws its own controls in their dark form.
- What [On paper](../README.md#on-paper) says of the sign and the words of a state, and of the
  ground and the proof of a Brand page, holds here too.
- What each role is for is in the [list of the roles](../tokens/generated/roles.md), and not in
  the views. Some are for one size or weight of text alone. What joins several is in
  [Colour](colour.md).
- The file holds the colours alone, today. The rest of what a token can be is in
  [`tokens/`](../tokens/).
- The shape of the file is in
  [`tokens/armorer.views.schema.json`](../tokens/armorer.views.schema.json). It may still
  change, with its line in the [changelog](../CHANGELOG.md).
