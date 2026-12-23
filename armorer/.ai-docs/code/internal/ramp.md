<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# internal/ramp

Gives the color of each step between two colors, by a rule kept as data, and a token for
each step that others name. It is the neutral generator, but names no token of Armorer
(principle 12): the rule and its reason are in `.ai-docs/code/tokens.md`.

## How it works

- `Read(content)` decodes a rule. `New(rule, start, end)` joins it to the colors of its
  dark and light ends. `At(step)` gives the color of one step, its lightness in
  hundredths.
- `Generate(rule, declared)` does the whole: it finds the two ends among the tokens, by the
  paths of the rule, collects the steps, and gives a token for each. It takes tokens and
  gives tokens, so it reads and writes no file: `internal/dtcg` does.
- **A step exists because a token names it.** The steps are the names after the group of the
  rule in every alias, in order and once. So no list of steps is kept, and a step no role
  uses is not made.
- **The declared tokens, not the resolved ones:** an alias to a step cannot resolve before
  the step exists.
- **`math.FMA` in `between` is on purpose.** Go may join a product and a sum in one
  operation on some processors, with another last digit. `math.FMA` rounds once
  everywhere, so a generated file is the same on every machine. The plain expression fails
  `TestBetweenRoundsOnce` on amd64 as CI builds it, though every signed step stays the
  same. An exact tie does not always round as on paper; the signed rule meets none.

## What it refuses

- `Read`: an unknown or repeated member, and an absent, `null` or empty path of an end or of
  the group (`ErrPath`).
  `$schema` is left to the schema, since it serves editors.
- `New`: decimals outside 1 to 9 (`ErrDecimals`); a peak not strictly between the two ends,
  or not more vivid than both (`ErrPeak`), which also refuses swapped ends. An absent peak
  or number of decimals is 0, so it is refused here.
- `At`: a step not between the two ends (`ErrStep`); a color sRGB cannot show (`ErrGamut`),
  never brought back inside (`.ai-docs/topics/design.md`, "Gamut").
- `Generate`, beside those of `New` and `At`:
  - an end that is not one token with a color of its own (`ErrEnd`). An alias has no color
    before it resolves, so its ramp would be wrong in silence; an end that a theme declares
    again would have two colors;
  - a step whose name is not a plain integer, as `033`, `mid` or `33.hover` (`ErrName`):
    the name is the lightness;
  - no step at all (`ErrNoStep`), which is a mistyped group.
- An end that lies in the group of the rule, and that a token names as a step, is made again
  beside the one written by hand. `dtcg.Load` refuses the two in the sets. No rule of
  Armorer has this shape; one that needs it settles it first.
- A hue just below 360 can round to 360. It passes here, and `dtcg.Write` refuses it. No
  ramp of Armorer comes near it.
- Each refusal names what it refused: the member, the peak, the decimals, the path or the
  step. They are plain errors, not kinds as in `internal/dtcg`: they are few, and the
  caller knows the file.

## Open points

- Nothing but tests calls it. The file it is for, and the command that writes it, come with
  the second pull request of the token source (`.ai-docs/topics/design.md`, "Open points").
