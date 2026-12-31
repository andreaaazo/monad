<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# internal/css

The writer of the style sheet: it takes the tokens of every theme and context, on a screen, in a
narrow window and on paper, and gives one CSS file (ADR 0038). A *value* here is one that is no
colour: a length or a line, as the ones of the space. A *style* is one of the text.

## How it works

- `(*Sheet).Write(permutations)` gives the bytes; it writes no file. `Sheet` holds the names that
  are ours: the layer, the three modifiers, the default context, the media it draws, the token that
  gives the width of a narrow window, the tokens that draw the ground and the ink, the key of our
  `$extensions`, and what two styles take from the text around them. The package
  names no role of Armorer (principle 12): what it knows is CSS, whose two schemes are called
  `light` and `dark`.
- **`color-scheme` is the only switch.** A role whose colour changes with the theme is one
  `light-dark(…, …)`. `:root` says `only light dark`: the preference of the system, then light,
  as ADR 0025 asks. An attribute leaves one scheme alone. Native controls follow the same
  switch.
- **`!important`** (principle 6) on the scheme of each theme, on screen and on paper, and of a
  context: nowhere else. In a layer, it is the native way to hold a value against the CSS
  outside it. Without it, one line of a product, `:root { color-scheme: light dark }`, cancels
  the choice of the reader, and makes a Brand page unreadable. The rule of `:root` has none:
  nobody chose there, so a product may change it. A product that wants one theme sets
  `data-theme`: with `color-scheme: dark` alone the page would print dark (tried).
- **The scheme of a context stands in the layer of the theme,** after the two themes and after
  the rule for paper. Among important rules the first layer wins, so in its own layer it would
  lose to a theme on the same element; before the rule for paper, Brand beside a chosen dark
  would print in light.
- **On paper a chosen dark takes the light scheme** (ADR 0040): a browser prints with no
  grounds, so light ink would stand on white. A page with no attribute needs no rule: the
  browser prints it in light by itself.
- **What paper changes is computed** (ADRs 0050 and 0053): each view on paper is compared with
  the same one on screen, and a role whose alias or colour differs is written under
  `@media print`, as `var()` of the role it names. The alias counts too: `color.state.info` has
  the ink of the text on screen already, so by colour alone its line would be missing, and an
  ink of a product would reach three states of four.
  - `var()`, not the colour: a product that changes the ink on `:root` changes the states with
    it.
  - The rule stands on `:root` and on each context with colours of its own, after them, in their
    layer. On `:root` alone, before them or in the layer of the theme, Brand prints its own
    colours. On every section, a state colour that a product sets on `:root` would be lost
    inside one.
  - It is not `!important`: a state colour of a product prints as it set it.
  - The rule reaches every PDF that a browser makes, since it makes each by printing. The PDF of
    a slide keeps its colours (ADR 0054). `slide` and `cover` are choices of the tokens, and
    `cmd/generate` leaves them out; the increment that gives them a style sheet changes this rule.
    Until then `docs/web.md` tells a product how to keep them. That increment takes the advice
    away, and tells the products in the changelog to drop their copy, which would win over it. It
    also meets the theme: a slide in a chosen dark prints on a light ground, not as its screen.
- **A context prints its ground,** by `print-color-adjust: exact`, which its children inherit.
  It is not `!important`: a product may still save the ink.
- **A context writes each colour that is not the one of the default context:** 31 for Brand,
  though 2 would do on a page. With 2, a light section inside Brand, which is not supported,
  has dark ink on Void Black.
- **`only`, on every scheme,** stops a browser that imposes a dark theme (CSS Color Adjust 1,
  2.1). Without it a chosen light turns dark, and a chosen dark is darkened once more: a pale
  bar leaves the chart. A page with no attribute, on a light system, would take the dark roles
  and have the light grounds darkened again: the strongest bar fell to `#403e42` on `#1e1f26`.
  It keeps the preference of the system (the user decided, ADR 0037).
- Which scheme a context fixes is computed: dark when its ground is darker than its ink. The
  same rule refuses two themes swapped.
