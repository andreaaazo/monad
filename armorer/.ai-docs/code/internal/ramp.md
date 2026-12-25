<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# internal/ramp

Gives the color of each step between two colors, by a rule kept as data, and a token for
each step that others name; or the same for a palette, several ramps that share their ends.
It is the neutral generator, but names no token of Armorer (principle 12): the rule and its
reason are in `.ai-docs/code/tokens.md`, and the command that calls it in
`.ai-docs/code/cmd.md`. **No command calls the palette yet**: its rule comes with the ten
families of ADR 0130, in the next change.

## How it works

- `Read(content)` decodes a rule, and `ReadPalette(content)` that of a palette.
  `New(rule, start, end)` joins a rule to the colors of its dark and light ends. `At(step)`
  gives the color of one step, its lightness in hundredths.
- `Generate(rule, declared)` does the whole: it finds the two ends among the tokens, by the
  paths of the rule, collects the steps, and gives a token for each. It takes tokens and
  gives tokens, so it reads and writes no file: `internal/dtcg` does.
- `GeneratePalette(palette, declared)` does it for each family, in the order of the rule: a
  family is a rule with the hue of the family at both ends, so that its hue never moves, and
  its group is that of the palette and the whole degrees of the hue. Both end in `derive`.
- **In a rule, a step exists because a token names it.** The steps are the names after the
  group of the rule in every alias, in order and once. So no list of steps is kept, and a step
  no role uses is not made. **A palette lists its steps**, since it is whole with no role at
  all (ADR 0130); a step that a token names beside them is made in that family alone.
- **The round is what a value is a whole multiple of,** not how many decimals it keeps: the
  chromas of the families are multiples of 0.005, which no number of decimals can say. It is a
  whole part of 1, so that the last digit of a step comes from one division, by a whole
  number; and from a billionth to a tenth, as one decimal and nine were before.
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
- `ReadPalette`: the same. An absent list of families or of steps is empty, and is left to
  `GeneratePalette`.
- `New`: a round that is not 1 over a whole number, or not from a billionth to a tenth
  (`ErrRound`); a peak not strictly between the two ends, or not more vivid than both
  (`ErrPeak`), which also refuses swapped ends. An absent peak or round is 0, so it is
  refused here.
- `At`: a step not between the two ends (`ErrStep`); a color sRGB cannot show (`ErrGamut`),
  never brought back inside (`.ai-docs/topics/design.md`, "Gamut").
- `Generate`, beside those of `New` and `At`:
  - an end that is not one token with a color of its own (`ErrEnd`). An alias has no value
    before it resolves, and a token of another type has no color; an end that a theme declares
    again would have two colors;
  - a step whose name is not a plain integer, as `033`, `mid` or `33.hover` (`ErrName`):
    the name is the lightness;
  - no step at all (`ErrNoStep`), which is a mistyped group.
- `GeneratePalette`, beside those of `New` and `At`, which then start with the group of the
  family, and those of `Generate` on an end and on a name:
  - no family or no step (`ErrEmpty`);
  - a family with no description (`ErrDescription`);
  - a hue of 0 or less, one that rounds to 360 or more, or one that gives the name of a family
    before it (`ErrHue`). **An absent hue is 0, so 0 is refused**: 0.01 looks the same.
- `GeneratePalette` takes three things and says nothing:
  - a step written twice, made once, which is left to the schema of the rule;
  - a hue finer than its round, whose steps have the rounded one. The name comes from the hue
    as written, so 30.46 and 30.5 at a round of 0.1 are two families of one hue, and 29.46 is
    named 29 and holds 29.5. No hue of ADR 0130 is that near a half;
  - an alias inside the group that names no step of a family, as `<group>.31.50` with no
    family 31, or `<group>.mid`. No token answers it, so `dtcg` refuses it by name when it
    resolves.
- An end that lies in the group of the rule, and that a token names as a step, is made again
  beside the one written by hand. `dtcg.Load` refuses the two in the sets. No rule of
  Armorer has this shape; one that needs it settles it first.
- A hue just below 360 can round to 360. It passes here, and `dtcg.Write` refuses it. No
  ramp of Armorer comes near it.
- Each refusal names what it refused: the member, the peak, the round, the hue, the path, the
  group or the step. They are plain errors, not kinds as in `internal/dtcg`: they are few,
  and the caller knows the file.
- **No test holds the words of the refusals.** The tests compare the error and what it names; a
  review reads the sentence.
