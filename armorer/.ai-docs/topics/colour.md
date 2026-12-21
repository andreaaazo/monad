<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Colour

These values come from the five cards of *Main → Color Specification*, inspected
on 2026-12-19. The Brand Book is old and is not a source (the user decided). The
identifiers below are the labels in the specification. They describe the identity.
A control needs its own roles for text, surface, focus and state.

## Brand colours

| Label | Name | OKLCH (L, C, H°) | sRGB fallback | Use |
| --- | --- | --- | --- | --- |
| `brand.primary` | Signal Violet | 0.709587963 0.176901996 298.81 | `#B184FF` | Rare focal signals and the moments of highest emphasis |
| `brand.secondary` | Flux Blue | 0.619587963 0.072021312 273.81 | `#7883B2` | Paths and connections between elements |
| `brand.accent` | Resonance Ember | 0.664587963 0.094639557 58.81 | `#BF8557` | A rare warm response to the main signal |
| `brand.void` | Void Black | 0.1015 0.0087 273.81 | `#030306` | Dark endpoint for artwork and marks |
| `brand.paper` | Paper White | 0.9934 0.00448 314.81 | `#FEFCFF` | Light endpoint for editorial fields and marks |

The heading of the accent card in Color Specification says “Resonance Magenta”.
The colour is named **Resonance Ember** (the user decided on 2026-12-19); the
heading in Main still needs aligning.

Keep the precision of the OKLCH values. Converting each triple to Oklab, XYZ D65
and then sRGB, rounding once to the nearest 8-bit channel, reproduced all five
fallbacks using the [CSS Color 4 conversion formulas](https://www.w3.org/TR/2026/CRD-css-color-4-20261217/#color-conversion-code).
Several nearby coordinates round to the same bytes. An import from HEX alone
cannot recover the original triples.

## Intensity of the brand colours

Signal Violet is on the sRGB boundary: at its L and H no sRGB colour has more
chroma, and its linear blue channel is exactly 1.0. Resonance Ember uses 60% of
the chroma sRGB holds at its L and H, Flux Blue 35%. In Display P3 the violet
uses 92%. A step of the violet can gain chroma only by growing darker or by
leaving sRGB. Computed on 2026-12-19 with the CSS Color 4 matrices, in
`.ai-docs/reports/research/2026-12-19-landscape-chromatic-direction.md` (F1).

## Where the palette stops

The cards of Color Specification keep Signal Violet for rare focal signals and
refuse functional meanings to all three chromatic colours. Repeating violet on
every action would remove its emphasis. Assigning Ember to warnings or Flux Blue
to information would give those colours a second meaning.

Main's cards report APCA-W3 0.1.9 against absolute black and white. The cards
do not measure text on the actual surfaces of a product. Even Void and Paper
differ from those reference backgrounds.

## Foundations of the interface

Signed by the user on 2026-12-20 and revised after two crits the same day (ADR 0018);
the values, the 30 roles and the 261 pairs measured are in
`.ai-docs/reports/systems/2026-12-20-colour-foundations-3.md`.

- Neutrals come from one rule between the two endpoints. H = 273.81 + 41 × (L −
  0.1015) / 0.8919. C runs straight from Void Black (0.1015, 0.0087) to a peak of
  0.019 at L 0.40, then to Paper White (0.9934, 0.00448), so the mid greys keep a
  trace of the brand's hue.
- Steps sit on a grid of hundredths of L, only where a role uses one, and are named
  by L × 100.
- A brand colour is aliased only where its card names the use: Signal Violet by the
  node, Flux Blue by structure in light (in dark, structure takes `chromatic.274.72`,
  Flux lifted to L 0.72), Void Black by the page of the Brand context. Paper
  White and Resonance Ember are aliased by no role; the light raised face and the
  inverse text use `neutral.99` (the user decided).
- The Brand context is the dark theme with the page and the node's ring on Void
  Black; it defines no role of its own.
- States stay under the violet's share, at H 27, 80 and 150, each with an icon and a
  word; information is ink.
- Data: one series takes `color.data.series`, at route B's weight; several take
  `series.1` to `.4`, from strongest to faintest in both themes, each with a label and
  a marker.
- Disabled and placeholder text each have a value, measured by ARC Gold's rule for
  non-fluent text at 18 px; a placeholder is a hint. Highlighted text is set in
  reverse, ink under paper: it is the selection's only cue, so it meets Lc 45.
- Selection: one choice is the node; several are the raised face with a check in ink.
  Focus is a ring of ink with a 2 px gap of the surface, outside a control and inside a
  row.
- Under forced colours the node keeps its ring as an edge, rules and bars take
  `CanvasText`, and disabled text takes `GrayText`.
- One node per view, for one meaning: the result, the selection or the origin. In
  dark and Brand the ground itself holds the node, so no ring shows: a meant variant
  (the user decided on 2026-12-20).

## Proposed checks for the first trial

| Foreground or indicator | Test against | Include |
| --- | --- | --- |
| Result, units and method | Page and raised surface | Actual sizes and weights, long labels and aligned figures |
| Control label and icon | Each control fill | Rest, hover, pressed and disabled |
| Keyboard focus | Inside and outside edges of the control | Focus on a selected option and focus on a different option |
| Selected option | List background and neighbouring options | A persistent marker independent of hue |
| Error and recovery action | Error surface and surrounding page | A written cause and a way to retry |

For each supported appearance, record the resolved pair after compositing,
polarity, type size and weight where applicable, the agreed criterion and the
measured result. A pair without a target stays unverified. Check again when
a surface, font or state changes.
