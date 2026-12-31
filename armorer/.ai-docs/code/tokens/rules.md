<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The rules of the steps

A part of `.ai-docs/code/tokens.md`: the two rules of `tokens/rules/` that derive the steps under
the roles, one for the neutrals (ADR 0024) and one for the families of colour (ADR 0130). How a
step is computed, and what is refused, is in `.ai-docs/code/internal/ramp.md`.

## Both

- A rule names its two ends, by the paths of two primitives; the group that holds its steps; a peak
  of chroma; and what the chroma and the hue of each step are whole multiples of.
- Each has a schema beside it, draft-07 as the official schemas of DTCG, since editors support it
  whole. It checks the file alone, and its descriptions document each member. What depends on the
  two ends, and that each round goes a whole number of times into 1, is checked by `internal/ramp`.
- The rule names its group, so that the code names none (principle 12). Paths have no braces: braces
  are an alias of DTCG, and these files are ours.
- A change to a rule that moves a step makes `task generate:check` and the tests fail until `task
  generate` runs, and then until the signed table of the tests has the new values.

## The neutrals

- Their round is 0.0001 and 0.01. The hue has no setting: it always runs straight between the ends,
  so there is nothing to choose.
- The rule holds no list of steps: a role that names a step is what makes it. A step no role names
  is not there.

## The families

- `rules/chromatic.json` holds ten families, each one hue in the same thirteen steps, and
  `generated/chromatic.tokens.json` has the 133 steps: 130 of the grid, and `27.42`, `27.47` and
  `274.72`, which a role names beside it. A family is whole with no role at all (ADR 0130).
- **The ends, the round and the thirteen steps are written once,** and each family adds its hue, its
  peak and its word. Its name is the whole degrees of its hue, 59 for 58.81.
- **The round of the chroma is 0.005,** the grid of the eight steps that were signed by hand before
  the rule: they came out of it the same, each with its name.
- **A role that names a step off the grid** makes it in that family alone. It enters the signed
  table, and the list of the steps that a role takes, with its role.
- **A family more** is a row of the rule, on the yes of the user (ADR 0130): then `task generate`,
  its row of chromas in `signedFamilies`, and a line of `CHANGELOG.md`.
- **Which step a role may take:** none of copper nor of violet, which are for artwork, and a test
  refuses it. The other eight are free, each with its pairs in `contrast.json`.

## The tests of the families

`chromatic_test.go` holds what a value changed together with its signed row would pass:

- the 8 steps that a role takes, each with its roles, by a literal list: a role that takes another
  enters it in the same change, and the 125 others are seen to have none;
- no colour is written by hand but the five of the brand and, by its name, the veil behind a dialog,
  which repeats the three numbers of the page, since an alias carries no alpha: a grey, a red or
  another role with a value of its own is refused, with its signed row or without. Two forms would
  write the page once. A token for the strength alone, mixed by the rule of a web page, leaves a program
  that reads the views to mix it by itself, against ADR 0151; a rule that makes the veil from the page
  is an extension of the format for one colour. The table refuses a page that moves without its veil;
- no colour has over 75% of the chroma of Signal Violet, but itself;
- each step of copper, slate and violet has the hue of the brand colour that their words name, and
  each of the three has its thirteen steps: under another name they would be read by nothing, and
  the ban of the artwork by name would pass them;
- no role takes a step of copper or of violet, nor, but for the core of the node, any colour within
  15 degrees of the two whose chroma is 0.03 or more: under that it is a grey, as the neutrals;
- each of these limits is tried on literals on both sides of its edge, as those of the motion.

The signed table has one row of thirteen chromas for each family, in `signedFamilies`, and one for
each of the three steps off the grid:

- It makes a name from the hue and the step, as the code does: a fault in both would hide there, and
  the test of the names reads the two apart.
- A signed colour has its signed HEX, but for the steps of the families: no file writes the HEX of a
  step that no role takes, and the one of a role is held by the test of the views.

**No test holds the word of a family:** "Mint." for green, slate's words on teal, and a role named
against the decision of the user all pass (tried). The schema holds the form: a capital, a full stop,
no digit and no `%`. A review reads the ten in `rules/chromatic.json`, one line each.
