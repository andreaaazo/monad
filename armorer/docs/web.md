<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# A web page

How a web page takes the [colours](#colours), the [faces](#fonts) and the [text](#text) of Armorer,
its [distances and edges](#space-and-shape), and the
[measures of a result](#the-measures-of-a-result). Which style a text takes is in
[Type](type.md), which colour a thing takes in [Colour](colour.md), and what one role is for in the
[list of the roles](../tokens/generated/roles.md). Which theme and which context to take is in
[Choose the view](../README.md#choose-the-view), what moves when something changes in
[Motion](motion.md), and how a result is written in
[Write it as data](results.md#write-it-as-data).

Nothing checks these rules on your work.

From version 1.0.0 a property or a class that changes its name works under the old one too, for as long
as [What a version promises](../README.md#what-a-version-promises) says. Change it everywhere at once,
and never set one of the two to the other: the page would lose both. On a part of a page, a value set
under one name may not be read under the other.

## Colours

[`tokens/generated/armorer.css`](../tokens/generated/armorer.css) gives each colour role a
custom property: `color.text.primary` is `--color-text-primary`. A page that links the
file draws its own ground and ink, light or dark as the system prefers, even where the
browser imposes a dark theme. Two attributes change that, on `<html>` or on a section:

| Attribute | Values | Use |
| --- | --- | --- |
| `data-theme` | `light`, `dark` | The reader chose a theme. It wins over the preference of the system, and over a dark theme that the browser imposes. Keep that choice from one visit to the next. |
| `data-context` | `evidence`, `product`, `brand` | The context of use. Without it, evidence. |

- Nothing goes inside a Brand section: no theme, and no other context.
- Choose the theme of a page or of a part with `data-theme`, never with `color-scheme`. In a
  part the roles would change and the ground would not, so text in a role would disappear;
  a dark page would not print in light.
- What this page says of a colour of yours, or of a role that you set, is how the file behaves with
  one, and no leave to have one: the rule is in [Colour](colour.md).
- Set the ground and the ink of a part together, or neither. Under a ground of your own
  alone, the ink still changes with the theme.
- Your own rules win over the file, whose rules are in cascade layers. If yours are in
  layers too, name `armorer` before them, ahead of the link: `@layer armorer, app;`. A reset
  of the elements goes before `armorer`: [Text](#text). Only the `color-scheme` of the two
  attributes stays. A role that you set on `:root` does not reach a Brand section, which has its
  own, but for `--color-mark-node`, the same everywhere.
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
of the primary action. A change to these rules is in the [changelog](../CHANGELOG.md) too:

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
  outline-offset: var(--edge-focus-gap);
}

.button:disabled,
.field:disabled {
  border: var(--edge-rest) var(--edge-disabled) var(--color-border-control-disabled);
  background-color: transparent;
  color: var(--color-text-disabled);
  opacity: 1;
}

.field::placeholder {
  color: var(--color-text-placeholder);
  opacity: 1;
}

dialog:modal::backdrop {
  background-color: var(--color-surface-veil);
}

@media print {
  dialog:modal::backdrop {
    background-color: transparent;
  }
}
```

- A link takes the colour of the words around it, on a highlight too. Keep its underline:
  nothing else says that it is one.
- The ring of focus stays the one of the browser, but on `.filled`: there it has the colour of
  the fill and cannot be seen, so the rule draws one with a gap.
- A button that is held down, and a filled one under the pointer, change their colours alone here. The
  lines that tell those states, of `--edge-pressed` and of `--edge-rest`, and the one of
  `--edge-current` are in no rule yet, since Armorer has no component that draws them.
- Keep `:root` before `::selection`. Alone, `::selection` paints a section with the colours
  of the page, and in a section of the other theme the selection cannot be seen.
- The browser puts a veil of its own over the page behind a `<dialog>` that `showModal()` opens: a
  faint black, under which the words stay almost as strong as before. The rule draws it in the
  colour of the page, and they recede. A dialog opened in another way gets no veil, since the page
  behind it still answers.
- The veil takes the theme and the context of its dialog, so keep the dialog in the theme of the
  page, and out of a Brand section. From inside a dark or a Brand section it turns a light page grey,
  and from inside a light section it does so to a dark page.
- A selection cannot be seen over words already in `--color-surface-highlight`, nor on a
  filled button: they have its two colours.
- Selected text over 36 px has more contrast than the 90 a large text may have, in the Lc of
  APCA: 104.7 in light, 95.0 in dark and in Brand. It lasts as long as the selection.
- The edge of a native checkbox, radio button or range takes no colour from a rule, and a
  border or a ground on a progress bar turns it green on grey. Where the edge is too faint,
  draw your own: a range in both themes, a checkbox and a radio button in a dark one, with
  `--color-border-control`; a progress bar in both, as one open line of
  `--color-border-structure`, as thick as `--edge-rest`, under the part that is done, in
  `--color-action-primary`: nobody presses it, so it has no closed edge. That part is a ground: keep it
  in forced colours and on paper, as the next two sections say.

### In forced colours

Where the reader forces the colours of the system, the browser takes away every ground of yours, but for
the veil behind a dialog: it stays, in the ground of the system. `.highlighted`, `.bar` and `.node` are
classes of your own, and the style sheet holds none of them. After the rules that draw them, give
highlighted words the selection of the system, a bar its ink, a node its edge, and a disabled control
the grey of the system:

```css
@media screen and (forced-colors: active) {
  .button:disabled,
  .field:disabled {
    border-color: GrayText;
    color: GrayText;
  }

  .highlighted {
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
  the words around it. Their sign and their words say which state it is, as [Colour](colour.md)
  asks. A colour alone, as an edge, a dot, a bar or a line, no longer says it: put the sign and the
  words beside it, and leave a gap between two grounds that touch.
- That ink is the `--color-text-primary` of `:root`, or of Brand. A state colour that you set
  yourself prints as you set it. Give a role of yours that changes with the theme its two values
  with `light-dark()`: one set under `[data-theme="dark"]` alone prints pale.
- A PDF that a browser makes is a print too, that of a slide included: its states take the ink
  of the text. To keep their colours there, those of the light theme and of Brand, set them
  again in the document of the slides alone: after the link, inside `@layer armorer.paper` and
  `@media print`, on `:root` and `[data-context="brand"]`, with the lines of the four states that
  hold `light-dark()` in `armorer.css`. Copy them again when the changelog changes one.
- The rule of a dialog takes its veil away on paper: under one, its own too, the browser prints the
  page blank. The dialog still covers the words behind it: close it before you print.
- The margins of a Brand page print in the dark of the browser. When `<html>` itself is Brand,
  `@page { background-color: var(--color-surface-page); }` gives them its ground. Keep the
  margins: without them, the text of the second sheet starts at the edge of the paper. The date
  and the address that a browser prints there are black, and cannot be seen on it.
- Three texts miss on paper the contrast that their size asks for, in the Lc of APCA:
  - the label of the filled button of a confirmation, on `--color-action-destructive`, in
    Brand: 73.8 for 75 at 16 px. Close the confirmation before you print;
  - the hint of an empty field, in `--color-text-placeholder`: at 16 px, 69.8 for 70 in light and
    59.7 in Brand. No style takes it yet: say the same in words that are not a hint;
  - text over 36 px, in `--color-text-display`, on the white of a sheet whose ground the browser
    leaves out: 93.4, where a large text may have 90 at the most.
- The dashed edge of a disabled control has Lc 40.6 on the white of such a sheet, where 40 is its most.
  The edge of one that answers has 66.8 there, so the two stay apart.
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

## Fonts

A page takes the four families with a link of its own, to [`fonts/fonts.css`](../fonts/fonts.css):

```html
<link rel="stylesheet" href="fonts/fonts.css">
```

It gives each family its face, under the name that the tokens use, and a substitute that holds the
place until the face arrives: `Barlow fallback`, `Inter fallback`, `JetBrains Mono fallback` and
`Literata fallback` are fonts of the machine, where it has them.

- Take the folder [`fonts/`](../fonts/) whole, and name the style sheet alone: it reads the files from
  the folders beside it, and their names may change.
- Link the style sheet or bundle it, and never paste it in a page: its addresses would start from
  the page. A browser refuses all four faces from another origin, unless that one answers with the
  header `Access-Control-Allow-Origin`, and under a content policy that leaves them out of its
  `font-src`, or of its `default-src` when it has no other.
- Name a family whole, its substitute too: `font-family: "Inter", "Inter fallback", sans-serif`. In a
  page Inter is `Inter`, never `Inter Variable`.
- If you write your own `@font-face` instead, use these names, and never beside this style sheet: a
  browser would mix the two. Nor let a build write one beside it, as `next/font` and fontaine do: code
  can lose its columns.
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

## Text

[`tokens/generated/armorer.css`](../tokens/generated/armorer.css) gives each style of the text a class:
`type.body` is `.type-body`. A page that takes one links two files, this one and
[`fonts/fonts.css`](../fonts/fonts.css). With this one alone each text is drawn in another font, and
nothing tells you but the code of [Fonts](#fonts). This is a whole page, to save beside
[`fonts/`](../fonts/) and [`tokens/`](../tokens/):

```html
<!doctype html>
<html lang="en">
  <head>
    <meta charset="utf-8">
    <meta name="viewport" content="width=device-width">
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
      @media screen {
        body {
          box-sizing: border-box;
          margin-inline: auto;
          max-width: var(--page-widest);
          padding: var(--page-margin);
        }
      }
      pre { white-space: pre-wrap; }
      table { border-spacing: 0; }
      td, th { padding: var(--space-read-row) var(--space-next) var(--space-read-row) 0; }
      td.type-data, th.figures { text-align: end; }
      body,
      [data-context] {
        --claims: clamp(var(--page-names), 100% - var(--space-within) - var(--page-measure), var(--page-claims));
      }
      h1, table, pre { margin-inline-start: calc(var(--claims) + var(--space-within)); }
      .result {
        display: grid;
        grid-template-columns: var(--claims) minmax(0, var(--page-measure));
        gap: var(--space-within);
        align-content: start;
      }
      .result > *, .claim-box > * { margin: 0; }
      .claim-box { align-content: center; container-type: size; min-inline-size: var(--page-names); text-align: end; }
      .result, table { margin-block: var(--space-group); }
      .result + .result { margin-block-start: calc(var(--space-next) - var(--space-group)); }
      @media screen and (width < 56rem) {
        h1, table, pre { margin-inline-start: 0; }
        .result { grid-template-columns: minmax(0, var(--page-measure)); }
        .result > :not(.claim-box) { max-width: 28rem; }
        .claim-box { container-type: inline-size; min-inline-size: 0; text-align: start; }
      }
      @media screen and (width < 23rem) {
        tr { display: grid; padding-block: var(--space-read-row); }
        td, th { padding-block: 0; }
        td.type-data, th.figures { text-align: start; }
      }
    </style>
  </head>
  <body class="type-body">
    <h1 class="type-title">monados asks for the disk passphrase in half the time</h1>
    <div class="result type-proof">
      <div class="claim-box"><div class="type-claim-3">7.50&nbsp;s</div></div>
      <div>with monados, from the power on to the passphrase of the disk on the screen. Median of 3&nbsp;boots of a virtual machine with UEFI. GRUB is not started.</div>
    </div>
    <div class="result type-proof">
      <div class="claim-box"><div class="type-claim-3">15.20&nbsp;s</div></div>
      <div>with the NixOS default, on the same machine. Median of 3&nbsp;boots. In both, GRUB is not started: its menu would wait 2&nbsp;seconds more.</div>
    </div>
    <table>
      <tr><th class="type-label">System</th><th class="type-label figures">Passphrase after</th></tr>
      <tr><th class="type-label" scope="row">monados</th><td class="type-data">7.50&nbsp;s</td></tr>
      <tr><th class="type-label" scope="row">NixOS default</th><td class="type-data">15.20&nbsp;s</td></tr>
    </table>
    <pre><code class="type-code">task bench:boot</code></pre>
  </body>
</html>
```

- Its reset stands in a layer named before `armorer`. The classes are in a layer too, so that a rule of
  yours wins over them: `h1 { font-size: inherit }` in none would draw the title as small as the text,
  and nothing would say so. With a layer of yours beside them it is `@layer reset, armorer, app;`.
- Keep the line of the `viewport`: without it a phone draws the page wider than its screen, and small.
- `.type-body`, `.type-proof` and `.type-voice` leave no short word alone on the last line of a paragraph,
  and what has no class of its own takes that from the text around it. In Chrome a word is short under a
  third of the line. Firefox, and Safari before 26, fill each line instead, and inside a `.type-title`
  they break such a text as the title. In a `<textarea>`, and in any text that its reader is writing, the
  words already written stay on their line; a text that becomes editable in its place may change its lines
  as the writing starts and as it ends. `white-space: pre-wrap` breaks a command longer than its line.
- The classes are `.type-nameplate`, `.type-title`, `.type-heading`, `.type-claim-2`, `.type-claim-3`,
  `.type-claim-4`, `.type-voice`, `.type-proof`, `.type-body`, `.type-strong`, `.type-label`,
  `.type-data` and `.type-code`. What each is for is in the description of its style, in
  [`tokens/type.tokens.json`](../tokens/type.tokens.json).
- A class draws what a text is, and its element says it to who does not see it. Choose each by itself: an
  `<h2>` that names the page takes `.type-title`, and a title is an `<h1>` to an `<h6>` in any class. So
  a quote is a `<blockquote>`, a command a `<code>`, the name of a column a `<th>`. A class sets no
  margin: the distances are in [Space and shape](#space-and-shape).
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
- `.type-data` goes on the cells that hold figures, and not on the table: in the names of the rows,
  which take `.type-label`, it would space a hyphen as a figure.
- A `::before` has the style of its element and takes no other. Where a narrow table repeats the name of
  a column in each cell, write it in a `<span class="type-label" aria-hidden="true">` that a wide window
  hides. HTML that a program writes, as from Markdown, gets its classes from that program.
- The sizes follow the text size of the browser, that of a claim until it is as wide as its column, and a
  word longer than its line breaks. In a table and in a flex row only one in a `.type-code` does: write a
  path there as one. Give no text a height, or it is cut when its reader enlarges it.
- A page works from 320 px, in one column there, and with its text at 200%, with nothing lost. A command
  breaks on more lines, and in a table of words each cell goes under its label. A table of figures keeps
  its columns while they fit, and then folds, as the one above does under 23 rem. One to compare may be
  cut instead: [Rows and tables](space.md#rows-and-tables).
- No property holds a size, a line or a face: a text takes a style whole.

### A claim beside its proof

Which value is a claim, and which style it takes, is in
[A claim and its proof](type.md#a-claim-and-its-proof). Its class also measures the box around it,
`.claim-box` in the page above: in a narrower column the claim shrinks, and from 56 rem it shrinks beside
fewer lines too. Copy the rules of `.result` and of `.claim-box` whole:

- On a page that proves, all that is read starts on one line: the title, the proof, the table, the
  command. Only the claim stands before it, in a column, `--claims`, that takes what the proof leaves.
  The rule for that line names `h1, table, pre`: add what else you write around the pairs, as an `<h2>`
  or a `<p>`, and put none of them inside a proof.
- Names on the same page end where the claims do: give a list of names and their text the columns of
  `.result`, and not `--page-names`, which is for a page with no claim.
- A table that does not fit beside the claims, as one of six columns in a window of 1024 px, starts at
  the margin with its heading, or the page scrolls sideways. Put the two in one `<div>`, and that in a
  `<div class="wide-table">`: where they fit they stand on the line, as with no box.

  ```css
  .wide-table { display: flex; flex-wrap: wrap; column-gap: var(--space-within); margin-block: var(--space-group); }
  .wide-table::before { content: ""; flex: 0 0 var(--claims); }
  .wide-table > div { display: grid; gap: var(--space-group); justify-items: start; }
  .wide-table > div > * { margin: 0; }
  @media screen and (width < 56rem) { .wide-table::before { content: none; } }
  ```

  A window narrower than the table still scrolls sideways, as a phone does with six columns: there it
  folds or is cut, as [above](#text).
- `.claim-box` is as tall as its row, by `container-type: size`, so `.result` takes no `align-items`: the
  box would have no height, and the claim the size of the text. The row starts at the top, by
  `align-content: start`: stretched by the element around `.result`, it would be taller than the proof,
  and so would the claim. Under 56 rem, where the claim stands over its proof, `.claim-box` is `inline-size`.
  With no box a claim has the size of its number, whatever stands beside it.
- `.type-proof` stands on `.result`, since the class counts the lines of the text around the claim.
- The claim and its proof are each a `<div>` with no margin: a margin would count as lines of the proof,
  and a reader may set one on each `<p>`. A `<strong>` stands lower than its proof, and may cover it. The
  proof is one element: two paragraphs go inside its `<div>`, each in one of its own.
- `.result` is as wide as the part it stands in, and its column counts on it. Where a box takes the width
  of what it holds, the proof keeps its measure and the claims get their least, `--page-names`: give the
  pair the whole width, by `flex: 1` in a flex row and by `inline-size: 100%` in a flex column.
- From 56 rem a claim that does not shrink shares the first line and the last of its proof, whose lines
  are as wide as in a wide window. Under 56 rem, where it stands over its proof, and on paper, it has one
  size, less than three lines.
- The pair wants 53 rem of room, and with 66 the column of the claims is as wide as it gets. In a part of
  the page that has less than 53, as an article or a card, the claim stands over its proof: give that part
  the rules that the page has under 56 rem, those of `.result` and of `.claim-box` and the one of what
  starts on the line, and take `.type-claim-2`.
- To break a paragraph of yours in another way write `text-wrap-style`, and not the short `text-wrap`: on
  a claim that one lets it break on two lines.
- Count the lines again after a translation: beside more lines than its number a claim stays small, and
  nothing says so.
- For two claims compared, take a class whose column holds both values: a wider one shrinks, and is then
  smaller than the other. The column is never narrower than 20 rem, and is 33 rem wide in a window of 75:

  | Class | 33 rem | 20 rem |
  | --- | --- | --- |
  | `.type-claim-2` | `+1,234 MiB/s` | `+1,234 MiB/s` |
  | `.type-claim-3` | `+1,234 MiB/s` | `−7.66 s`, not `123 Mbit/s` |
  | `.type-claim-4` | `−7.66 s`, not `123 Mbit/s` | `−51%`, not `−7.66 s` |

- Write no value wider than `+1,234 MiB/s`, nor longer: 12 characters, with one space. Take a larger unit,
  or fewer digits.
- What shrinks a line is `text-fit`, in Chrome from 150. In a browser with none, as Firefox and Safari, a
  claim is at the most 71 px in a column of 33 rem, and 43 in one of 20. There a value wider than the one
  above may break on two lines, over the text around it.
- Where a browser has no `text-box`, as Firefox before 154 and Safari before 18.2, a claim stands lower
  than its proof, or higher.

## Space and shape

The same file gives the distances, the edges and the place of the text. `space.next` is
`--space-next`:

| Properties | What they are for |
| --- | --- |
| `--space-within-control`, `--space-within`, `--space-next`, `--space-group`, `--space-part` | The gap between two things: a quarter of a line between the parts of one control, half a line between those of one thing, a line to the next of its kind, two to another group, four to another part of the page. |
| `--space-read-row` | The space inside a row that is only read, over and under its words. One that is pressed takes `--target-least`. |
| `--page-margin`, `--page-names`, `--page-claims`, `--page-measure`, `--page-widest` | The margin of the text, the column of names where no claim stands, the most that the column of claims takes, the longest line of a text, and the widest that the page grows with its margins. |
| `--edge-rest`, `--edge-attention`, `--edge-pressed`, `--edge-current` | A line at rest, where to look now, held down, and on one side of what is current. |
| `--edge-focus-gap`, `--edge-disabled` | The gap before the ring of the focus, and the dashes of what does not answer. |
| `--mark-choice` | The box or the circle of a choice. With its word it is one target, never under `--target-least`. |
| `--target-least` | The least size, in height and in width, of what a reader clicks or touches, but for a link in a sentence. |

- A narrow window and paper have values of their own, and the properties take them by themselves. No
  context changes one.
- Which distance to take, and when to draw a line or a frame, is in [Space and shape](space.md).
- What each is for, and what it is not for, is in its description, in
  [`tokens/space.tokens.json`](../tokens/space.tokens.json), and that of `--mark-choice` in
  [`tokens/mark.tokens.json`](../tokens/mark.tokens.json).
- A page changes its form at two widths. A media query reads no custom property, so the file
  holds none for them: write the number, and `screen` before it, as the page [above](#text) does.
  With no `screen` a printed page folds, since a sheet of A4 is narrower than the first width. Under
  56 rem, `window.seam`, names and claims stand over their text, in one column. From 75 rem,
  `window.wide`, the margin grows no more, and the larger title of Product and of Brand starts.
- Never change the text size of `html`. The distances would follow it, and the width where a
  window stops being narrow would not: a media query counts the text size of the browser.
- The margin of a window is 1.125 rem up to 56 rem, and grows evenly from there to 3.5 at 75, so that a
  claim has room beside its proof from the first of the two.
- On paper the margin goes on the sheet, `@page { margin: 48px; }`, and the page has none of its
  own. With `--page-margin` inside the margin of the browser, the text has less room than its
  measure.
- The file does not hold the distances of a slide and of a cover yet: they are in
  [`tokens/medium/`](../tokens/medium/), as [Choose the view](../README.md#choose-the-view) says.

A value of your own goes on the context it is for, or on `:root` for every page. It reaches the sections
inside too, whatever their context:

```css
[data-context="product"] {
  --page-claims: 25rem;
}
```

Any other value goes inside the query of a wide window, `@media screen and (width >= 75rem)`: outside it
would win in a narrow window and on paper too, where the page has less room. The page then takes a step at
that width: a margin smaller than that of the package gets narrower there, while the window grows. The
claims take only what the proof leaves, so theirs needs no query: in one, their column would jump too.

## The measures of a result

The same file gives the measures of a chart and of a table of results. How to draw one, and the colour
of each part, is in [A measured result](results.md).

| Properties | Of |
| --- | --- |
| `--data-run-thickness`, `--data-run-gap` | a run |
| `--data-run-small-thickness`, `--data-run-small-gap` | a small run |
| `--data-scale-thickness` | zero, a grid |
| `--data-step-thickness` | the step |
| `--data-plot-height`, `--data-plot-small-height` | a drawing, a drawing in a row of a table |
| `--data-group-gap` | two groups of runs |
| `--mark-node`, `--mark-ring` | the node, its ring |

- What each is for is in its description, in
  [`tokens/data.tokens.json`](../tokens/data.tokens.json) and
  [`tokens/mark.tokens.json`](../tokens/mark.tokens.json).
- The ring is inside the node: draw it as a border, with `box-sizing: border-box`, or the node
  comes out two rings wider.
- Draw the step, the line of zero and a grid as borders. Where the reader forces the colours of the
  system, a border takes its ink and a ground is gone. A run takes the rule of `.bar` there, and the
  node that of `.node`: [In forced colours](#in-forced-colours).
- A narrow window keeps the values of a wide one. Paper has its own, and the properties take them by
  themselves. No context changes one.
- A slide and a cover have values of their own, in [`tokens/medium/`](../tokens/medium/), and the file
  does not hold them yet. Those of a slide are in [A slide with a result](slide.md#its-measures).
- No code of Armorer draws a result from its data yet: these are the measures alone.
