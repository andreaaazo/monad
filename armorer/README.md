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
| a web page, or an interface | [Colours in a web page](#colours-in-a-web-page), [Fonts in a web page](#fonts-in-a-web-page), [Text in a web page](#text-in-a-web-page), [Space and shape in a web page](#space-and-shape-in-a-web-page), and [The measures of a result in a web page](#the-measures-of-a-result-in-a-web-page) when it holds one |
| a program that reads no CSS | [A program that reads no CSS](docs/program.md) |
| a slide, a cover, a sheet of A4 | no page yet: [Foundations](#foundations) |
| any of them, in colour | [Colour](docs/colour.md), and the [list of the roles](tokens/generated/roles.md) |

What one role is for is in that list. What one distance, style or measure is for is in its
`$description`, in [`tokens/`](tokens/). Nothing checks these rules on your work.

## Foundations

- The colours are data in the Design Tokens format, 2025.10, in [`tokens/`](tokens/):
  a role such as `color.text.primary` says what a colour is for, in light, in dark, in Brand
  and, for the four states, on paper (the choice `medium`). Every change to one is in the
  [changelog](CHANGELOG.md).
- The measures of a canvas are data there too, in pixels, for a slide, a cover and a page of A4
  (the choices `slide`, `cover` and `sheet` of `medium`). `layout.*` gives its size, its margin
  and the column of the claim; `mark.*` the violet node with its ring, the ring alone, and the
  line from the claim to the levels it names. Compute the rest: the proof starts three nodes after
  the column of the claim; the node, and the line down from it, stand in the middle of that
  space; and between the two levels the line is four times as wide. In a window there are
  `mark.node` and `mark.ring` alone, and the style sheet holds no other of these. A web page whose
  text flows does not take `layout.margin` when it prints: it is the margin of a page composed
  whole.
- The measures of a drawn result are data there too, in
  [`tokens/data.tokens.json`](tokens/data.tokens.json). `data.run.*` is the line of one run and the
  space to the next, `data.run-small.*` the same where runs are many, `data.scale.thickness` the
  line of zero and those of a grid. The rest is for `wide`, `narrow` and `sheet` alone:
  `data.step.thickness`, `data.plot.height`, `data.row.height` and `data.group.gap`. A slide, a
  cover and a page of A4 composed whole take these from their composition: there the step is the
  line four times as wide.
- The space and the shape are data there too, in
  [`tokens/space.tokens.json`](tokens/space.tokens.json). `space.*` holds the distances
  between two things, counted in blank lines of the text of each medium, and the space above and
  under a row that is only read; `page.*` where the text stands in a page; `edge.*` the thickness of
  a line, which says what happens; `target.least` the least size of what answers a click or a touch;
  and `window.*` the widths at which a page changes its form. `mark.choice`, in
  [`tokens/mark.tokens.json`](tokens/mark.tokens.json), is the size of the box of a choice, and the
  one `mark.*` that is no measure of a canvas. `page.*` and `mark.choice` are for `wide`, `narrow` and
  `sheet` alone: on a slide or a cover the composition places each part, and nothing is chosen. These
  tokens say so in `media`, a member of ours that the format does not have:
  [`tokens/extensions.schema.json`](tokens/extensions.schema.json) says what it means.
- The motion of a change is data there too. `motion.arrive` says how the three lines that mark
  a change close on something new, `motion.leave` how they close the gap of something gone,
  and `motion.fade` how a veil, an edge, a mark or a fill that holds no words fades: each is a
  time, a wait and a curve. `motion.line.start.*` and `motion.line.rest.*` say where each line
  starts and where it ends, in pixels, from the edge of what changed to the far side of the
  line, the first the nearest; `motion.line.width` how wide it is, and `motion.line.clearance`
  the space it keeps from the nearest letter, icon, focus ring or edge that is not its own.
  Product and Brand move. Evidence is still: a change is a cut, and each line starts where it
  rests. Where a line starts at its rest, one that passes is not drawn, and one that stays
  fades in where it is. When the system of the reader asks for less motion, take the choice
  `reduced` of `motion`: every context then has the values of Evidence. A printed page, a
  slide and a cover never move, in any context, though the data give them these values too.
  The style sheet and the JSON file do not hold them yet.
- Barlow sets titles, Inter text and labels, Literata the passages where a person
  speaks, JetBrains Mono code, commands and identifiers. Their files are in
  [`fonts/`](fonts/), each family with its open licence beside it.
  A web page takes them as "Fonts in a web page" says.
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
  last that holds a style gives the whole of it. A style says what a text is, never how large:
  `type.body`, `type.title`, or `type.claim.3`, a measured result whose proof has three lines.
  Choose the claim by the lines of its proof, and none for a proof of one line. A slide is seen at
  two thirds of its size, on a window of 1280 px, and a cover at a third, on a phone of 390 px:
  the 36 px in the words of two inks are of that size. What the format has no member for, as the
  ink, stands beside each style, and
  [`tokens/extensions.schema.json`](tokens/extensions.schema.json) says what it means. The JSON
  file holds the styles, each whole:
  [A program that reads no CSS](docs/program.md#the-styles-of-the-text). The style sheet gives each
  a class: [Text in a web page](#text-in-a-web-page).

## Colours in a web page

[`tokens/generated/armorer.css`](tokens/generated/armorer.css) gives each colour role a
custom property: `color.text.primary` is `--color-text-primary`. A page that links the
file draws its own ground and ink, light or dark as the system prefers, even where the
browser imposes a dark theme. Two attributes change that, on `<html>` or on a section:

| Attribute | Values | Use |
| --- | --- | --- |
| `data-theme` | `light`, `dark` | The reader chose a theme. It wins over the preference of the system, and over a dark theme that the browser imposes. |
| `data-context` | `evidence`, `product`, `brand` | The context of use. Without it, evidence. |

- Nothing goes inside a Brand section: no theme, and no other context.
- Choose the theme of a page or of a part with `data-theme`, never with `color-scheme`. In a
  part the roles would change and the ground would not, so text in a role would disappear;
  a dark page would not print in light.
- Set the ground and the ink of a part together, or neither. Under a ground of your own
  alone, the ink still changes with the theme.
- Your own rules win over the file, whose rules are in cascade layers. If yours are in
  layers too, name `armorer` before them, ahead of the link: `@layer armorer, app;`. A reset
  of the elements goes before `armorer`: [Text in a web page](#text-in-a-web-page). Only
  the `color-scheme` of the two attributes stays. A role that you set on `:root` does not
  reach a Brand section, which has its own, but for `--color-mark-node`, the same everywhere.
- A variable of your own that reads a role, such as `--card: var(--color-surface-page)`,
  goes on the element that uses it. Set on `:root` it follows a theme, but a Brand section
  gets the page of the dark theme, not its own.
- A property that children inherit, such as `fill` or `accent-color`, goes on the element
  that uses it too. Set on `:root` it keeps the colour of the page in every section.
- Do not register with `@property` a role, or a variable that reads one: its colour would
  be fixed on the page, and a section with another theme would keep it.
- A script that reads a role may get the text `light-dark(…)`. To get the colour, read the
  computed `color` of an element that uses it.

### Links and native controls

They follow the theme, in the colours of the browser. In a dark theme a link, a placeholder,
the edge of a control and the text of a disabled button are too faint, and the blue is no
colour of Armorer. These rules give them the roles, where `.field` is a text field or a
`<select>` of yours, `.button` a button, a submit too, and `.filled`, beside `.button`, the one
of the primary action. A change to these rules is in the [changelog](CHANGELOG.md) too:

```css
a {
  color: inherit;
}

:root ::selection {
  background-color: var(--color-surface-highlight);
  color: var(--color-text-inverse);
}

input,
progress {
  accent-color: var(--color-action-primary);
}

.button,
.field {
  border: var(--edge-rest) solid var(--color-border-control);
  background-color: var(--color-surface-raised);
  color: var(--color-text-primary);
}

.button:active {
  border-color: var(--color-border-control-pressed);
  background-color: var(--color-surface-pressed);
}

.filled {
  background-color: var(--color-action-primary);
  color: var(--color-text-inverse);
  print-color-adjust: exact;
}

.filled:hover {
  background-color: var(--color-action-primary-hover);
}

.filled:active {
  background-color: var(--color-action-primary-pressed);
}

.filled:focus-visible {
  outline: var(--edge-attention) solid var(--color-focus-ring);
  outline-offset: var(--edge-gap);
}

.button:disabled,
.field:disabled {
  border: var(--edge-rest) var(--edge-disabled) var(--color-border-control);
  background-color: transparent;
  color: var(--color-text-disabled);
  opacity: 1;
}

.field::placeholder {
  color: var(--color-text-placeholder);
  opacity: 1;
}
```

- A link takes the colour of the words around it, on a highlight too. Keep its underline:
  nothing else says that it is one.
- The ring of focus stays the one of the browser, but on `.filled`: there it has the colour of
  the fill and cannot be seen, so the rule draws one with a gap.
- A button that is held down changes its colours alone here. The lines of `--edge-pressed` and
  `--edge-current` are in no rule yet, since Armorer has no component that draws them.
- Keep `:root` before `::selection`. Alone, `::selection` paints a section with the colours
  of the page, and in a section of the other theme the selection cannot be seen.
- A selection cannot be seen over words already in `--color-surface-highlight`, nor on a
  filled button: they have its two colours.
- Selected text over 36 px has more contrast than the 90 a large text may have, in the Lc of
  APCA: 104.7 in light, 95.0 in dark and in Brand. It lasts as long as the selection.
- The edge of a native checkbox, radio button or range takes no colour from a rule, and a
  border or a ground on a progress bar turns it green on grey. Where the edge is too faint,
  draw your own with `--color-border-control`: a range and a progress bar in both themes, a
  checkbox and a radio button in a dark one.

### In forced colours

Where the reader forces the colours of the system, the browser takes away every ground of
yours. After the rules that draw them, give highlighted words the selection of the system, a
bar its ink, a node its edge, and a disabled control the grey of the system:

```css
@media screen and (forced-colors: active) {
  .button:disabled,
  .field:disabled {
    border-color: GrayText;
    color: GrayText;
  }

  .highlight {
    background-color: Highlight;
    color: HighlightText;
  }

  .bar {
    background-color: CanvasText;
  }

  .node {
    border: var(--mark-ring) solid CanvasText;
    background-color: Highlight;
  }
}
```

Keep `screen`. A browser gives your colours back as it prints, and still says that they are
forced: without it, a bar prints black on the black of Brand.

On paper a checkbox, a radio button, a range and a progress bar keep the ground of the system,
where an accent of yours may not be seen. Leave it to the browser:

```css
@media print and (forced-colors: active) {
  input,
  progress {
    accent-color: auto;
  }
}
```

### On paper

- A dark theme prints in the colours of the light one. Brand keeps its ground.
- A browser leaves out every other ground, unless the reader asks for them, and the light words
  that stood on one print pale. What must stay, as a mark, a bar or highlighted words, takes
  `print-color-adjust: exact`, as `.filled` does.
- The four states, `--color-state-error`, `--color-state-warning`, `--color-state-success` and
  `--color-state-info`, print in the ink of the text: in grey a colour would stand out less than
  the words around it. Their sign and their words say which state it is. A colour alone, as an
  edge, a dot, a bar or a line, no longer says it: put the sign and the words beside it, and
  leave a gap between two grounds that touch.
- That ink is the `--color-text-primary` of `:root`, or of Brand. A state colour that you set
  yourself prints as you set it. Give a role of yours that changes with the theme its two values
  with `light-dark()`: one set under `[data-theme="dark"]` alone prints pale.
- A PDF that a browser makes is a print too, that of a slide included: its states take the ink
  of the text. To keep their colours there, those of the light theme and of Brand, set them
  again in the document of the slides alone: after the link, inside `@layer armorer.paper` and
  `@media print`, on `:root` and `[data-context="brand"]`, with the lines of the four states that
  hold `light-dark()` in `armorer.css`. Copy them again when the changelog changes one.
- The margins of a Brand page print in the dark of the browser. When `<html>` itself is Brand,
  `@page { background-color: var(--color-surface-page); }` gives them its ground. Keep the
  margins: without them, the text of the second sheet starts at the edge of the paper. The date
  and the address that a browser prints there are black, and cannot be seen on it.
- Three texts miss on paper the contrast that their size asks for, in the Lc of APCA:
  - the label of the filled button of a confirmation, on `--color-action-destructive-pressed`, in
    Brand: 73.8 for 75 at 16 px. Close the confirmation before you print;
  - the hint of an empty field, in `--color-text-placeholder`: at 16 px, 69.8 for 70 in light and
    59.7 in Brand. No style takes it yet: say the same in words that are not a hint;
  - text over 36 px, in `--color-text-display`, on the white of a sheet whose ground the browser
    leaves out: 93.4, where a large text may have 90 at the most.
- Print a proof of a Brand page before a print run. A large black field does not come out the
  same on every paper.

A part of the page with a ground and an ink of its own sets `color`, `--color-text-primary`, its
four states and, for a text over 36 px inside it, `--color-text-display`: on a ground of the other
scheme those of the theme cannot be read. Set the states inside `@media screen`, so that they print
in the ink of the part, but in the document of the slides for every medium, so that its PDF keeps
them. After the link, this rule keeps the ground of the part on paper, and gives the ink to each
state that has no colour of yours there. Here `.part` is that part:

```css
@layer armorer.paper {
  @media print {
    .part {
      print-color-adjust: exact;
      --color-state-error: var(--color-text-primary);
      --color-state-info: var(--color-text-primary);
      --color-state-success: var(--color-text-primary);
      --color-state-warning: var(--color-text-primary);
    }
  }
}
```

## Fonts in a web page

A page takes the four families with a link of its own, to [`fonts/fonts.css`](fonts/fonts.css):

```html
<link rel="stylesheet" href="fonts/fonts.css">
```

It gives each family its face, under the name that the tokens use, and a substitute that holds the
place until the face arrives: `Barlow fallback`, `Inter fallback`, `JetBrains Mono fallback` and
`Literata fallback` are fonts of the machine, where it has them.

- Take the folder [`fonts/`](fonts/) whole, and name the style sheet alone: it reads the files from
  the folders beside it, and their names may change.
- Link the style sheet or bundle it, and never paste it in a page: its addresses would start from
  the page. A browser refuses all four faces from another origin, unless that one answers with the
  header `Access-Control-Allow-Origin`, and under a content policy that leaves them out of its
  `font-src`, or of its `default-src` when it has no other.
- Name a family whole, its substitute too: `font-family: "Inter", "Inter fallback", sans-serif`. In a
  page Inter is `Inter`, never `Inter Variable`.
- If you write your own `@font-face` instead, use these names, and never beside this style sheet: a
  browser would mix the two.
- The style sheet holds the upright faces alone, and Barlow at weight 500 alone: of an italic, or of
  a bolder Barlow, a browser draws an imitation.
- At the sizes of a window and of a sheet a substitute is about as wide as its face, so that lines
  break about where they will when it arrives. At those of a slide or a cover the one of Inter is
  wider.

When a face does not arrive its substitute stays, and only the console of the browser says so. Worse,
a browser may draw the Inter installed on your machine: the page then looks right to you, and not to
your readers. So let each page run this, in a `<script type="module">`, or in a file of its own where
a content policy forbids a script inside the page. It waits for the four faces, and fails when one
is missing, with a `NetworkError` when its file did not arrive:

```js
const faces = ["500 1em Barlow", "1em Inter", '1em "JetBrains Mono"', "1em Literata"];
const found = await Promise.all(faces.map((face) => document.fonts.load(face)));
if (found.some((face) => face.length === 0)) throw new Error("no fonts/fonts.css");
```

What saves a page to a file, as a PDF or an image, runs this in the page first, and saves nothing
when it fails. The command line of a browser does not wait for it: it saves the page all the same,
in the substitutes.

## Text in a web page

[`tokens/generated/armorer.css`](tokens/generated/armorer.css) gives each style of the text a class:
`type.body` is `.type-body`. A page that takes one links two files, this one and
[`fonts/fonts.css`](fonts/fonts.css). With this one alone each text is drawn in another font, and
nothing tells you but the code of [Fonts in a web page](#fonts-in-a-web-page). This is a whole page,
to save beside [`fonts/`](fonts/) and [`tokens/`](tokens/):

```html
<!doctype html>
<html lang="en">
  <head>
    <meta charset="utf-8">
    <title>Boot benchmark</title>
    <style>@layer reset, armorer;</style>
    <link rel="stylesheet" href="fonts/fonts.css">
    <link rel="stylesheet" href="tokens/generated/armorer.css">
    <style>
      @layer reset {
        body, h1, h2, p, pre { margin: 0; }
        button, h1, h2, th { font: inherit; text-align: start; }
      }
      @page { margin: 48px; }
      @media screen { body { padding: var(--page-margin); } }
      p, li, dd, td { text-wrap: pretty; }
      pre { white-space: pre-wrap; }
      table { border-spacing: 0; }
      td, th { padding: var(--space-read-row) var(--space-next) var(--space-read-row) 0; }
      .result {
        display: grid;
        grid-template-columns: var(--page-names) minmax(0, var(--page-measure));
        gap: var(--space-within);
        align-items: center;
      }
      .result > :first-child { justify-self: end; }
      .result, table { margin-block: var(--space-group); }
      @media screen and (width < 56rem) {
        .result { grid-template-columns: minmax(0, var(--page-measure)); }
        .result > :first-child { justify-self: start; }
      }
    </style>
  </head>
  <body class="type-body">
    <h1 class="type-title">monados asks for the disk passphrase in half the time</h1>
    <div class="result">
      <p class="type-claim-3">7.34 s</p>
      <p class="type-proof">with monados, from the power on to the passphrase of the disk on the screen. Median of 3 boots of a virtual machine with UEFI. GRUB is not started.</p>
    </div>
    <table>
      <tr><th class="type-label">System</th><th class="type-label">Passphrase after</th></tr>
      <tr><th class="type-label" scope="row">monados</th><td class="type-data">7.34 s</td></tr>
      <tr><th class="type-label" scope="row">NixOS default</th><td class="type-data">15 s</td></tr>
    </table>
    <pre><code class="type-code">task bench:boot</code></pre>
  </body>
</html>
```

- Its reset stands in a layer named before `armorer`. The classes are in a layer too, so that a rule of
  yours wins over them: `h1 { font-size: inherit }` in none would draw the title as small as the text,
  and nothing would say so. With a layer of yours beside them it is `@layer reset, armorer, app;`.
- A claim stands beside its proof, `--space-within` apart, and in a wide window `align-items: center`
  gives the two one first line and one last.
- `text-wrap: pretty` leaves no word alone on the last line of a paragraph; Firefox ignores it. And
  `white-space: pre-wrap` breaks a command longer than its line.
- The classes are `.type-name`, `.type-title`, `.type-heading`, `.type-claim-2`, `.type-claim-3`,
  `.type-claim-4`, `.type-voice`, `.type-proof`, `.type-body`, `.type-strong`, `.type-label`,
  `.type-data` and `.type-code`. What each is for is in the description of its style, in
  [`tokens/type.tokens.json`](tokens/type.tokens.json).
- A class says what a text is, whatever its element: an `<h2>` that names the page takes
  `.type-title`. It sets no margin: the distances are in
  [Space and shape in a web page](#space-and-shape-in-a-web-page).
- Put `.type-body` on `<body>`, and each text to which the browser gives no style of its own takes it. A
  heading, the head of a table, a button, a field, `<pre>` and `<code>` have one: give each its class.
  A button and a field keep the colour of the browser too, until they take the rules of
  [Links and native controls](#links-and-native-controls). Never put a class on `<html>`, where every
  distance would grow with its size.
- Give an element one class alone: two of them make a third style, which nobody chose. A strong word
  in a command is a `.type-code` inside a `.type-strong`.
- Inside an element with another class, `.type-code` and `.type-strong` take its size, its line and
  its spacing. `.type-code` takes its weight too, and `.type-strong` its figures, so that a strong
  number stays in its column. In `<pre><code>` the class goes on the `<code>`, to which the browser
  gives a face of its own.
- The class of a text over 36 px sets its colour, `--color-text-display`. Every other takes the colour
  of the text around it, so that a label on a filled button and a strong word in a highlight stay
  legible. On a link the class goes on the element around it, since the rule for a link gives it the
  colour around. But for its colour, and for what the two classes above take, a class is whole wherever
  it stands, and upright in an `<em>` or a `<cite>` too.
- A title is larger in Product and in Brand, in a wide window. The class follows the nearest
  `data-context` above the title, so put that attribute, and `data-theme`, on the page or on a section,
  and never on the title: it would keep the size of the context around it, and its ink could be lost on
  the new ground. Where a browser has no `@scope`, as Firefox before 146 and Safari before 17.4, every
  title is of the smaller size.
- The number of a claim is the lines of its proof, and in a wide window its size is the one of that many
  lines. The class measures neither the proof nor the column yet: beside a proof of fewer lines take the
  class of those, and of two claims compared each has the class of its own. Look that the value stands
  on one line, its sign too: in its column, in a window of 320 px, and with the text at 200%. Where a
  browser has no `text-box`, as Firefox before 154 and Safari before 18.2, the row of a claim is taller
  than its proof, and the value stands lower.
- `.type-data` goes on the cells that hold figures, and not on the table: in the names of the rows,
  which take `.type-label`, it would space a hyphen as a figure.
- A `::before` has the style of its element and takes no other. Where a narrow table repeats the name of
  a column in each cell, write it in a `<span class="type-label" aria-hidden="true">` that a wide window
  hides. HTML that a program writes, as from Markdown, gets its classes from that program.
- The sizes follow the text size of the browser, and a word longer than its line breaks. In a table and
  in a flex row only one in a `.type-code` does: write a path there as one. Give no text a height, or it
  is cut when its reader enlarges it.
- No property holds a size, a line or a face: a text takes a style whole.

## Space and shape in a web page

The same file gives the distances, the edges and the place of the text. `space.next` is
`--space-next`:

| Properties | What they are for |
| --- | --- |
| `--space-within-small`, `--space-within`, `--space-next`, `--space-group`, `--space-part` | The gap between two things: a quarter of a line between the parts of one control, half a line between those of one thing, a line to the next of its kind, two to another group, four to another part of the page. |
| `--space-read-row` | The space above and under the words of a row that is only read. A row that is pressed takes `--target-least`. |
| `--page-margin`, `--page-names`, `--page-measure`, `--page-widest` | The least margin of the text, the column of names and claims, the longest line of what is read, and the widest that the page grows with its margins. |
| `--edge-rest`, `--edge-attention`, `--edge-pressed`, `--edge-current` | The thickness of a line, which says what happens: at rest, where to look now, held down, and the one that is current, on one side alone. |
| `--edge-gap`, `--edge-disabled` | The ground between an edge and the ring of the focus, and the style of the edge of what does not answer: nothing else is dashed. |
| `--mark-choice` | The width and height of the box, or of the circle, of a choice. With its word it is one target, never under `--target-least`. |
| `--target-least` | The least height and width of what answers a click or a touch, but for a link in a sentence. |

- A narrow window and paper have values of their own, and the properties take them by themselves. A
  context changes `--page-names` alone, in product.
- What each is for, and what it is not for, is in its description, in
  [`tokens/space.tokens.json`](tokens/space.tokens.json), and that of `--mark-choice` in
  [`tokens/mark.tokens.json`](tokens/mark.tokens.json).
- A page changes its form at three widths. A media query reads no custom property, so the file
  holds none for them: write the number, and `screen` before it, as in the rule below. With no
  `screen` a printed page folds, since a sheet of A4 is narrower than the first width. Under
  56 rem, `window.seam`, names and claims stand over their text, in one column. Under 23 rem,
  `window.stack`, a value stands over the next one and not beside it. From 75 rem, `window.wide`,
  the window is no longer narrow.
- Never change the text size of `html`. The distances would follow it, and the width where a
  window stops being narrow would not: a media query counts the text size of the browser.
- On paper the margin goes on the sheet, `@page { margin: 48px; }`, and the page has none of its
  own. With `--page-margin` inside the margin of the browser, the text has less room than its
  measure.
- The file does not hold the distances of a slide and of a cover yet: they are in
  [`tokens/medium/`](tokens/medium/), as [Choose the view](#choose-the-view) says.

A value of your own goes on the context it is for, inside the query of a wide window:

```css
@media screen and (width >= 75rem) {
  [data-context="product"] {
    --page-names: 25rem;
  }
}
```

Outside that query it would win in a narrow window and on paper too, where the page has less room.
With no attribute the context is evidence: there set the value on `:root`, inside the same query. A
`--page-names` on `:root` does not reach a section with a context, which has its own. Any other of
these values reaches the sections inside too, whatever their context.

## The measures of a result in a web page

The same file gives the measures of a chart and of a table of results:

| Properties | What they are for |
| --- | --- |
| `--data-run-thickness`, `--data-run-gap` | The line of one run, and the space to the next. |
| `--data-run-small-thickness`, `--data-run-small-gap` | The same where runs are many, or in a row of a table. |
| `--data-scale-thickness` | The line of zero, and those of a grid. |
| `--data-step-thickness` | The line that joins two levels where the difference holds, and the short one that stops at what the rule asks. |
| `--data-plot-height`, `--data-row-height` | From zero to the highest run, in a drawing and in a row of a table. The first grows where the words of a result do not fit. |
| `--data-group-gap` | The space between two groups of runs, with the step in its middle. |
| `--mark-node`, `--mark-ring` | The node where a result holds, its ring included, and the width of that ring. |

- What each is for is in its description, in
  [`tokens/data.tokens.json`](tokens/data.tokens.json) and
  [`tokens/mark.tokens.json`](tokens/mark.tokens.json).
- The ring is inside the node: draw it as a border, with `box-sizing: border-box`, or the node
  comes out two rings wider.
- A run takes `--color-data-series`, the step `--color-data-step`, the line of zero and a grid
  `--color-border-structure`, the node `--color-mark-node` and its ring `--color-mark-ring`.
- Draw the step, the line of zero and a grid as borders. Where the reader forces the colours of the
  system, a border takes its ink and a ground is gone. A run takes the rule of `.bar` there, and the
  node that of `.node`: [In forced colours](#in-forced-colours).
- A narrow window keeps the values of a wide one. Paper has its own, and the properties take them by
  themselves. No context changes one.
- A slide and a cover have values of their own, in [`tokens/medium/`](tokens/medium/), and the file
  does not hold them yet: [Choose the view](#choose-the-view).
- Nothing in Armorer draws a result yet: these are the measures alone.

## A result as data

[`results/result.schema.json`](results/result.schema.json) is the shape of a measured result: what
was measured, under which conditions and, by its kind, the unit, every run of each thing and the
rule that says when a difference holds. A chart, a table, a slide and a cover will take it. It is
JSON Schema, draft-07, and the description of each member says what to write there.

- A result has one `kind` of five, `things`, `outcomes`, `pairs`, `trend` or `answers`:
  - `things`: one to three things measured in the same way. The first is the one that the others
    are compared with.
  - `outcomes`: one thing, in `thing`, whose runs fall in two groups with nothing between them.
  - `pairs`: two things measured together, one run of each at a time. Each pair of runs is one
    difference, the second thing less the first, so both have as many runs, in the same order.
  - `trend`: values in the order of time or of load, on one scale from zero. Its `marks`, two at
    least, say the place of each value: whole in `full`, as "14 December", and short in `mark`, as
    "14", where an axis shows it. Its `series`, one to four, hold the values in `runs`: one for each
    mark, or null where it is missing. `claims` names the series that change from one end to the
    other, one to three of them, and says in `ends` how many values stand at each end: three at
    least, and at most half of the values of each series named. `most` says that the first one named
    changes most of all, in the unit and in percent, or in the unit alone against one that starts
    from none. Then there are two series at least, each with as many values. Where no series does
    both, leave it out. A trend that claims has a `phrase`, a `statistic` and a `rule` whose `apart`
    is true, since a change holds only where no value of one end reaches one of the other. With no
    `claims` these three do nothing. `source` cites where the values come from, when they are not of
    the study.
  - `answers`: a yes or a no for each of one to three things, with no unit and no runs. Where a
    yes is the good answer, `better` is `more`; where a no is, `less`.
- Write what was measured, never how it ended: the runs say it. No text takes a word that
  compares: more, less, fewer, better, worse, faster, fastest, slower, slowest, higher, lower,
  greater, twice, double, triple, win, wins, winner, beat, beats, lose, loses, loser, than. A
  label says "under 10 ms", not "less than 10 ms". Only `source` may, since it is a citation. A
  title has a rule of its own, below.
- A condition, the phrase, the basis and `words` take no word that counts either: half, all,
  every, most. Write "on 8 of 8 cores", not "on all cores".
- `phrase` and the three phrases of `words` take none of the words that deny, multiply or give an
  amount in a title that holds, which its rule below lists: "less time is not needed" says nothing
  of the runs. What was not there is said with "without": "in the time to start without a network".
  Write a time in the singular, as "response time", since "times" multiplies, and another word for
  one that only ends in fold, as "scaffold". Nor do they name a thing, by its name, its `short` or
  its `said`: the reading says the names, and "less time with make" would be printed where make
  took more. Where a thing is called by a common noun of the phrase, as "read", or by an article,
  as "A", write another word there, or give the thing another name. What failed stands before its
  noun, as in "failed builds", since "fails to" denies. One space stands between two words, and no
  full stop at the end, since the sentence goes on. No list sees "less time saved", which says the
  contrary: read each phrase with both its words. In `words` read `verb` and `ways` with them too,
  and with the unit: "there are faster to copy a disk" passes, and so does "No run is as short" of
  MiB.
- A word counts whole: `faster-whisper` is a name.
- The unit says what a higher value is. It is a time when it is one of these signs: ns, us, µs,
  ms, s, min, h, d. Or one of these words, alone or in the plural: nanosecond, microsecond,
  millisecond, second, minute, hour, day, week, month, year. It is a rate when it is over or per
  one of them, as `MiB/s` or `per second`. Any other unit is neither. A time per time, as
  `min per month`, counts as a rate, though a higher one is not faster: write it as a share, in %.
- `phrase`, the three phrases of `words` and the title that holds say these only of a time: time,
  wait, delay, latency, duration, seconds, minutes, hours. And these only of a rate: speed, rate,
  throughput, bandwidth, pace. The place of a value is no way out: of MiB, write "after a day", not
  "after 24 hours" or "over time".
- `title`, where the kind has one, may be left out, and so may each of its two. `unclear` is
  printed wherever no difference holds, also for want of a result or of runs, so write words that
  are true there too: "The two take the same time" is false of one that crashed. Three results have
  it alone, since they compare nothing: `things` with one thing, an outcome, and a trend with no
  `claims`. `holds` compares once, with two words in brackets, as `[faster|slower]`: the one of a
  higher value stands first, and the data chooses. In a trend they say how the last values of the
  first series claimed stand to its first ones: claim first the series that the title names, name
  no mark between the two ends, and say "most" only where `most` is true, not even in a name.
  `unclear` speaks of that series alone too, since another of those claimed may hold. Outside the
  brackets `holds` takes none of the words that compare, but than. Neither title says one of these:
  best, highest, lowest, worst. Where it compares things, before the two words name only the thing
  that is compared with the first, and of two such things the one whose difference the page claims;
  after them name only the first, and only where the other stands before them. A title may name
  none. One that names a thing elsewhere is refused where it is asked for. So is one that compares
  with a thing before them, by one of these: compared with, compared to, unlike, versus, vs. Of a
  faster cargo, "Compared with cargo, the image is built [slower|faster]" would be printed of the
  other: write "cargo builds the image [slower|faster] compared with make". Read the title with
  each of the two words: "monados saves [more|less] time" says the contrary of the runs. And let
  them part no name: of "disko default" and "disko default with LUKS2", the title "disko default is
  [slower|faster] with LUKS2" can be read of either, and no check sees it. Outside the brackets
  `holds` takes no word that denies or multiplies what the data says: no, not, never, nor, none,
  neither, nobody, nothing, nowhere, cannot, hardly, barely, scarcely, rarely, seldom, almost,
  nearly, times, thrice, fail to, fails to, failed to, stop being, stops being, stopped being,
  instead of, half, rather than. Nor a word that ends in n't, in fold, or in -times or a part past
  a hyphen, as "tenfold", "ten-times" and "two-thirds". "monados is not [slower|faster]" would be
  printed "monados is not faster" of the faster one. Nor an amount in words, which the runs may
  deny: the words of a share, below, and these: a third, one third, a quarter, one quarter, a
  fifth, one fifth, a tenth, one tenth, thirds, quarters, fifths, tenths, order of magnitude,
  orders of magnitude. An honest word of them is said as in a phrase: "response time", and another
  word for "scaffold". "Without" may say what was not there, as in "Without a network, monados
  reads a large file [faster|slower]", where "With no network" is refused: close it with a comma
  before the two words, or write it after them, and never of a thing that the result measures,
  since what is done without one is done by the other. A comma before "or" and before "and" closes
  nothing: "Without a network, or cargo," is refused too. A thing whose name holds such a word, as
  "disko without LUKS2", has another in its `said` or its `short`, and the title says that one. The
  lists are English, and closed, and a word counts whole: "monados is far from [slower|faster]"
  passes, and so do "no-longer", as "no-cache" does, an amount in other words, as "by a factor of
  ten", "much [slower|faster]", which says too much of a small difference, and "[slower|faster] in
  every run", which one run can deny. So does a thing named after another word that turns the title
  round, as in "Before cargo, the image was built [slower|faster]" or after "Next to", and one
  inside a list, as in "Without a cache, cargo, or a network", or at its end, as in "Without a
  network, a cache, or cargo". So read each title again, with its numbers in front of you, before
  you publish it. The two words are:

  | The unit | The two words |
  | --- | --- |
  | any | more and less, more and fewer, higher and lower, larger and smaller, grew and shrank |
  | a time | longer and shorter, later and sooner, later and at once, slower and faster |
  | a rate | faster and slower |

  Where `better` is `more`, they may also be better and worse; where it is `less`, worse and
  better.
- `words`, where the kind has it, holds the phrases of a slide, a sheet and a cover. Each starts
  with `{word}` and a space, since what stands before it could turn it round: the data puts its
  word there. It puts the unit in place of `{unit}`, which only `difference` may have, once, with a
  space on each side or at the end. Without it, each of the three phrases says the unit, in its own
  letters; of a unit that starts with per, `whole` alone does. A unit that is also a common word,
  as "in" for inches, needs its `{unit}`, since the word is taken for it. With `{unit}`, leave the
  unit out of `whole`: a slide would say it twice. The three compare two things, each with two runs
  at least. A cover has no room for two numbers of runs: where they differ, the result needs a
  condition, or a `when`. The words that the data chooses from are less and more or fewer and more,
  with low and high or, unless the unit is a rate, short and long. Of a rate they may also be
  slower and faster, with slow and fast. Of a share, `difference` has its `{unit}`, and none of the
  three has a % or one of these: percent, per cent, percents, percentage, pct, ％. `when` may be
  left out, and is written as a condition is.
- A bracket or a brace marks what the data fills. `holds` and the three phrases of `words` have
  their own alone; `unclear`, `phrase`, a condition, `when` and the basis have none.
- `phrase` says what was measured, as it follows the claim: "in the load" after "−25%". No sentence
  is written without it.
- No check knows whether `words`, a condition or a name says the truth. Of the results of monados,
  `whole` with both its words, the `short` of each condition and the names stand together to be
  read, in the [words of the results](results/generated/texts.md); the rest is read in
  [`results/monados.json`](results/monados.json).
- `basis` says what a run is made of, where it is not one alone: "the median of 5 builds in a row".
  A page, a slide and a sheet say it, "Each build is the median of 5 builds in a row."; a cover
  leaves it to the page that it leads to.
- End the basis, a reason in `missing` and the `long` of a condition or of `when` with no full
  stop: the sentence that they end has its own.
- Type no figure that the result does not hold: in `phrase` and in the three phrases of `words`,
  only one of the measure or of the unit; in a title, also one of a name, of a condition or of a
  mark.
- Give every run, in the order they were measured, and in a trend in the order of its marks. Where the kind is `things`, one that has none
  says why in `missing`. A series has one value at least.
- A share has the unit `%`. What it is a share of stands in `measure`.
- A number of times is no unit: times, x, ×. Nor is a word that ends in fold, or past a hyphen in
  times: of what grew from 3 times to 6 a slide would say "3 times more", and it doubled. Write the
  size in its unit, as MiB, or as a share, in %. A product takes a hyphen, as GB-seconds.
- Leave `digits` out: the decimals of the levels are computed, as many as their differences need.
  It sets them, from 0 to 4, and is refused where they hide what was measured: a value written as
  0, a difference that who subtracts the two levels does not find or finds a tenth or more away,
  one on the other side of what the `rule` asks, or two groups of an outcome that touch. A mean
  that never ends may need it, as of three runs: by themselves the levels take one decimal more
  than the runs at most, and two means that differ by less, as 10.33 and 10.30 of whole runs, are
  both 10.3. Four is the most that you can write: of runs with five decimals or more it is taken,
  even where it writes two values alike and leaving it out would not. The refusal says the fewest
  that do, first of those that give the difference that was measured: 1.45% and 1.60% are not 1%
  and 2%. Two such means can be as far apart as the rule asks in no decimals: 66.67 and 73.33 are a
  tenth apart, and give 9.99% as they are written. They are taken, and the sentence says "10% or
  more before rounding".
- The schema does not see that two things have the same name, that the two of a pair do not have as
  many runs, that a series has more or fewer values than there are marks, that a claim names a
  series that is not there or asks its ends more values than it has, that another series changes as
  much as the one said to change most, that the runs of an outcome do not fall in two groups, that
  `digits` hide what was measured, that a phrase or a title holds a figure that nobody measured,
  that a phrase leaves its unit out or names a thing, that a number has more than 40 characters,
  that a title says what is done without a thing of the result, that it names the wrong thing or
  that its verb turns its two words round, nor that a condition is false. Nor does it see two rare
  spellings: a unit that starts with a figure of another script, and a word that compares written
  with the long s of old print, ſ.
- That the marks of a trend stand in order is checked by nobody: read them.
- Its patterns are read by whole characters of Unicode. In JavaScript that is the flag `u`, which
  the JSON service of VS Code and Ajv 8 set by themselves. Ajv 6 does not, and refuses the schema.
  So does Ajv 8 with `strict: true`, which asks for a type beside each rule.
- It takes no member that it does not name for that kind, not even `$schema`: say in the settings
  of your editor which files follow it.
- Nothing in Armorer draws a result yet. The shape may still change, with its line in the
  [changelog](CHANGELOG.md).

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
5. Before sharing a library, document who reviews changes, how consumers update
   and how a renamed or retired token is replaced.