- `sheet.css.tmpl` holds the form of the file, since a program never assembles code as text
  (principle 12). The Go code gives it names and values. Its header is the licence, with the
  one tag of SPDX for a comment, `SPDX-FileComment` (SPDX 2.3, Annex H): it says that the file
  is generated (ADR 0024).
- A number is written in its shortest exact form, never with an exponent.
- A color with an `alpha` has it after a slash, `oklch(0.96 0.0053 313.27 / 0.79)`; a whole one has none.
  Two that differ in it alone are two colors, so the role is one `light-dark(…, …)`.

## A value that is no colour

In `values.go` (ADR 0121).

- It is a custom property with the text of the token, `0.875rem`, `12.5px`, `dashed`, after the colours, in
  the layer of the context. It takes no layer of its own: no value has the name of a colour, so the order
  of the rules does that work.
- **`:root` holds every value, and each section again what some context changes:** the rule of
  `[data-context]`, then the one of the context that differs. Without the first, a section of Evidence
  inside a page of Product keeps the value of Product. The price: a product that sets such a value on
  `:root` alone is not followed inside a section. No length of Armorer is such a value since ADR 0160.
- **A narrow window, then paper,** each with only what changes there from the screen, in some context. The
  rule of a medium comes after the one of the screen and weighs the same, so it writes again also what a
  context keeps from the screen.
- A narrow window is `@media screen and (width < …)`. With no `screen` it reaches A4, whose width is that
  of the page. The width is written as a number, since `var()` stands only in the value of a property. It
  is the token named by `Width`, the same in every view, and becomes no property.
- **A fitted style has a second width, `Beside`,** `window.seam` (ADR 0159): under it, in a block of its
  own, it stands over its text with its values of `Narrow`; from it, beside its text, with those of the
  screen. It is asked as `Width` is, and only where `Fitted` names a style or `Growing` a length.
- **`Growing` names one length that has no step at `Width`** (ADR 0160): `page.margin`. In a narrow window
  it is `max(least, least + (100vw - Beside) * slope)`, so it has its value of `Narrow` up to `Beside` and
  the one of the screen at `Width`. The slope is a division of two numbers with no unit, written whole and
  not worked out: a rounded one could miss the end. It follows each context that changes the length. Its
  two values and the two widths are in rem, or the sheet is refused by name, as with no `Narrow` and with a
  path that no token has. The refusal names the context, in the order of their names, then the path, the
  medium and the length that is wrong, which may be one of the two widths. **Nothing here refuses a least
  over the most, nor two widths that are the same:** the tests of `tokens/` hold the values and the order
  of the widths.
- With no `Narrow` in `Sheet`, the screen is every window. The length that `Width` names is then written as
  any other, but one of 0 or less is refused all the same.
- **`Narrow` asks for a `Width`:** with none the sheet is refused, even where a narrow window changes
  nothing, since no rule could say where one starts. `TestWriteRefusesANarrowWindowWithNoWidth` holds it,
  in the place of the narrow test that ADR 0122 names.
- **The first fault in this order is the one named:** two paths for one property, and the old names; the
  choices of a view, and the names; a form that is missing, or a value that follows the theme; the
  contexts, the themes and the colours of each medium; a value that some view lacks; the width; a context
  that follows the theme with colours of its own; paper; an old name for what the sheet reads. Compared
  before the contexts, the values hid a default one that was missing.
- Another type brings a form of its own, unless it is one string for one token: then it is a case of
  `text`. The styles of the text have theirs, below; the times of the motion are to come (ADR 0120).

## A style of the text

In `styles.go` (ADR 0133). It is held, compared and placed as the values are, by the same `hold`,
`compare` and `rules`: each part of it is one value, named by the class and the property.

- **One class is the whole style,** `.type-body` for `type.body`, after the values, in the layer of the
  context. A narrow window and paper write again only what changes there.
- **A class writes each part, also what its style asks nothing for,** as `font-variant-numeric: normal`.
  Those parts are inherited, and a class stands inside another. In the draft of the design it did not:
  in a table with `.type-data` the caption, the headers and the text took its tabular figures, and a
  label in a `.type-code` lost the ligatures of Inter (tried, 2026-12-29). The forms of each part are
  the closed lists of `list`, with the empty one.
