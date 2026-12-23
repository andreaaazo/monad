<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# internal/oklch

Tells whether sRGB can show a color of OKLCH: `InSRGB(color)`. It takes the `Color` of
`internal/dtcg`, which does not import it.

## How it works

- The conversion is the sample code of CSS Color 4: OKLCH, OKLab, the response of the
  cones (LMS), XYZ, linear sRGB. The browser reads the CSS by the same standard. The
  matrices are constants copied from it: `.ai-docs/sources.md` names its edition.
- **The tolerance is 1e-9 on each linear channel,** signed with the colour engine
  (`.ai-docs/reports/systems/2026-12-21-colour-engine.md`, Choice F). The blue of Signal Violet is 6.3e-09 below 1: a looser conversion refuses a
  brand color.
- **A color that is not a number is refused.** The check asks that each channel is inside,
  never whether one is outside: a comparison with NaN is always false.
- The last digit of a channel can change with the processor, by about 1e-16. Only a yes or
  no leaves the package, so nothing else depends on it.

## The tests

- The channels of the five brand colors, within 1e-12 of what the JavaScript of the
  standard gave in Node on 2026-12-23. To add a row, run that code again, never this one.
- The edge is tested from both sides of both limits. `<` in place of `<=` there passes
  every test: no color meets the limit exactly.

## Open points

- The linear channels are not exported. The contrast (APCA) and the HEX values need them,
  with the engine's increment 4.
