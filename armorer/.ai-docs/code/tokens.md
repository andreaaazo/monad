<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# tokens

The decisions of the system, as data, with the tests that hold them: the colours in DTCG
2025.10 (ADR 0023), the rule that derives the neutrals (ADR 0024), and the pairs of colours
with the contrast each must have (ADRs 0024 and 0034).

## The files

| File | What it holds | Written |
| --- | --- | --- |
| `armorer.resolver.json` | which files make the tokens, and the choices: `theme`, then `context` | by hand |
| `primitive.tokens.json` | the brand colours and the chromatic steps | by hand |
| `theme/light.tokens.json`, `theme/dark.tokens.json` | the roles, each an alias of a primitive | by hand |
| `context/brand.tokens.json` | the two roles that Brand changes, over dark | by hand |
| `rules/neutral.json`, `rules/neutral.schema.json` | the rule of the neutrals, and its schema | by hand |
| `contrast.json`, `contrast.schema.json` | which role sits on which ground, for which use, and its schema | by hand |
| `generated/neutral.tokens.json` | the neutral steps that the roles name | by `task generate` |
| `testdata/dtcg-2025.10/` | the two official schemas of DTCG, byte for byte | by the authors of the format (`.ai-docs/sources.md`) |

- The values and the roles are signed: changing one is a change of form, for
  `/sistema-progetta`.
- Evidence and Product name no file: they take the theme as it is. So their list is empty in
  the document, and Brand brings the dark file itself, whatever the theme.
- **The generated file is the second source of the set `primitive`,** not a set of its own:
  a set of its own would add an entry to the order and change no colour, since a token that
  two files of the sets declare is refused either way.
- JSON holds no comment: each file written by hand has its licence in a `.license` file
  beside it, the generated one and the official schemas in `../REUSE.toml`.
- Biome formats the files written by hand. It skips `generated/`, whose one owner is the
  command (`.ai-docs/code/cmd.md`), and the official schemas: never format or edit them. Their
  folder has the name of the one of the test suite (`.ai-docs/code/internal/dtcg.md`), so one
  pattern of the JSON scripts skips both.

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

## The pairs

- `contrast.json` holds the 37 signed rules: a role, its grounds, its use and, for a text, its
  smallest size and lightest weight. `internal/contrast` measures them, and says how much
  contrast each use needs (`.ai-docs/code/internal/contrast.md`).
- **18 px is the only size for now.** The schema starts there, so the first smaller size must
  bring its row of the table and its test. The sizes of ADR 0031 come with the foundations of
  the type.
- `when` names the inputs a rule is for, by the names of the resolver document. Two rules
  have it: in light the ink ring is the edge of the node, in dark and in Brand the ring is the
  ground and the core is what shows (the user decided). Any other pair holds in all six views.
- A path is the one the reader gives, `.$root` included, so a renamed role is refused by name.
- `why` says what the pair protects. No test reads its words.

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
    seen, and a tool that reads that file alone would show it;
  - each file types its own colors. An alias with no type takes the one of its target, so the
    reader and the schemas let the type go, and a tool that reads that file alone would not
    know that its roles are colors.
- The defaults are a literal (ADR 0025). `evidence` is held by that literal alone: it
  resolves as `product` does today.
- Every `.tokens.json` in the folder is a source that the document names, and the other way
  round.
- **`schemas_test.go` holds each file to the official schema that its `$schema` names** (ADR
  0023), so each file must name one, where the reader lets it be absent. The reader is our own
  reading of the format, and the schemas are the one of its authors.
  - **The validator is held too,** since an update of it may change what it does. Each keyword
    of the schemas that can reach our files was switched off, one at a time, in a copy of it at
    v0.4.4: a test failed for each. Not held: `format`, which it never applies, and
    `additionalItems`, which only an easing curve uses.
  - An unknown flag, a member whose value is `true`, is tried in every object. The schemas take
    it only beside a `$ref`. They leave open three maps too, `sets`, `modifiers` and
    `contexts`, whose names are free: there it is refused for its value.
  - The digest of each schema is a literal of the test. A new edition of the format gets a
    folder of its own, and the user's yes: publishing files of others is a one-way door.
  - The schemas do not replace the reader. They take a member beside a `$ref`, an alias to
    nothing, a default that is no context, and a text in place of a color: they do not carry
    down the type of a group, so a text passes as a font family. The reader refuses each, and
    says where: a schema that refuses names only the file.
- `neutral_test.go` derives the neutrals from the files, without the generated one, and
  compares them with the same table. These compare the lightness. The least steps, in Lc, are
  the third increment of `.ai-docs/reports/designs/2026-12-23-contrast.md`.
- **`contrast_test.go` holds the 89 signed rows,** each with its use, size, weight, least
  contrast and Lc in light, in dark and in Brand, and compares them whole with the six views:
  522 measures. The Lc are those the user signed; the least ones were worked out apart, from
  ARC's page. A row and its value changed together pass: the review reads them, as for the
  table of the colours.
  - Every role has a pair, as a token or as a ground: a new role fails until it has one.
  - Three seeded faults change one token in memory, and the test expects exactly the pairs
    they break: one that breaks nothing shows that the check does not refuse too much.
  - The choices the schema allows in `when` are those of the resolver document, both ways: a
    new theme or context is added to both.
- **`schema_test.go` checks a file of ours against the schema we wrote for it, the same way
  for the rule of the neutrals and for the pairs:** the file passes, each edge passes, each fault is refused, and
  the schema describes each member. Every fault changes one member of the real file, and stops
  the test when it changes nothing.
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

- No role sets text larger than 36 px on a surface other than the page. `color.text.display`
  is Lc 85.4 on the page in light, and 91.4 on the raised surface, past its Lc 90, so its
  words say "on the page" (the user decided on 2026-12-23). A figure that needs it goes to
  `/sistema-progetta`.