- **`text-wrap-style`, not the short `text-wrap`,** which also says that a text wraps: with it a title on
  a `<pre>` lost its line ends (tried).
- **`:is(:read-write, textarea)` is `stable`, the last rule and the one with no class** (ADR 0163): `pretty`
  and `balance` move words already written, and a field that is disabled is no longer `:read-write`. It
  weighs as a class, so it wins by its place, but not over a `wrap` in a `@scope`: no context has one.
- **A class is upright,** `font-style: normal`, in an `<em>` or a `<cite>` too: no signed style has an
  italic, and a browser would draw an imitation of one.
- **`Machine` is the one style that breaks at any letter,** `type.code`: `overflow-wrap: anywhere`, as the
  signed pages had it. The others have `break-word`, which leaves a box as wide as its longest word: at
  320 px a path of 60 characters in a cell made the page 726 px wide (tried, 2026-12-29). A table of
  words with `anywhere` would break them before it had to.
- **`Inner` names what a style takes from the text around it inside another class,** by its path:
  `type.code` its size, weight, line and spacing, `type.strong` its size, line, spacing and figures, so
  that a strong number stays in its column. The figures of a `type.code` are those of its face, all as
  wide.
- The spacing is in em, to the millionth, so that it follows a claim that shrinks (ADR 0134).
- **`Fitted` starts the path of each style that stands on one line, no taller than the text beside it and
  no wider than its box:** `type.claim.` (ADR 0134). `Capital`, 0.7, is the cap height of its face, and
  `Widest`, 7.4, the width in em of the widest value, "+1,234 MiB/s", with the spacing that a reader may
  set (WCAG 2.2, 1.4.12); each stands in `cmd/generate`, which alone knows the names of Armorer.
  - Its size beside its text is `clamp(1em, (100cqh - 1lh + 1cap) / 0.7, <its step>)`: the box is as
    tall as the proof, `1lh` and `1cap` are those of the text around, since a unit of the font in
    `font-size` is of the parent, and `1em`, the size of the proof, is the least. Under `Beside` two
    lines stand in the place of the box, `(1lh + 1cap) / 0.7`. On paper it is the step alone.
  - `text-fit: shrink per-line-all` takes it to the width of the box, and changes no computed size.
    `shrink` alone leaves a line wider than its box (a fault of Chrome, ADR 0134).
  - `text-wrap-mode: nowrap`, and not `white-space`, which would change the spaces of the value too.
  - **What a browser with no `text-fit` gets is nested in the rule,** in `@supports not (…)`, so that it
    holds in a scope too: at most `100cqi / 7.4`, and the line may break. On paper the size is the step
    again, since its rule comes later and weighs the same.
  - `text-fit` and `text-wrap-mode` are inherited: a claim holds its value and nothing else.
- **The ink of the page is not written:** a style takes the one of the text around it, on a filled
  button, in a highlight, in a section with its own theme. `leaveTheInkAround` takes the part away when it
  is `inherit` in every view. The title alone has two inks, so it writes `inherit` where it has the one
  of the page. **So a title with a `data-theme` of its own is dark on dark** (tried): `docs/web.md` asks
  for that attribute on the page or on a section, and no test holds the reader to it.
- **What a context changes stands inside `@scope`,** where the nearest `data-context` wins: with
  `[data-context="product"] .type-title`, Evidence inside Product takes the title of Product. A rule in
  a scope wins over one in none, whatever their order, so a narrow window and paper write the scope of
  every context again. It does not reach the root of its scope (CSS Cascade 6, "Scoped Style Rules"), so
  a title with its own `data-context` has the size of the context above it (tried).
- A browser with no `@scope` draws every title in the smaller size. By MDN browser-compat-data,
  2026-12-29: Firefox has it from 146, Safari from 17.4, `text-wrap-style` from 124 and 17.5, `text-box`
  from 154 and 18.2. Nothing was drawn in those two.

## An old name

In `old.go` (ADR 0162). An old name is taken out of the tokens before anything is read, and written beside
the one in its place at the end: it is never worked out again. As a token of its own it lost what the new
one has by its name or by its `$extensions`: the breaks of `type.code`, the fit of a claim, the growth of
`page.margin` (tried).

