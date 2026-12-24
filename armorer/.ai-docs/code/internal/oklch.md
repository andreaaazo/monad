<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# internal/oklch

Tells whether sRGB can show a color of OKLCH, `InSRGB(color)`, and gives it in sRGB, one
byte for each channel, `ToRGB(color)`, whose `Hex()` is the text `#B184FF`. It takes the
`Color` of `internal/dtcg`, which does not import it.

## How it works

- The conversion is the sample code of CSS Color 4: OKLCH, OKLab, the response of the
  cones (LMS), XYZ, linear sRGB. The browser reads the CSS by the same standard. The
  matrices are constants copied from it: `.ai-docs/sources.md` names its edition.
- **The tolerance is 1e-9 on each linear channel,** signed with the colour engine
  (`.ai-docs/reports/systems/2026-12-21-colour-engine.md`, Choice F). The blue of Signal Violet is 6.3e-09 below 1: a looser conversion refuses a
  brand color.
- **A color that is not a number is refused.** The check asks that each channel is inside,
  never whether one is outside: a comparison with NaN is always false.
- **`ToRGB` never clips.** For a color `InSRGB` refuses it gives black, and false. The
  caller names the refusal, since it knows the token.
- **`Hex()` has capital digits,** as the cards of the brand, and always six: an alpha is last
  in CSS and first in Qt, so eight digits would be read in two ways.
- **Each channel is rounded once, at the end,** to the nearest byte: so the five brand
  colors give the HEX values of their cards.
- The last digit of a channel can change with the processor, by about 1e-16. Only a yes or a
  no, bytes and their HEX leave the package. A byte would change for a channel between two of
  them: the nearest of the signed colors is 0.011 of a byte away.

## The tests

- The channels of the five brand colors, within 1e-12 of what the JavaScript of the
  standard gave in Node on 2026-12-23. To add a row, run that code again, never this one.
- The curve of sRGB, on both sides of its limit and at one half, within 1e-12 of the same
  JavaScript.
- The HEX values of the five cards, and `#B2B0B6`, a signed neutral whose green is 0.011 of
  a byte above the edge between two: a value first rounded to three decimals gives the other.
  Two greys, of no token, see a first rounding to four and to five.
- The edge is tested from both sides of both limits. `<` in place of `<=` there passes
  every test: no color meets the limit exactly. So it does at the limit of the curve, where
  the two sides give the same byte.
