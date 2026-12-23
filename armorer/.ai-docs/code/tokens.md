<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# tokens

The decisions of the system, as data, with the tests that hold them: the colours in DTCG
2025.10 (ADR 0023), and the rule that derives the neutrals (ADR 0024).

## The files

| File | What it holds | Written |
| --- | --- | --- |
| `armorer.resolver.json` | which files make the tokens, and the choices: `theme`, then `context` | by hand |
| `primitive.tokens.json` | the brand colours and the chromatic steps | by hand |
| `theme/light.tokens.json`, `theme/dark.tokens.json` | the roles, each an alias of a primitive | by hand |
| `context/brand.tokens.json` | the two roles that Brand changes, over dark | by hand |
| `rules/neutral.json`, `rules/neutral.schema.json` | the rule of the neutrals, and its schema | by hand |
| `generated/neutral.tokens.json` | the neutral steps that the roles name | by `task generate` |

- The values and the roles are signed: changing one is a change of form, for
  `/sistema-progetta`.
- Evidence and Product name no file: they take the theme as it is. So their list is empty in
  the document, and Brand brings the dark file itself, whatever the theme.
- **The generated file is the second source of the set `primitive`,** not a set of its own:
  a set of its own would add an entry to the order and change no colour, since a token that
  two files of the sets declare is refused either way.
- JSON holds no comment: each file written by hand has its licence in a `.license` file
  beside it, the generated one in `../REUSE.toml`.
- Biome formats the files written by hand. It skips `generated/`, whose one owner is the
  command (`.ai-docs/code/cmd.md`).

## The neutral rule

- `rules/neutral.json` says how the neutrals are derived: their two ends, by the paths of
  two primitives; the group that holds them; the peak of chroma; the decimals each step
  keeps.
- `rules/neutral.schema.json` checks the file alone, and its descriptions are the
  documentation of each member. What depends on the two ends is checked by
  `internal/ramp`.
- It is draft-07, which editors support whole, as the official schemas of DTCG are.
- The rule names its group, so that the code names none (principle 12), and holds no list of
  steps: a role that names a step is what makes it (`.ai-docs/code/internal/ramp.md`).
- Paths have no braces: braces are an alias of DTCG, and this file is ours.
- The hue has no setting: it always runs straight, so there is nothing to choose.
- **A role that names a new step** makes `task generate:check` and the tests fail until
  `task generate` runs. Then the step takes its row in the table of the tests.

## The descriptions

- A primitive says its intent, never a measure nor its origin: both go to the generated
  provenance, a later increment (ADR 0024). A role keeps its requirements, as Lc 45 or 36 px.
- A primitive does not name the roles that use it: that would be false as soon as one
  moves (the user decided on 2026-12-23).

## The changelog

- `CHANGELOG.md` takes a line for each change to a name, a value or a meaning (ADR 0011). A
  test holds it to the roles both ways: the newest release that names a role adds or changes
  it, never removes it, and a name that is no role any more is under "Removed" there.
- **A rename is written as a removal and an addition:** the old name under "Removed", the
  new one under "Added". A name replaced in place in an old line passes the test, and stays
  for the review; so does a changed value or meaning with no line.
- It names no primitive: no product reads one.
- Keep a Changelog 1.1.0: on 2026-12-23 the site still serves it as the default, and calls
  2.0.0 a preview.

## The tests

- `tokens_test.go` holds the one table of the signed values, as literals: each primitive
  with its colour, each role with its primitive in light and in dark, and what Brand changes.
  It is compared whole with the six combinations of theme and context. The table is signed
  too: whoever edits a value and its row together changes the form, and no test can tell.
- **Two witnesses for the neutrals:** the check of the generated file holds the steps, and
  the table holds the ends too. The steps are rounded, so a last digit of Paper White can
  change with no step moving.
- What the table cannot tell, since it changes with a new role, has a test of its own:
  - a brand colour serves only the roles its card names. The test compares colours, not
    aliases, so a role that reaches the violet through another role is found too;
  - a name follows the grammar, with its categories, variants and states as closed lists, and
    holds no colour word (ADRs 0009 and 0013). A new state is added to the list with its role;
  - a chromatic name says the rounded hue and the exact lightness;
  - what a description promises of two tokens: the ring of the node is the page in dark and
    in Brand, and the ink in light; the four series, and the fill at rest, hovered and
    pressed, come nearer the page in order; one series is quieter than the ink; the raised
    surface is lighter than the page; a chromatic step is quieter than Signal Violet, and
    the structure line has the hue of Flux Blue;
  - a role that a description names exists, so a rename finds the words that keep the old
    name;
  - a file of a set holds only primitives, one of a theme or a context only roles. The reader
    does not refuse a role beside the primitives that every theme covers: it would never be
    seen, and a tool that reads that file alone would show it.
- The defaults are a literal (ADR 0025). `evidence` is held by that literal alone: it
  resolves as `product` does today.
- Every `.tokens.json` in the folder is a source that the document names, and the other way
  round.
- `neutral_test.go` derives the neutrals from the files, without the generated one, and
  compares them with the same table. Every fault of the schema changes one member of the real
  rule, and stops the test when it changes nothing.
  These compare the lightness. The least steps, in Lc, are constraints of the increment 4 of
  the engine.
- **What no test holds, all of it words,** and a review reads:
  - the meaning of a role changed in both themes: a test only asks the same words in light
    and in dark;
  - the words of the two roles of Brand, of the set, of `context` and of the primitives; of
    `theme`, a test asks only that light comes last;
  - the presence of a description on a group and on the document itself;
  - a measure written in words, as "half the chroma": a test refuses only digits and `%`;
  - a colour word missing from the list of the test of the names.
- **The validator is `github.com/google/jsonschema-go`, in tests only.** It adds no other
  module to the build, where `santhosh-tekuri/jsonschema` brings `golang.org/x/text`; both
  gave the same answers. It is before version 1, so an update may change what it does: the
  faults are what shows it.
- The rule `armorer` of `depguard`, in `../tools/checks/config/go/golangci.yml`, refuses
  every import outside the standard library and this module in code that is not a test.

## Open points

- The files are read by our reader alone, which the official test suite proves. The official
  schemas validate them with the next pull request of the token source (ADR 0023).
- No check computes contrast from the tokens yet: the values are those of the signed report,
  measured there with no failing pair of 261. The check is increment 4 of the engine.
- No role sets text larger than 36 px on a surface other than the page. `color.text.display`
  is Lc 85.4 on the page in light, and 91.4 on the raised surface, past its Lc 90, so its
  words say "on the page" (the user decided on 2026-12-23). A figure that needs it goes to
  `/sistema-progetta`.
