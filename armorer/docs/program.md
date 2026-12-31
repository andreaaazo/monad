<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# A program that reads no CSS

[`tokens/generated/armorer.views.json`](../tokens/generated/armorer.views.json) gives the roles
of colour and the styles of the text to a program, as an application or a script. Its `views` are a
list. Each view is one choice of theme, context and medium, the `input`, and holds every role and
every style for it in `tokens`. The error on a dark page of a product, in a wide window, is
`color.state.error` in the view whose `input` is
`{"context": "product", "medium": "wide", "theme": "dark"}`, `#EABFB9`.

Find a view by its whole `input`, never by its place in the list. Two views that are equal today
may differ tomorrow. Which one to take is in [Choose the view](../README.md#choose-the-view).

Nothing checks what your program does with them.

| Member of a colour | What it holds |
| --- | --- |
| `components` | The exact colour, in OKLCH: lightness, chroma, and hue in degrees. |
| `hex` | The same colour in sRGB, rounded to 8 bits a channel, for a program that does not take OKLCH, such as one in Qt. |
| `alpha` | How much of what is behind it the colour covers, over 0 and under 1, mixed in sRGB. Only a colour that lets something through has it, and neither `components` nor `hex` says it: a program that leaves it out hides what is behind. |

- On a screen, where the reader forces the colours of the system, take those, and none of the
  views: for a slide shown there too. On a sheet, and for a slide or a cover that a program
  writes to a file, take those of the views.
- In Brand a toolkit draws its own controls in their dark form.
- What [On paper](web.md#on-paper) says of the sign and the words of a state, and of the
  ground and the proof of a Brand page, holds here too.
- What each role is for is in the [list of the roles](../tokens/generated/roles.md), and not in
  the views. Some are for one size or weight of text alone. What joins several is in
  [Colour](colour.md).
- The file holds the colours and the [styles of the text](#the-styles-of-the-text) alone, today. The
  rest of what a token can be is in [`tokens/`](../tokens/). There some
  names end in `$root`: [Colour](colour.md) says which.
- From version 1.0.0, when a name changes, the old one stays in each view until the next major
  version, and holds the same.
  `deprecated`, beside `views`, says what to take in its place: without it, they hold no old name.
- The shape of the file is in
  [`tokens/armorer.views.schema.json`](../tokens/armorer.views.schema.json). When it may change is in
  [What a version promises](../README.md#what-a-version-promises).

## The styles of the text

Each view holds the styles of the text beside the colours: `type.body` is the running text of the
medium in its `input`. Every view holds the same styles, and those of a cover one more. A style is
whole: take every member of it, and nothing from another view.

| Member | What a program does |
| --- | --- |
| `ink` | Looks it up in the `tokens` of the same view: it is the name of a colour there. |
| `fontFamily` | Loads the first, the family inside a file of [`fonts/`](../fonts/), from the upright file of its weight: Barlow has one for each weight, and the styles take [`fonts/barlow/Barlow-Medium.woff2`](../fonts/barlow/Barlow-Medium.woff2), a file whose name may change. Looks at the font that is drawn, not at the one it asked for: Qt puts another in the place of a missing face, and with another file of Barlow it reports 500 all the same. `Inter Variable` is for a program that loads the files: a page takes `Inter`, the name in [`fonts/fonts.css`](../fonts/fonts.css). The second is the kind of the face, not a font. |
| `fontSize` | Takes a `px` as CSS counts it, the `dp` of Android and the `pt` of iOS, never as one of the display: on a display of scale 2, 16 px take 32 of its pixels. On a slide and on a cover it is one of the canvas, on a sheet 1/96 of an inch. Takes a `rem` as 16 px, enlarged as the system of the reader enlarges a text of that size, by the cases under this table: never as the size of the font of the system, often 12 or 15 px, which draws all of it too small. A face with an axis `opsz` takes there the size in px, as a browser does. |
| `fontWeight` | Sets it on the axis `wght` too, where the face has one: Qt 6.10 draws the regular weight of a file it has loaded, and says nothing. |
| `lineHeight` | Multiplies it by the size of the letters, and sets that height as fixed: a proportional one, as in Qt, counts from the line of the font, and a line of 28 px becomes one of 34. Then puts the letters in it. The line they stand on is, from the top of that height, at the ascent of the font plus half of what the height has over the ascent and the descent together, below 0 where it has less, both from the table `hhea` of the font: at 125.2 px of the 140 of `type.nameplate` in a wide window. A toolkit puts it elsewhere, so look where: QML at the ascent, 138 px, and `QTextDocument` at four fifths of the height, 112. |
| `letterSpacing` | Adds it after each letter, below 0 too. It keeps its share of the size, and is never enlarged by itself: the -1.96 px of `type.claim.3` in a wide window, on letters of 98 px, are -2.4 px where those letters are drawn at 120. |
| `figures` | `tabular` is the feature `tnum` of the font, `proportional` is `pnum`. Without it, sets neither. |
| `ligatures` | `none` turns off the features `liga` and `calt`: JetBrains Mono joins its signs with `calt`. Without it, leaves them on, but for `liga` where `letterSpacing` is not 0: there a browser joins no letters, and Qt and Pango do the same by themselves. |
| `trim` | `cap alphabetic` measures the text from the top of the capitals of its first line to the line that the letters of its last one stand on. Without it, by its lines. |
| `wrap` | `balance` breaks the text in as many lines as without it, in the narrowest width that keeps them. `pretty` does not end a text on a short word alone, where the line before can give it another and no line is added; Chrome takes as short a word under a third of the line. A program that cannot fills each line. Neither is for a text that its reader is writing: there a word already written would change line. Without it, fills each line. |

- A reader may ask the system for a larger text, and a `rem` follows it. For the 1.125 `rem` of
  `type.body` in a window:
  - where the system has one number for every text, multiply by it: at 1.5 the size is 27 px, and at
    1.25 it is 22.5, never rounded;
  - where it has none, or the program cannot ask it, the size is 18 px;
  - where it enlarges each size in its own way, as Android from 14, iOS and Windows do, give it 18
    and draw the size that it gives back: at its scale of 2, Android gives 30 for 18 and 100 for
    100;
  - where the toolkit has already enlarged the whole window, as Qt does under X11 by its
    `devicePixelRatio`, the size is 18 px, and a window is wide from 1200 of its pixels: the wish of
    the reader counts once.
- That number, in GTK 3, is `gtk-xft-dpi` over 98304, and 1 where it is -1. Qt 6.10 has no member
  for it: on GNOME ask the system, for `text-scaling-factor` of `org.gnome.desktop.interface`. What
  is said here of Android, iOS and Windows is read in their documents: nothing was tried on them,
  nor in GTK 4, on KDE and on macOS.
- A canvas is 1920 by 1080 px for a slide, 1200 by 630 for a cover and 794 by 1123 for a page of A4
  composed whole: `layout.canvas.width` and `layout.canvas.height` in
  [`tokens/medium/`](../tokens/medium/), which this file does not hold.
- Some programs read no WOFF2: Pango, with which GTK draws a text, skips such a file, draws another
  face and says nothing. Unpack it to TTF first; the names inside stay the same.
- A narrow view holds one size for every claim, 58 px, for a claim that stands over its proof. In a
  window of 56 rem or more a claim stands beside its proof: there take the whole style of the claim from
  the wide view, and that one alone.
- There the column of the claims, and of the names on the same page, is what `space.within` and
  `page.measure` leave between the margins, never less than `page.names` nor more than `page.claims`.
- Between 56 rem and 75 `page.margin` goes evenly from its narrow value to its wide one: these
  lengths are in [`tokens/`](../tokens/), which this file does not hold.
- Which style a text takes, how large a claim may be, and the other inks of a label and of a strong
  word are in [Type](type.md).
- What moves in a window when something changes, and with which values, is in [Motion](motion.md).
- What stands where, how far apart, and with which edge, is in [Space and shape](space.md).
