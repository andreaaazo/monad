<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Armorer

Armorer is the design system for Monad. It connects the personal brand, technical
publications and software through shared decisions about colour, type, layout and
interaction.

The first reference is the existing identity in *Personal Brand → Main* in Figma.
The colours of Armorer, the styles of its text, its distances and edges, the measures of its
slides, covers and A4 pages, those of a drawn result, and the motion of a change are design
tokens, in [`tokens/`](tokens/). A style sheet of the colours, the styles of the text, the
distances, the edges and the measures of a drawn result, a JSON file of the colours and of the
styles of the text, and a list of the roles of colour, are generated from them. The shape of a
measured result, which a chart will draw, is in [`results/`](results/). There is no published
package and no component library yet.

## Design characteristics

The direction in Main is **Controlled Performance**. In the artwork, lines gather
to form the monogram. In a technical document, the reader needs to find the result,
its units and the conditions that produced it. Each context gives emphasis a
different job.

| Context | What draws attention | What to check |
| --- | --- | --- |
| Brand | A single signal in a field of lines | The monogram remains legible when motion stops. Light effects stay in the artwork. |
| Evidence | A result and the comparison that gives it meaning | The reader can find the method, sample size and limitations without decoding colour. |
| Product | The current task and the next available action | Keyboard focus, selection and errors remain distinct when shown together. |

These are contexts of use. Light and dark are separate appearance choices. The
default appearance for Product is open.

## Use it

### Choose the view

A view is one choice of theme, context and medium. Every colour, size and distance follows it.

| Choice | What to take |
| --- | --- |
| `theme` | Take the choice of the reader, then the preference of the system, then light. On a sheet, always light. For a slide or a cover that a program writes to a file, as a PDF or an image, the choice of who makes it, then light; one shown on a screen has a reader. |
| `context` | Take evidence, unless the work is a product or carries the brand. |
| `medium` | A slide takes slide and a cover takes cover, their PDF too, in a window of any width. A page that is printed or a page of A4, its PDF too, takes sheet. For the rest take wide, unless the window is under 75 rem, which is 1200 px as CSS counts them, enlarged as the browser or the system of the reader enlarges a text of 16 px: 1800 where it draws that text at 24. Then take narrow. |

Brand is dark in both themes.

A slide or a cover drawn in a web page is still a slide or a cover. The style sheet cannot know it:
it gives the text, the distances and the measures of a window, and to a PDF those of A4. Take their
own from [`tokens/medium/`](tokens/medium/).

### Open the page of what you make

