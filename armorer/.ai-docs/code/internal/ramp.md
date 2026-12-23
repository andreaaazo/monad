<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# internal/ramp

Gives the color of each step between two colors, by a rule kept as data. It is the neutral
generator, but names no token of Armorer (principle 12): the rule and its reason are in
`.ai-docs/code/tokens.md`.

## How it works

- `Read(content)` decodes a rule. `New(rule, start, end)` joins it to the colors of its
  dark and light ends. `At(step)` gives the color of one step, its lightness in
  hundredths.
- **It takes colors and steps, never paths:** the caller reads the tokens at the two paths
  of the rule and collects the steps. So it needs no token file to exist.
- **`math.FMA` in `between` is on purpose.** Go may join a product and a sum in one
  operation on some processors, with another last digit. `math.FMA` rounds once
  everywhere, so a generated file is the same on every machine. The plain expression fails
  `TestBetweenRoundsOnce` on amd64 as CI builds it, though every signed step stays the
  same. An exact tie does not always round as on paper; the signed rule meets none.

## What it refuses

- `Read`: an unknown or repeated member, and an absent, `null` or empty path (`ErrPath`).
  `$schema` is left to the schema, since it serves editors.
- `New`: decimals outside 1 to 9 (`ErrDecimals`); a peak not strictly between the two ends,
  or not more vivid than both (`ErrPeak`), which also refuses swapped ends. An absent peak
  or number of decimals is 0, so it is refused here.
- `At`: a step not between the two ends (`ErrStep`); a color sRGB cannot show (`ErrGamut`),
  never brought back inside (`.ai-docs/topics/design.md`, "Gamut").
- Each refusal names what it refused: the member, the peak, the decimals or the step. They
  are plain errors, not kinds as in `internal/dtcg`: there are five, and the caller knows
  the file.

## Open points

- Nothing but tests calls it. The file it is for, and the command that writes it, come with
  the engine's increment 3 (`.ai-docs/topics/design.md`, "Open points").
- A hue just below 360 can round to 360, which `internal/dtcg` refuses. No ramp of Armorer
  comes near it.
