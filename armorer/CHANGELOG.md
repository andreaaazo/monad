<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Changelog

Every change to a name, a value or a meaning of the tokens of Armorer, to the shape of the
files that a product reads or writes, to the name of a font file in `fonts/`, and to the code
that `docs/web.md`, `docs/slide.html`, `docs/cover.html` and `docs/sheet.html` give a product to copy.
The format is [Keep a Changelog 1.1.0](https://keepachangelog.com/en/1.1.0/). No version is
released yet.

## [Unreleased]

### Added

- The colour roles, in `tokens/`, each with a value in light and in dark:
  - surfaces: `color.surface.page`, `color.surface.raised`, `color.surface.pressed`,
    `color.surface.highlight`, `color.surface.veil`;
  - text: `color.text.primary`, `color.text.secondary`, `color.text.display`,
    `color.text.inverse`, `color.text.disabled`, `color.text.placeholder`;
  - borders: `color.border.structure`, `color.border.control`, `color.border.control.disabled`,
    `color.border.control.hover`, `color.border.control.pressed`, `color.border.layer.front`;
  - marks: `color.mark.change`, `color.mark.node`, `color.mark.ring`;
  - focus: `color.focus.ring`;
  - actions: `color.action.primary`, `color.action.primary.hover`,
    `color.action.primary.pressed`, `color.action.destructive`;
  - states: `color.state.error`, `color.state.warning`, `color.state.success`,
    `color.state.info`;
  - data: `color.data.series`, `color.data.series.1`, `color.data.series.2`,
    `color.data.series.3`, `color.data.series.4`, `color.data.step`.
- The choice `theme`: `light` or `dark`. With none made, light.
- The choice `context`: `evidence`, `product` or `brand`. With none made, evidence. Brand takes
  the values of dark, with the page and the ring of the node on Void Black.
- The choice `medium`: `wide`, a window of 75 rem or more; `narrow`, a window under 75 rem;
  `sheet`, a page of A4 or a web page that is printed; `slide`, a canvas of 1920 by 1080 pixels;
  `cover`, one of 1200 by 630, both in a window of any width. With none made, wide. On a sheet
  the four states take the ink of the text, `color.text.primary`; a narrow window, a slide and a
  cover have the colours of a wide one. The style sheet has no attribute for this choice: as a
  page prints or is saved as a PDF, a slide too, it takes the sheet by itself.
- The choice `motion`: `full`, or `reduced` for a reader who asks the system for less motion. With
  none made, full. In reduced every context takes the still motion of evidence.
- The measures of a canvas, in pixels, with one value on a slide, one on a cover and one on a
  sheet. In a window there are `mark.node` and `mark.ring` alone. The views hold none of them yet,
  and the style sheet the node and its ring alone:
  - the canvas: `layout.canvas.width`, `layout.canvas.height`, `layout.margin`, `layout.claim`;
  - what is drawn on it: `mark.node`, `mark.ring`, `mark.tie`.
- The space and the shape:
  - the distances between two things, in every medium: `space.within-control`, `space.within`,
    `space.next`, `space.group`, `space.part`;
  - the space above and under a row that is only read, in every medium: `space.read-row`;
  - where the text stands and the size of the box of a choice, for `wide`, `narrow` and `sheet`
    alone: `page.margin`, `page.names`, `page.claims`, `page.measure`, `page.widest`, `mark.choice`;
  - `page.margin` grows evenly from `window.seam`, where it has the value of a narrow window, to
    `window.wide`: the style sheet does it by itself;
  - the edges: `edge.rest`, `edge.attention`, `edge.pressed`, `edge.current`, `edge.focus-gap`,
    `edge.disabled`;
  - the least size of what answers a click or a touch: `target.least`;
  - the widths at which a page changes its form: `window.wide`, `window.seam`.
    The style sheet has no property for them, and the views hold none of the space and the shape.
- The styles of the text, one for each thing a text is, with its face, weight, size, line and
  spacing: `type.nameplate`, `type.title`, `type.heading`, `type.claim.2`, `type.claim.3`,
  `type.claim.4`, `type.voice`, `type.proof`, `type.body`, `type.strong`, `type.label`,
  `type.data` and `type.code`, each with a value for each `medium`, and `type.claim.unclear`, on
  a cover alone. The number of a claim is the lines of its proof. Product and Brand have a larger
  title in a wide window.
- A class of the style sheet for each style of a page: `.type-nameplate`, `.type-title`, `.type-heading`,
  `.type-claim-2`, `.type-claim-3`, `.type-claim-4`, `.type-voice`, `.type-proof`, `.type-body`,
  `.type-strong`, `.type-label`, `.type-data` and `.type-code`. Each holds the whole style, and changes
  by itself in a narrow window, on paper and in each context; a claim, from `window.seam`, has the
  sizes of a wide window. `docs/web.md` gives a page to copy, with a title, two claims compared, each
  beside its proof, a table and a command, which start on one line. On a phone it is as wide as the
  screen, with the text at 200% too. In the box that this page puts around it, a claim is never taller
  than its proof, nor wider than its column: it shrinks before it is cut. A browser without `text-fit`
  draws a large one smaller. The values of that page are the medians of a recorded study.
  `.type-body`, `.type-proof` and `.type-voice` leave no short word alone on the last line of a paragraph, where
  a browser can, and the views say it with `pretty` in `wrap`: a page copies no rule for it. In a field
  the words already written stay on their line.
- The measures of a drawn result, which the views do not hold yet:
  - in every medium, the line of a run and the space to the next: `data.run.thickness`,
    `data.run.gap`; the same where runs are many: `data.run-small.thickness`,
    `data.run-small.gap`; and the line of zero and of a grid: `data.scale.thickness`;
  - for `wide`, `narrow` and `sheet` alone: `data.step.thickness`, `data.plot.height`,
    `data.plot-small.height`, `data.group.gap`.
- The faces of the text in a web page, `fonts/fonts.css`, for a page that links it: the upright faces
  of the four families, and for each a substitute from the fonts of the machine, as tall and, at the
  sizes of a window and of a sheet, about as wide, until the face arrives: `Barlow fallback`,
  `Inter fallback`, `JetBrains Mono fallback` and `Literata fallback`. Each family of the primitives
  names its substitute after its face. `docs/web.md` gives a page the code that fails when a face
  is missing.
- The member `media` in the `$extensions` of a token, for the media that its value is for, and five
  for a style: `figures`, `ink`, `ligatures`, `trim` and `wrap`. The shape is in
  `tokens/extensions.schema.json`.
- The motion of a change, still in evidence and with less motion, and moving in product and in
  brand. The style sheet and the views do not hold it yet, nor the choice of less motion:
  - how a change is spread over time, each a time in milliseconds, a wait and a curve:
    `motion.arrive`, `motion.leave`, `motion.fade`;
  - the three lines that mark it, in pixels, the first the nearest: where they start,
    `motion.line.start.1`, `motion.line.start.2`, `motion.line.start.3`; where they end,
    `motion.line.rest.1`, `motion.line.rest.2`, `motion.line.rest.3`; their thickness,
    `motion.line.thickness`; and the space they keep, `motion.line.clearance`.
- The style sheet, `tokens/generated/armorer.css`: a custom property for each colour role, each
  distance, each edge, the least target, the place of the text, the measures of a drawn result, the
  box of a choice and the node with its ring, the attributes `data-theme` and `data-context`, and
  the cascade layers `armorer.theme` and `armorer.context`. A page that links it draws its ground and
  its ink, and native controls follow the theme. The theme, chosen or of the system, holds where the
  browser imposes a dark one. On paper a chosen dark takes the values of light, and Brand keeps its
  ground.
- The views of the roles, `tokens/generated/armorer.views.json`, for a program that reads no CSS:
  under `views`, a list with one view for each choice of theme, context and medium. A view has the
  choice in `input` and each colour role in `tokens`, with its `colorSpace`, its `components` in
  OKLCH and its `hex`; and, where the colour lets something through, in `alpha`, how much of what is
  behind it the colour covers. A program that reads `hex` alone draws such a colour whole, and hides
  what is behind it. From version 1.0.0, when a name changes, the old one stays in each view until
  the next major version, and the member `deprecated` of the file says what to take in its place.
  They hold no old name today, and the file has no such member. The shape is in
  `tokens/armorer.views.schema.json`.
- The styles of the text in the same `tokens`, each whole: the five members of the Design Tokens
  format, `fontFamily`, `fontSize`, `fontWeight`, `letterSpacing` and `lineHeight`; `ink`, the name of
  a colour of the same view; and, where the style asks for them, `figures`, `ligatures`, `trim` and
  `wrap`. A family is a face, by the name inside its file, then its kind.
- The list of the roles of colour, `tokens/generated/roles.md`, to read: what each is for, and its
  HEX in light, in dark and in Brand, with the `alpha` of a colour that has one.
- Three pages on how to use Armorer, in `docs/`: the colour, a web page, and a program that reads no
  CSS. The sections of the last two leave `README.md`, where "Use it" says which view to take and
  which page to open, and a link to one of them breaks. In `docs/web.md` "Colours in a web page" is
  "Colours", and "Fonts", "Text", "Space and shape" and "The measures of a result" lose the same
  words. The headings inside them keep their names.
- A page in `docs/` on the text, `docs/type.md`: which style a text and a name take, when a value is a
  claim and which one, and how a text is set. What `README.md` said of it is there now.
- A page in `docs/` on the motion, `docs/motion.md`: what moves in a window and what never does, when the
  three lines come, what a reader sees who asks for less motion, and the values. What `README.md` said
  of it is there now.
- A page in `docs/` on the space and the shape, `docs/space.md`: how far apart two things stand, when a line
  or a frame comes, what a control and a layer show, what stands where in a page, and how high a row is.
- Two rules in `docs/web.md`, `dialog:modal::backdrop`: the veil behind a dialog takes the colour of the
  page, in place of the black that a browser puts there, and on paper there is none.
- Two pages more in `docs/`: how to say and to draw a measured result, and a slide that holds one, with
  the slide to copy, `docs/slide.html`, and its picture.
- A page on a cover, in `docs/`, with the cover to copy, `docs/cover.html`, and its picture.
- A page on a sheet of A4 with two results, in `docs/`, with the sheet to copy, `docs/sheet.html`, and its
  picture.
- The rules of `docs/web.md` for what the sheet does not draw: a link, the selection, the native
  controls, the veil behind a dialog, the classes `.field`, `.button` and `.filled`; in forced
  colours, a highlight, a bar and a node; and, on paper, the ground and the states of a part with an
  ink of its own, in the layer `armorer.paper`. One more shows a product how to set a `--page-claims`
  of its own.
- The shape of a measured result, `results/result.schema.json`, for who writes one. It has one
  `kind` of five, `things`, `outcomes`, `pairs`, `trend` or `answers`: one to three things with
  their runs and the rule of the study, one thing whose runs fall in two groups, two things measured
  two by two, one to four series of values in the order of time or of load, or a yes or a no for
  each thing. All have their conditions, and all but the answers a unit. Where the kind has them,
  `words` holds what a slide, a sheet and a cover say of it, and the unit decides which words may
  compare. Nobody types a title: it is put together from `words` and from the names, or it is the
  measure, and ends with the short form of each condition. That of a yes or a no is a question. No
  phrase takes a word of a closed list that denies or multiplies, as not, hardly or times, or that
  gives an amount, as a third, nor the name of a thing, and each of those of `words` starts with the
  word that the data chooses. A number of times, as x or tenfold, is no unit. A text that ends a
  sentence, as a condition or a reason, has no full stop of its own, and neither has a phrase. A
  slide and a sheet say the `basis` of a run, as a page does. The levels are written with as many
  decimals as it takes for two of them, side by side, to give the difference that was measured to
  within a tenth of it, whether it holds or not, up to one more than the runs have, and `digits`
  that do worse are refused. Nothing in Armorer draws a result yet.
- What a version promises from 1.0.0, in `README.md`: which names, shapes and addresses change only with
  a major version, how long an old name works, and what may change in any version.
- The primitives under the roles, which no product reads: the brand colours, the four faces
  and their three weights, and the neutral and chromatic steps, derived from Void Black and Paper
  White by a rule each. A neutral step is named by its lightness, a chromatic one by its hue and
  its lightness. The descriptions of the brand colours, of the faces and of the weights say the
  intent, never a measure.
- Ten families of colour among those primitives, where there were eight steps of four hues: red,
  copper, amber, olive, green, teal, azure, slate, violet and rose, each in the same thirteen steps
  from dark to light. The eight steps keep their names and their values: five are among those
  thirteen, and three stand between two of them, two of red and one of slate. No role takes a new
  step yet, so no page changes.

### Changed

- `type.label` and `type.strong` no longer say which other ink they may take, nor
  `type.nameplate` which style any other name takes: `docs/type.md` says both. Their values are the same.
- Six names now say what they are for. Their values are the same, and no old name is left:
  - `color.action.destructive.pressed` is now `color.action.destructive`: inside a confirmation it is
    the fill at rest too. It is for no other fill at rest, and its description now starts with that;
  - `data.row.height` is now `data.plot-small.height`: it is the height of the drawing in a row of a
    table, and never that of the row;
  - `edge.gap` is now `edge.focus-gap`: it is for the ring of the focus alone;
  - `layout.thing` is now `layout.claim`, in the slide, the cover and the sheet to copy too: it is
    the column of the claim;
  - `motion.line.width` is now `motion.line.thickness`, the word of every other line;
  - `type.name` is now `type.nameplate`, and its class, `type-name` before, is `.type-nameplate`: it
    is for the name that opens a page, and for no other name;
  - each property of the style sheet follows its token: `--edge-gap` is now `--edge-focus-gap`.
- `color.action.destructive` says how its states are told. Inside a confirmation the fill
  is the same at rest, under the pointer and pressed; a line inside its edge, in the ink of its
  words, tells the state: of `edge.rest` under the pointer, of `edge.pressed` while pressed, there
  and elsewhere. A destructive action at rest no longer takes the icon of the error. Its values are
  the same.
- `edge.active` is now `edge.attention`. It is for what is in front, in focus, open or in error, and
  for the line of a round mark, at rest too. It is no longer for what is under the pointer, which
  changes the colour of its line and not the thickness. `edge.off` is now `edge.disabled`. It is for
  what does not answer, and no longer for what is behind an open dialog. Their values are the same.
- `space.within` no longer parts a label from its field, nor a mark from its word: they are the parts
  of one control, and take `space.within-control`, half as much. It also parts a name from its value.
  Its values are the same.
- `space.within-small` is now `space.within-control`, and `--space-within-control` in the style sheet. It
  also says that the edge of a control stands `space.within` from its words. Its values are the same.
- In `docs/web.md` the class `.highlight` is now `.highlighted`: tools that colour code give the old name to
  a whole block. Some give the new one to a line, or to words that were looked for.
- In the page to copy of `docs/web.md` the class `.value` is now `.claim-box`: in the slide and the
  sheet to copy, `.value` is the number over a level.
- In `docs/slide.html` and `docs/cover.html` the property `--white-before-9` is now `--white-before`, as in
  `docs/sheet.html`.
- `type.claim.4` says that it is for a proof of four lines or more. Its values are the same.
- `type.voice` is for one paragraph, and for a quote of more than one. `space.group` and `space.part` say
  that the paragraphs in Literata which they part are those of a quote. Their values are the same.
- In `results/result.schema.json` the member `words` inside `words` is now `direction`: the word of a
  lower value, then that of a higher one.
- There, in one of the `marks` of a trend, the member `full` is now `long`, as in a condition.
- Beside it, the member `mark` is now `short`, as in a condition too.
- `edge.focus-gap` is the ground between an edge and the ring of the focus alone. What is held down has one
  line, of `edge.pressed`, and no longer two with this gap between them. Its value is the same.
- `type.strong` is also for the name of what is chosen. Its values are the same.
- `color.mark.node` marks no choice any more: it closes a claim with its proof, once in a view. What
  is current has the line of `edge.current`, and what is only chosen its tick. `color.surface.raised`
  is for all that is chosen, no longer for a row under the pointer, and never under a menu or a
  dialog. `color.surface.pressed` is no longer for a row: pressed, it keeps the ground that says
  whether it is chosen. Their values are the same.
- The rules of `docs/web.md` for `.field`, `.button` and `.filled` take the thickness and the style of
  their lines from `--edge-rest`, `--edge-attention`, `--edge-focus-gap` and `--edge-disabled`, where
  they had numbers. They draw the same, but for the edge of what is disabled, below.
- The rule of `docs/web.md` for a disabled button and field takes `--color-border-control-disabled`: its
  edge is dimmer than the one of a control that answers, where it was the same.
- In `tokens/contrast.json` a pair may have one use more, `dim`, for the edge of what does not answer. It
  has a least and a most contrast, in the member of the same name.
- `docs/colour.md` gives the words behind a dialog Lc 30 at the most: under what the level Gold asks of any
  other text.
- `color.border.structure` is no longer for Evidence alone: it draws every line that parts, as between
  two rows or under the head of a table, the scale of a progress bar, which `README.md` gave the edge
  of a control, and the lines that stay beside an open answer or, outside its own edge, round a dialog.
  `color.border.control` no longer draws one of those, but the edge of what can be pressed or typed in,
  and of a window that is behind. Their values are the same.
- `color.border.control.hover` is also for a control that has something open. Its values are the same.
- `color.text.disabled` is also for the tick or the dot of a choice that does not answer, and the dashed
  edge beside it takes `color.border.control.disabled`. Its values are the same.
- `color.action.primary.pressed` says how the states of the first button are told: a line inside its
  edge, in the ink of its words, of `edge.rest` under the pointer and of `edge.pressed` while pressed.
  `color.action.primary.hover` says its own. Their values are the same.
- `color.action.primary` is also the accent of a native control and the part that is done of a progress
  bar, and `color.text.inverse` the icon and the line inside a fill. Their values are the same.
- `color.state.error`, `color.state.warning`, `color.state.success` and `color.state.info` now say how
  light their words may be: weight 500 or heavier. `color.text.inverse` says the same of a label on a
  fill, while highlighted text keeps its own weight. At 400 and 18 pixels some of these words miss
  their contrast. The values are the same.
- In the views, a `rem` is 16 pixels, as CSS counts them, enlarged as the system of the reader
  enlarges a text of that size. It was the size of the text of the browser or of the system: a
  program that took it from the font of the system, as 12 pixels, went to `wide` at 900 pixels, and
  now does at 1200.
- `wide`, of the choice `medium`, is a window of 75 rem or more: it was every window. Under that,
  take `narrow` in the views. The two have the same colours. In the style sheet `--page-margin`
  changes with the window by itself; a page that does not read it draws as before.
- `page.names` is the column of names, as wide in Evidence and in Brand as in Product. There it was
  wider in a wide window, and held the claims too: they now have `page.claims`. On a page of yours take
  the column of `.result` from `docs/web.md` again, or a wide claim gets smaller, and give the same column
  to the names beside the claims. A `--page-names` of your own that was for the claims becomes
  `--page-claims`, in no query. `page.measure` is in a narrow window what it is in a wide one: it was
  longer.
- In the page to copy of `docs/web.md` the column of the claims takes what the proof leaves, between
  `page.names` and `page.claims`, in every context. What starts beside it, as a title or a wide table,
  has less room than before in a window under `window.wide`, and in Product: a title may take a line more,
  and a table that no longer fits starts at the margin with its heading, by the rule of `.wide-table`.
- `color.text.primary` and `color.text.display` say that the 36 px between them are the size as it
  is seen: a slide on a window of 1280 px, a cover on a phone. `color.text.disabled` says how
  light a disabled label may be: weight 500 or heavier. Their values are the same.

### Removed

- `color.action.destructive.pressed`, `data.row.height`, `edge.active`, `edge.gap`, `edge.off`,
  `layout.thing`, `motion.line.width`, `space.within-small` and `type.name`: "Changed" gives their new
  names.
- `window.stack`: a table folds where its own words no longer fit. Write that width in its query, as
  the page to copy of `docs/web.md` does.