| You make | Read |
| --- | --- |
| a web page, or an interface | [A web page](docs/web.md) |
| a program that reads no CSS | [A program that reads no CSS](docs/program.md) |
| a slide with a result | [A slide with a result](docs/slide.md) |
| a cover | [A cover](docs/cover.md) |
| a sheet of A4 with two results | [A sheet with two results](docs/sheet.md) |
| a slide with no result | no page yet: [Foundations](#foundations) |
| any of them, with a measured result | [A measured result](docs/results.md) |
| a web page or a program, where something changes | [Motion](docs/motion.md) |
| any of them, to place its parts and draw their edges | [Space and shape](docs/space.md) |
| any of them, with text | [Type](docs/type.md) |
| any of them, in colour | [Colour](docs/colour.md), and the [list of the roles](tokens/generated/roles.md) |

Where a browser draws or prints a slide, a cover or a sheet, read [On paper](docs/web.md#on-paper) and
[Fonts](docs/web.md#fonts) too.

What one role is for is in that list. What one distance, style or measure is for is in its
`$description`, in [`tokens/`](tokens/). Nothing checks these rules on your work.

## What a version promises

From 1.0.0, a name in this list changes only with a major version, and the old one works until the
major version after it. The changelog says, under "Deprecated", what to take in its place.

A name is taken away, or given another meaning, only with a major version too. A new token or class, or
another value in a style of the text, comes with a minor version; any other value of a token may change
with a patch.

- The names of the tokens, except `primitive.*`, and of the members in their `$extensions`.
- In the style sheet: the properties, the classes, `data-theme` and `data-context`, and the layers
  `armorer` and `armorer.paper`.
- What a claim asks of the box around it: a `container-type`, and `.type-proof`.
- The shape of the views and of a result, as their schemas give it.
- The families that `fonts/fonts.css` defines.
- The choices `theme`, `context`, `medium` and `motion`, and their values.
- The addresses `tokens/generated/armorer.css`, `tokens/generated/armorer.views.json`,
  `tokens/armorer.views.schema.json`, `tokens/armorer.resolver.json`, `tokens/extensions.schema.json`,
  `results/result.schema.json` and `fonts/fonts.css`.

A layer cannot have two names, and `color.surface.page`, `color.text.primary` and
`color.text.display` cannot either: these change only with a break that the changelog explains.
So do `ink`, `figures`, `ligatures`, `trim` and `wrap` in the views, if the Design Tokens format gives
one of these names another meaning.

In the files of the tokens an old name gives the value alone. What a token has in `$extensions`, as the
ink of a style, is at the new name.

Everything else may change in any version: `primitive.*`; the sets of the resolver, and how the token
files are cut; the layers `armorer.theme` and `armorer.context`; `tokens/contrast.json`,
`tokens/constraints.json` and `tokens/rules/`; `results/monados.json` with its schema, and
`results/generated/`; the list of the roles; the names of the font files; `cmd/` and `internal/`; the
pages of `docs/`, their headings, and the classes of the code to copy.

## Foundations

- The colours are data in the Design Tokens format, 2025.10, in [`tokens/`](tokens/):
  a role such as `color.text.primary` says what a colour is for, in light, in dark, in Brand
  and, for the four states, on paper (the choice `medium`). Every change to one is in the
  [changelog](CHANGELOG.md).
- The measures of a canvas are data there too, in pixels, for a slide, a cover and a page of A4
  (the choices `slide`, `cover` and `sheet` of `medium`): `layout.*`, `mark.node`, `mark.ring` and
  `mark.tie`. Compute the rest as [A slide with a result](docs/slide.md#its-measures) does; a cover
  and a page of A4 do it with their own values. In a window there are `mark.node` and `mark.ring` alone,
  and the style sheet holds no other of these. A web page whose text flows does not take `layout.margin`
  when it prints: it is the margin of a page composed whole.
- The measures of a drawn result are data there too, in
  [`tokens/data.tokens.json`](tokens/data.tokens.json). Each medium has `data.run.*`,
  `data.run-small.*` and `data.scale.thickness`. The rest is for `wide`, `narrow` and `sheet` alone:
  `data.step.thickness`, `data.plot.height`, `data.plot-small.height` and `data.group.gap`. A slide, a
  cover and a page of A4 composed whole take these from their composition.
- The space and the shape are data there too, in
  [`tokens/space.tokens.json`](tokens/space.tokens.json). `space.*` holds the distances, `page.*`
  where the text stands in a page, `edge.*` the lines and the edges, `target.least` the least size of
  what one clicks or touches, and `window.*` the widths at which a page changes its form. How to use
  them is in [Space and shape](docs/space.md). `mark.choice`, in
  [`tokens/mark.tokens.json`](tokens/mark.tokens.json), is the size of the box of a choice.
  `page.*` and `mark.choice` are for `wide`, `narrow` and `sheet` alone: on a slide or a cover the
  composition places each part, and nothing is chosen. These tokens say so in `media`, a member of ours
  that the format does not have: [`tokens/extensions.schema.json`](tokens/extensions.schema.json) says
  what it means.
- The motion of a change is data there too, in [`tokens/motion/`](tokens/motion/): how three thin
  lines mark, in a window alone, what came or went. When they do, and what a reader sees who asks for
  less motion, is in [Motion](docs/motion.md). The style sheet and the JSON file do not hold it yet.
- The faces are those of four open families: Barlow, Inter, Literata and JetBrains Mono. Their files are
  in [`fonts/`](fonts/), each family with its licence beside it. Which one speaks when is in
  [Type](docs/type.md), and how a web page takes them in [Fonts](docs/web.md#fonts).
- A program that finds a font by the name it is installed with leaves out the names that end in
  `fallback`, which [`fonts/fonts.css`](fonts/fonts.css) alone defines, and asks for Inter as
  `Inter Variable`, the name inside its files: the JSON file does both by itself. One that loads a
  font by the name of its file finds them all in [`fonts/fonts.json`](fonts/fonts.json), each by its
  path at its origin, whose last part is its name here; the four that the styles take are in
  `fonts/fonts.css`, written as addresses. The names of the files may change, and each change is a
  line of the [changelog](CHANGELOG.md).
- The styles of the text are data there too.
  [`tokens/type.tokens.json`](tokens/type.tokens.json) holds each for a wide window. What
  `context` and `medium` change, its size above all, is in
  [`tokens/context/`](tokens/context/) and [`tokens/medium/`](tokens/medium/), and
  [`tokens/armorer.resolver.json`](tokens/armorer.resolver.json) says which files make a view: the
  last that holds a style gives the whole of it. What the format has no member for, as the ink,
  stands beside each style, and
  [`tokens/extensions.schema.json`](tokens/extensions.schema.json) says what it means. Which one a
  text takes is in [Type](docs/type.md). The JSON file holds the styles, each whole:
  [A program that reads no CSS](docs/program.md#the-styles-of-the-text). The style sheet gives each
  a class: [Text](docs/web.md#text).

## Proposed first trial

Use the [monados boot benchmark](../monados/docs/benchmarks/boot.md) for all three
examples. Keep the result tied to its source. The measurement ends when the disk
passphrase prompt appears in a virtual machine. Calling it the time to a usable
desktop would change the claim.

1. **Brand** — Make a cover for the benchmark. Give the artwork one focal point.
2. **Evidence** — Set the two medians side by side with units, the sample count,
   the virtual machine setup and the excluded boot menu delay.
3. **Product** — Add a control for choosing a run. Show keyboard focus on one
   option while another is selected. Show what happens when a run cannot load.

Compare the same content in light and dark working windows before choosing a
default. Ask a reader to identify the faster run, say what was measured and
select another run with the keyboard. Record where they hesitate or misread the
result.

## What comes next

1. Confirm the first audience, platform, use case and accessibility criteria.
2. Compare the examples at their intended sizes. Agree on the spacing, neutral
   surfaces, interaction states and allowed colour pairs together.
3. Check the state coverage of the colour tokens in a test.
4. Build the first control from the approved roles. Test keyboard interaction,
   accessible names and states, then compare the renders with the examples.
5. Before sharing a library, document who reviews changes and how consumers update.
