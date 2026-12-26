<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# A web page

How a web page takes Armorer from its style sheet. Which colour a thing takes is in [Colour](colour.md),
and what each role is for in the [list of the roles](../tokens/generated/roles.md). The distances and the edges are in the
[README](../README.md#space-and-shape-in-a-web-page).

The style sheet does what a rule here marks *(done)*. The rest is yours.

[`tokens/generated/armorer.css`](../tokens/generated/armorer.css) gives each colour role a
custom property: `color.text.primary` is `--color-text-primary`. A page that links the
file draws its own ground and ink, light or dark as the system prefers, even where the
browser imposes a dark theme. Two attributes change that, on `<html>` or on a section:

| Attribute | Values | Use |
| --- | --- | --- |
| `data-theme` | `light`, `dark` | The reader chose a theme. It wins over the preference of the system, and over a dark theme that the browser imposes. |
| `data-context` | `evidence`, `product`, `brand` | The context of use. Without it, evidence. |

## Themes and sections

- Nothing goes inside a Brand section: no theme, and no other context.
- Choose the theme of a page or of a part with `data-theme`, never with `color-scheme`. In a
  part the roles would change and the ground would not, so text in a role would disappear;
  a dark page would not print in light.
- Set the ground and the ink of a part together, or neither. Under a ground of your own
  alone, the ink still changes with the theme.
- Your own rules win over the file, whose rules are in cascade layers. If yours are in
  layers too, name `armorer` before them, ahead of the link: `@layer armorer, app;`. Only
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

## Links and native controls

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
  border: 1px solid var(--color-border-control);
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
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 2px;
}

.button:disabled,
.field:disabled {
  border: 1px dashed var(--color-border-control);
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

## In forced colours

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

## On paper

- A dark theme prints in the colours of the light one *(done)*. Brand keeps its ground *(done)*.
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

A part of the page with a ground and an ink of its own sets `color`, `--color-text-primary` and
its four states: on a ground of the other scheme those of the theme cannot be read. Set the
states inside `@media screen`, so that they print in the ink of the part, but in the document of
the slides for every medium, so that its PDF keeps them. After the link, this rule keeps the
ground of the part on paper, and gives the ink to each state that has no colour of yours there.
Here `.part` is that part:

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

## The measures of a result

The style sheet gives the measures of a chart and of a table of results:

| Properties | What they are for |
| --- | --- |
| `--data-run-thickness`, `--data-run-gap` | The line of one run, and the space to the next. |
| `--data-run-small-thickness`, `--data-run-small-gap` | The same where runs are many, or in a row of a table. |
| `--data-scale-thickness` | The line of zero, and those of a grid. |
| `--data-step-thickness` | The line that joins two levels where the difference holds, and the short one that stops at what the rule asks. |
| `--data-plot-height`, `--data-row-height` | From zero to the highest run, in a drawing and in a row of a table. The first grows where the words of a result do not fit. |
| `--data-group-gap` | The space between two groups of runs, with the step in its middle. |
| `--mark-node`, `--mark-ring` | The node where a result holds, its ring included, and the width of that ring. |

- The description of each says more, in
  [`tokens/data.tokens.json`](../tokens/data.tokens.json) and
  [`tokens/mark.tokens.json`](../tokens/mark.tokens.json).
- The ring is inside the node: draw it as a border, with `box-sizing: border-box`, or the node
  comes out two rings wider.
- How a result is drawn, and which colour each part takes, is in [A measured result](results.md).
- Draw the step, the line of zero and a grid as borders. Where the reader forces the colours of the
  system, a border takes its ink and a ground is gone. A run takes the rule of `.bar` there, and the
  node that of `.node`: [In forced colours](#in-forced-colours).
- A narrow window keeps the values of a wide one, and paper sets its own by itself. No context changes one.

## The text size and the queries

- Never change the text size of `html`. The distances would follow it, and the width where a window stops
  being narrow would not: a media query counts the text size of the browser.
- A media query on a width says `screen`: without it a printed page folds, since a sheet of A4 is narrower
  than the first width.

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

A slide drawn here takes none of these: see [Choose the view](../README.md#choose-the-view).
