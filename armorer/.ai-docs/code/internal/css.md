<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# internal/css

The writer of the style sheet: it takes the tokens of every theme and context, and gives one
CSS file (ADR 0038).

## How it works

- `(*Sheet).Write(permutations)` gives the bytes; it writes no file. `Sheet` holds the names
  that are ours: the layer, the two modifiers, the default context, and the tokens that draw
  the ground and the ink. The package names no role of Armorer (principle 12): what it knows is
  CSS, whose two schemes are called `light` and `dark`.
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
- **A context prints its ground,** by `print-color-adjust: exact`, which its children inherit.
  It is not `!important`: a product may still save the ink.
- **A context writes each colour that is not the one of the default context:** 30 for Brand,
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

## What it refuses

- `ErrViews`: a modifier more, less or of another name; a theme that is not `light` or
  `dark`, or one missing; no default context; a view with other tokens than the rest; no
  ground or no ink.
- `ErrScheme`: a default theme whose ground and ink are of the other scheme, or as light as
  each other in dark.
- `ErrFollows`: a context with colours of its own that also change with the theme. It has no
  form here: it is designed with the first context that needs it.
- `ErrName`: a path or a context with anything but small letters, digits and dots. With a
  dash, two paths could give one property.

## The tests

- A literal file, with names invented for the test, and one refusal for each rule, with its
  whole message. The literal holds what the browser test cannot see: `light` before `dark`, and
  the digits past the sixth.
- Whoever changes the template writes the literal again too, so it stops no fault made on
  purpose. `tokens/sheet_test.go` closes the form of the real file: `.ai-docs/code/tokens.md`.
- What the colours do on a page is proved beside the tokens, in a browser:
  `.ai-docs/code/tokens.md`.

## Open points

- A part of a product with its own `color-scheme` changes the roles and not the ground, which
  is unreadable. `README.md` tells the product to use `data-theme`; no test, as no product
  exists.
- A variable of a product set on `:root` from a role takes the value `:root` has: the schemes
  are in it, the colours of a context are not. In a Brand section `color.surface.page` and
  `color.mark.ring` then give the dark page (tried). `README.md` says where to set it.
- An error of the template cannot happen today: no test sees it.
- A token that is not a colour and changes with the theme has no form: `light-dark()` takes
  colours and images only.
- Highlights: Chromium 159 paints a bare `::selection` in a light or a dark section with the
  scheme of the page, though `getComputedStyle` gives the one of the section, which CSS
  Pseudo-Elements 4 asks for. `README.md` gives `:root ::selection`, which paints right; no
  test, since only pixels show it.
- A selection over words already highlighted, or on a filled button, cannot be seen: it has the
  same two colours, by ADR 0018. `README.md` says so; the component that draws either one
  decides its own.
- The date and the address that a browser prints in the margins of a Brand document are black
  on Void Black, and the `color` of `@page` does not reach them (tried). `README.md` says so.
- The audits of the signed foundations read `rgb()` alone, and Chromium gives `oklch()`: the
  increment that brings them back changes them.