- **`--old: var(--new);` follows each declaration of `--new`,** on `:root`, in a section, in a narrow
  window and on paper. Once, on `:root` and on each section, was shorter: where a product sets old names on
  `:root`, a section then gave them the value of the sheet (144 of 8640 elements differed, tried).
- **In each selector `.new` becomes `:is(.new, .old)`,** the lists of a class in a class and the scopes
  too. It weighs as one class.
- An old and a new name that are one property, as `a.b-c` and `a.b.c`, write nothing more. Nor does the
  old name of a width, which is no property: the one case where the sheet leaves an old name out in
  silence, and it is told by the group, the same for both names.
- **What the sheet reads by itself can have no old name:** the ground and the ink of a page, the inks of the
  styles, and the roles that paper names. A product that sets the old one would no longer reach what the
  sheet draws, and CSS cannot follow two names. So the sheet is written twice, first with no old name:
  each `var()` of that text counts, those of the template too.
- No comment says that a name is old (principle 7): the line reads the new one.
- **A product that sets the new name on a part and reads the old one there gets the value above it:**
  `var()` is worked out where its line stands. And one that sets the new name to the old, or the other way
  round, loses both: a cycle (tried in the pinned browser on 2026-12-30). `docs/web.md` says both.

## What it refuses

- `ErrForm`: a token of another type, as a time of the motion. It has no form here yet, and left out it
  would be missing from the file with nobody told. A style whose ink is no whole colour of its view, with a
  member of `$extensions` or a word of one that nobody knows, with no face or one whose name asks for more
  than quotes, with a size or a line of 0 or less, or with its size and its spacing in two units. A fitted
  style where `Capital` or `Widest` is not over 0: a division by it would lose the size in silence. And a
  value or a style that changes with the theme: `light-dark()` takes colours and images only. And one of
  the two widths that is no length over 0: its rule would never apply, in silence. And a length that grows,
  or a width it grows between, in another unit than rem: a number of px less one of rem has no slope. The
  message names the token, or the property.
- `ErrViews`: a modifier more, less or of another name; a theme that is not `light` or `dark`, or one
  missing; no default context; a default medium that is missing, or is the paper itself; a medium that the
  sheet does not draw; a view, a context or a token on one medium only; a view with other tokens than the
  rest; no ground or no ink; a narrow window with a colour of its own; no one width for it, for a fitted
  style or for a length that grows; and such a length with no narrow window.
- `ErrScheme`: a default theme whose ground and ink are of the other scheme, or as light as each other in
  dark.
- `ErrFollows`: a context with colours of its own that also change with the theme. It has no form here: it
  is designed with the first context that needs it.
- `ErrPaper`: on paper, a colour of its own or one of what is no role; other roles in one view than in the
  rest; nothing that changes. Nobody has designed these forms: the first change that needs one designs it.
- `ErrName`: a path or a context with anything but small letters and digits, parted by one dot or one dash.
- `ErrProperty`: two paths for one custom property, as `a.b-c` and `a.b.c`, in one view or in two: the last
  would win. The message names both, and for an old name the one in its place.
- `ErrOld`: an old name for a role that the sheet reads by itself.
- `ErrLost`: an old name whose new one has no property in the sheet, as `window.*`, `motion.*` or a
  primitive, when the two are not of one group: it would leave the sheet with no word.

## The tests

- A literal file, with names invented for the test, and one refusal for each rule, with its
  whole message. The literal holds what the browser test cannot see: `light` before `dark`, and
  the digits past the sixth.
- `values_test.go` does the same for the values: a literal with what a context, a narrow window and
  paper each change, one with a value that one context changes in one medium alone, one with no
  narrow window, one with a length that grows in two contexts by a slope of its own, and the refusals. One
  length has
  digits that rounding would lose, and is so small that another format would give it an exponent.
- **What is true of each view is tried in each view.** A fault in some chosen views left the others
  free, twice: a check that skipped one passed. So one test plants a fault in each view in turn, and
  one changes a value in each in turn and reads it back in all, as a page and as a section.
- `old_test.go` adds old names to the literals of the values and of the styles, and wants the same sheet
  with their lines beside. That every real name can become old is tried in `cmd/generate`.
- `styles_test.go` does it for the styles: three of them, with each form of each part, one that a
  context changes, one with digits to round, and one that is fitted.
- Whoever changes the template writes the literal again too, so it stops no fault made on
  purpose. `tokens/sheet_test.go` closes the form of the real file: `.ai-docs/code/tokens/tests.md`.
- What the colours do on a page is proved beside the tokens, in a browser:
  `.ai-docs/code/tokens/tests.md`. So are the classes, against the signed styles, in the same runs: in
  the 12 choices of a section, in a narrow window, in a wide one and on paper, each part of each class,
  inside a text that sets every inherited part otherwise. There too a `.type-code` in a title and in a
  `.type-strong`, a `.type-strong` in a voice, in a title and in figures, a class beside a `data-theme`
  on one element, a label on a highlight, in forced colours too, and the size and the ink of a title in
  every combination of a page with a section.
- The page to copy, a claim beside its proof and the rules on both are drawn beside the tokens too:
  `.ai-docs/code/tokens/page.md`.
- **A class in a class needs a case for each pair that `docs/web.md` advises:** without the command in a
  strong word, or the strong word in a title, a rule could go with every test green but the literal
  (tried). `tokens/sheet_test.go` wants every other class in the list of each of the two, since the
  browser draws five pairs alone: with the claims out of both lists it was green (tried). Each of the 201
  values that the
  classes give was changed in the generated file, and the test named each (2026-12-29).

## Open points

- A part of a product with its own `color-scheme` changes the roles and not the ground, which
  is unreadable. `docs/web.md` tells the product to use `data-theme`; no test, as no product
  exists.
- A variable of a product set on `:root` from a role takes the value `:root` has: the schemes
  are in it, the colours of a context are not. In a Brand section `color.surface.page` and
  `color.mark.ring` then give the dark page (tried). `docs/web.md` says where to set it.
- An ink that a product sets on a part of the page, and not on `:root`, is not followed by the
  states. On a screen, and in a PDF that keeps their colours, a ground of the other scheme then
  hides them, as dark green on navy: `docs/web.md` asks the part to set its four states too, for
  the screen alone on a page, or they would print in colour, against ADR 0050, and for every
  medium on a slide, whose PDF keeps them (ADR 0054). On paper it gives a rule that hands them the
  ink of the part and keeps its ground, without which a light ink prints pale on white; the
  browser test draws it.
- A role that a part sets reaches what stands inside it: a section with a theme or a context, but
  for Brand, a `.button` and a `.field` draw their own ground under the ink of the part, white on
  near white (tried), on a screen and on paper. No rule of `docs/web.md` says so.
- **The layer `armorer.paper` is of the rules that `docs/web.md` gives to copy, not of the sheet:**
  a colour of the product, in its own layer or in none, wins over them. A layer of the sheet
  would do the same, but a rule of a product in `armorer.context`, written before the link, turns
  the two layers of the sheet round, and a page that is all Brand loses its black (tried). Both
  rules go after the link: with the first of them before it, `armorer.paper` is the weakest layer,
  and the lines of a PDF do nothing (tried). The sheet takes no layer of that name without a look
  at those copies.
- An error of the template cannot happen today: no test sees it.
- A length with no name in the lists of `cmd/generate` is published with no stop, where a type with
  no form stops: `TestSheetHoldsTheRolesAndTheLengthsAlone` and the browser test of `tokens/` see it.
- Highlights: Chromium 159 paints a bare `::selection` in a light or a dark section with the
  scheme of the page, though `getComputedStyle` gives the one of the section, which CSS
  Pseudo-Elements 4 asks for. `docs/web.md` gives `:root ::selection`, which paints right; no
  test, since only pixels show it.
- A selection over words already highlighted, or on a filled button, cannot be seen: it has the
  same two colours, by ADR 0018. `docs/web.md` says so; the component that draws either one
  decides its own.
- The date and the address that a browser prints in the margins of a Brand document are black
  on Void Black, and the `color` of `@page` does not reach them (tried). `docs/web.md` says so.
